package d1oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/mcpoauth"
	"robloxkit/internal/session"
)

var _ mcpoauth.ConsentWriter = (*OAuthStore)(nil)

// eligibility is evaluated in the same D1 batch as the code issuance.
func eligibility(s session.Session, device, studio string, now time.Time) d1driver.Statement {
	return guard(`SELECT 1 FROM web_sessions w JOIN users u ON u.id=w.user_id
		JOIN devices d ON d.user_id=u.id JOIN studio_sessions s ON s.user_id=u.id AND s.device_id=d.id
		WHERE w.id=? AND u.id=? AND u.status='active' AND w.revoked_at IS NULL AND w.expires_at>?
		AND d.id=? AND d.status='active' AND s.id=? AND s.status='active'
		AND (EXISTS(SELECT 1 FROM trial_entitlements t WHERE t.user_id=u.id AND t.started_at<=? AND t.ends_at>?)
		OR EXISTS(SELECT 1 FROM licenses l WHERE l.user_id=u.id AND l.status='active'))`,
		s.ID, s.UserID, now, device, studio, now, now)
}

func codeInsert(c mcpoauth.AuthorizationCode, digest [32]byte) (d1driver.Statement, error) {
	if err := validateAuthorizationCode(c); err != nil {
		return d1driver.Statement{}, err
	}
	if c.CreatedAt.IsZero() || !c.ExpiresAt.After(c.CreatedAt) {
		return d1driver.Statement{}, fmt.Errorf("invalid authorization code lifetime")
	}
	scopes, err := json.Marshal(c.Scopes)
	if err != nil {
		return d1driver.Statement{}, err
	}
	return statement(`INSERT INTO oauth_authorization_codes(id,user_id,client_id,redirect_uri,code_challenge,scopes,device_id,studio_session_id,resource,expires_at,created_at,code_digest) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.ID, c.UserID, c.ClientID, c.RedirectURI, c.CodeChallenge, string(scopes), nullableString(c.DeviceID), nullableString(c.StudioSessionID), c.Resource, c.ExpiresAt, c.CreatedAt, digest[:]), nil
}

func consentBatch(ctx context.Context, statements []d1driver.Statement) error {
	_, err := d1driver.Batch(ctx, statements)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "check constraint failed") {
		return fmt.Errorf("%w: %v", mcpoauth.ErrConsentChanged, err)
	}
	return err
}

// Approve commits eligibility checks, grant, remembered consent, audit and code together.
func (s *OAuthStore) Approve(ctx context.Context, web session.Session, grant mcpoauth.Grant, code mcpoauth.AuthorizationCode, digest [32]byte) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if web.UserID != grant.UserID || code.UserID != grant.UserID || code.ClientID != grant.ClientID ||
		code.DeviceID != grant.DeviceID || code.StudioSessionID != grant.StudioSessionID ||
		code.Resource != grant.Resource || !slices.Equal(code.Scopes, grant.Scopes) {
		return fmt.Errorf("inconsistent consent binding")
	}
	now := grant.CreatedAt
	scopes, err := json.Marshal(grant.Scopes)
	if err != nil {
		return err
	}
	codeStmt, err := codeInsert(code, digest)
	if err != nil {
		return err
	}
	auditID, err := identityUUID()
	if err != nil {
		return err
	}
	correlation, err := identityUUID()
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]any{"before": nil, "after": map[string]string{"client": grant.ClientID, "device": grant.DeviceID, "studio": grant.StudioSessionID, "scopes": strings.Join(grant.Scopes, " "), "resource": grant.Resource}})
	if err != nil {
		return err
	}
	return consentBatch(ctx, []d1driver.Statement{
		eligibility(web, grant.DeviceID, grant.StudioSessionID, now),
		statement(`INSERT INTO oauth_grants(id,user_id,client_id,device_id,studio_session_id,scopes,resource,created_at) VALUES (?,?,?,?,?,?,?,?)
			ON CONFLICT(user_id,client_id,device_id) DO UPDATE SET scopes=excluded.scopes,resource=excluded.resource,studio_session_id=excluded.studio_session_id,revoked_at=NULL`,
			grant.ID, grant.UserID, grant.ClientID, grant.DeviceID, grant.StudioSessionID, string(scopes), grant.Resource, now),
		statement(`INSERT INTO oauth_session_consents(web_session_id,client_id,grant_id,requested_scopes,resource,created_at,updated_at)
			SELECT ?,?,id,?,?,?,? FROM oauth_grants WHERE user_id=? AND client_id=? AND device_id=?
			ON CONFLICT(web_session_id,client_id) DO UPDATE SET grant_id=excluded.grant_id,requested_scopes=excluded.requested_scopes,resource=excluded.resource,updated_at=excluded.updated_at`,
			web.ID, grant.ClientID, string(scopes), grant.Resource, now, now, grant.UserID, grant.ClientID, grant.DeviceID),
		statement(`INSERT INTO audit_logs(id,user_id,actor_user_id,action,correlation_id,target_type,target_id,metadata,created_at)
			SELECT ?,?,?,'connector.grant.approve',?,'oauth_grant',id,?,? FROM oauth_grants WHERE user_id=? AND client_id=? AND device_id=?`,
			auditID, web.UserID, web.UserID, correlation, string(metadata), now, grant.UserID, grant.ClientID, grant.DeviceID),
		codeStmt,
	})
}

// Remember issues a code only while the exact remembered grant and consent remain live.
func (s *OAuthStore) Remember(ctx context.Context, web session.Session, client mcpoauth.Client, consent mcpoauth.SessionConsent, code mcpoauth.AuthorizationCode, digest [32]byte) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if code.UserID != web.UserID || code.ClientID != client.ID || consent.WebSessionID != web.ID || consent.ClientID != client.ID {
		return mcpoauth.ErrConsentChanged
	}
	scopes, err := json.Marshal(code.Scopes)
	if err != nil {
		return err
	}
	stmt, err := codeInsert(code, digest)
	if err != nil {
		return err
	}
	return consentBatch(ctx, []d1driver.Statement{
		eligibility(web, code.DeviceID, code.StudioSessionID, code.CreatedAt),
		guard(`SELECT 1 FROM oauth_session_consents c JOIN oauth_grants g ON g.id=c.grant_id
			WHERE c.web_session_id=? AND c.client_id=? AND g.id=? AND g.user_id=? AND g.device_id=? AND g.studio_session_id=?
			AND c.resource=? AND g.resource=c.resource AND g.revoked_at IS NULL
			AND g.client_id=c.client_id AND json_array_length(g.scopes)=json_array_length(?)
			AND NOT EXISTS(SELECT value FROM json_each(g.scopes) EXCEPT SELECT value FROM json_each(?))
			AND json_array_length(c.requested_scopes)=json_array_length(?)
			AND NOT EXISTS(SELECT value FROM json_each(c.requested_scopes) EXCEPT SELECT value FROM json_each(?))`,
			web.ID, client.ID, consent.GrantID, web.UserID, code.DeviceID, code.StudioSessionID,
			code.Resource, string(scopes), string(scopes), string(scopes), string(scopes)),
		stmt,
	})
}
