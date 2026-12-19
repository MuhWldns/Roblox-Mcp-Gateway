package d1oauth

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/mcpoauth"
)

func (s *OAuthStore) RegisterClient(ctx context.Context, client mcpoauth.Client) (mcpoauth.Client, error) {
	if err := s.check(ctx); err != nil {
		return mcpoauth.Client{}, err
	}
	if err := mcpoauth.ValidateClient(client); err != nil {
		return mcpoauth.Client{}, err
	}
	if client.ID == "" {
		id, err := identityUUID()
		if err != nil {
			return mcpoauth.Client{}, err
		}
		client.ID = id
	}
	if client.CreatedAt.IsZero() {
		client.CreatedAt = time.Now().UTC()
	}
	redirects, err := oauthJSONStrings(client.RedirectURIs)
	if err != nil {
		return mcpoauth.Client{}, err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO oauth_clients (id,client_id,client_name,redirect_uris,created_at) VALUES (?,?,?,?,?)
		ON CONFLICT(client_id) DO UPDATE SET client_name=excluded.client_name, redirect_uris=excluded.redirect_uris`,
		client.ID, client.ClientID, client.ClientName, string(redirects), client.CreatedAt)
	if err != nil {
		return mcpoauth.Client{}, fmt.Errorf("register client: %w", err)
	}
	return s.ClientByPublicID(ctx, client.ClientID)
}

func (s *OAuthStore) ConsumeAuthorizationCode(ctx context.Context, digest [32]byte, binding mcpoauth.CodeBinding, now time.Time) (mcpoauth.AuthorizationCode, error) {
	var code mcpoauth.AuthorizationCode
	if err := s.check(ctx); err != nil {
		return code, err
	}
	if now.IsZero() {
		return code, errors.New("consumption time required")
	}
	var scopes []byte
	var device, studio sql.NullString
	var consumed sql.NullTime
	err := s.DB.QueryRowContext(ctx, `SELECT id,user_id,client_id,redirect_uri,code_challenge,scopes,device_id,studio_session_id,resource,expires_at,consumed_at,created_at
		FROM oauth_authorization_codes WHERE code_digest=?`, digest[:]).Scan(&code.ID, &code.UserID, &code.ClientID, &code.RedirectURI, &code.CodeChallenge,
		&scopes, &device, &studio, &code.Resource, &code.ExpiresAt, &consumed, &code.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return code, mcpoauth.ErrCodeNotFound
	}
	if err != nil {
		return code, err
	}
	if consumed.Valid {
		return code, mcpoauth.ErrCodeUsed
	}
	if !now.Before(code.ExpiresAt) {
		return code, mcpoauth.ErrCodeExpired
	}
	if binding.ClientID != code.ClientID || binding.RedirectURI != code.RedirectURI || binding.Resource != code.Resource {
		return code, mcpoauth.ErrCodeBinding
	}
	code.Scopes, err = oauthScanStrings(scopes)
	if err != nil {
		return code, err
	}
	result, err := s.DB.ExecContext(ctx, `UPDATE oauth_authorization_codes SET consumed_at=? WHERE id=? AND consumed_at IS NULL AND expires_at>?`, now.UTC(), code.ID, now.UTC())
	if err != nil {
		return code, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return code, err
	}
	if n != 1 {
		return code, mcpoauth.ErrCodeUsed
	}
	code.DeviceID, code.StudioSessionID = device.String, studio.String
	when := now.UTC()
	code.ConsumedAt = &when
	return code, nil
}

func (s *OAuthStore) SaveGrant(ctx context.Context, grant mcpoauth.Grant) (mcpoauth.Grant, error) {
	if err := s.check(ctx); err != nil {
		return mcpoauth.Grant{}, err
	}
	if grant.ID == "" || grant.UserID == "" || grant.ClientID == "" || grant.DeviceID == "" {
		return mcpoauth.Grant{}, errors.New("grant identifiers required")
	}
	if err := mcpoauth.ValidateResourceURL(grant.Resource); err != nil {
		return mcpoauth.Grant{}, err
	}
	if err := mcpoauth.ValidateScopes(grant.Scopes); err != nil {
		return mcpoauth.Grant{}, err
	}
	scopes, err := oauthJSONStrings(grant.Scopes)
	if err != nil {
		return mcpoauth.Grant{}, err
	}
	if grant.CreatedAt.IsZero() {
		grant.CreatedAt = time.Now().UTC()
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO oauth_grants (id,user_id,client_id,device_id,studio_session_id,scopes,resource,created_at) VALUES (?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id,client_id,device_id) DO UPDATE SET scopes=excluded.scopes,resource=excluded.resource,studio_session_id=excluded.studio_session_id,revoked_at=NULL`,
		grant.ID, grant.UserID, grant.ClientID, grant.DeviceID, nullableString(grant.StudioSessionID), string(scopes), grant.Resource, grant.CreatedAt)
	if err != nil {
		return mcpoauth.Grant{}, err
	}
	return oauthSelectGrant(ctx, s.DB, grant.UserID, grant.ClientID, grant.DeviceID)
}

func statement(sql string, args ...driver.Value) d1driver.Statement {
	return d1driver.Statement{SQL: sql, Args: args}
}
func guard(sql string, args ...driver.Value) d1driver.Statement {
	return statement("INSERT INTO oauth_write_assertions(ok) SELECT 0 WHERE NOT EXISTS ("+sql+")", args...)
}
func accessInsert(a mcpoauth.AccessToken, digest [32]byte) d1driver.Statement {
	return statement(`INSERT INTO oauth_access_tokens(id,user_id,grant_id,token_digest,expires_at,created_at) VALUES (?,?,?,?,?,?)`, a.ID, a.UserID, a.GrantID, digest[:], a.ExpiresAt, a.CreatedAt)
}
func refreshInsert(r mcpoauth.RefreshToken, digest [32]byte) d1driver.Statement {
	return statement(`INSERT INTO oauth_refresh_tokens(id,user_id,grant_id,family_id,parent_id,token_digest,expires_at,created_at) VALUES (?,?,?,?,?,?,?,?)`, r.ID, r.UserID, r.GrantID, r.FamilyID, nullableString(r.ParentID), digest[:], r.ExpiresAt, r.CreatedAt)
}

func (s *OAuthStore) IssueTokens(ctx context.Context, access mcpoauth.AccessToken, ad [32]byte, refresh mcpoauth.RefreshToken, rd [32]byte) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if err := oauthValidateTokenPair(access, refresh); err != nil {
		return err
	}
	if refresh.FamilyID == "" {
		refresh.FamilyID = refresh.ID
	}
	now := time.Now().UTC()
	if access.CreatedAt.IsZero() {
		access.CreatedAt = now
	}
	if refresh.CreatedAt.IsZero() {
		refresh.CreatedAt = now
	}
	_, err := d1driver.Batch(ctx, []d1driver.Statement{guard(`SELECT 1 FROM oauth_grants WHERE id=? AND user_id=? AND revoked_at IS NULL`, access.GrantID, access.UserID), accessInsert(access, ad), refreshInsert(refresh, rd)})
	return err
}

func revokeFamily(ctx context.Context, token mcpoauth.RefreshToken, now time.Time) error {
	_, err := d1driver.Batch(ctx, []d1driver.Statement{
		statement(`UPDATE oauth_refresh_tokens SET revoked_at=COALESCE(revoked_at,?) WHERE family_id=? AND user_id=?`, now, token.FamilyID, token.UserID),
		statement(`UPDATE oauth_access_tokens SET revoked_at=COALESCE(revoked_at,?) WHERE grant_id=? AND user_id=?`, now, token.GrantID, token.UserID),
		statement(`UPDATE oauth_grants SET revoked_at=COALESCE(revoked_at,?) WHERE id=? AND user_id=?`, now, token.GrantID, token.UserID),
	})
	return err
}

func (s *OAuthStore) RotateRefreshToken(ctx context.Context, old [32]byte, access mcpoauth.AccessToken, ad [32]byte, refresh mcpoauth.RefreshToken, rd [32]byte, now time.Time) (mcpoauth.AccessToken, mcpoauth.RefreshToken, error) {
	var emptyA mcpoauth.AccessToken
	var emptyR mcpoauth.RefreshToken
	if err := s.check(ctx); err != nil {
		return emptyA, emptyR, err
	}
	if access.ID == "" || refresh.ID == "" || access.ExpiresAt.IsZero() || refresh.ExpiresAt.IsZero() || now.IsZero() {
		return emptyA, emptyR, errors.New("token identifiers and times required")
	}
	parent, used, revoked, err := oauthSelectRefresh(ctx, s.DB, old[:])
	if err != nil {
		return emptyA, emptyR, err
	}
	if used.Valid || revoked.Valid {
		if err := revokeFamily(ctx, parent, now); err != nil {
			return emptyA, emptyR, err
		}
		if used.Valid {
			return emptyA, emptyR, mcpoauth.ErrTokenReused
		}
		return emptyA, emptyR, mcpoauth.ErrTokenRevoked
	}
	if !now.Before(parent.ExpiresAt) {
		return emptyA, emptyR, mcpoauth.ErrTokenExpired
	}
	access.UserID, access.GrantID = parent.UserID, parent.GrantID
	refresh.UserID, refresh.GrantID, refresh.FamilyID, refresh.ParentID = parent.UserID, parent.GrantID, parent.FamilyID, parent.ID
	if access.CreatedAt.IsZero() {
		access.CreatedAt = now
	}
	if refresh.CreatedAt.IsZero() {
		refresh.CreatedAt = now
	}
	_, err = d1driver.Batch(ctx, []d1driver.Statement{
		guard(`SELECT 1 FROM oauth_refresh_tokens r JOIN oauth_grants g ON g.id=r.grant_id AND g.user_id=r.user_id WHERE r.id=? AND r.used_at IS NULL AND r.revoked_at IS NULL AND r.expires_at>? AND g.revoked_at IS NULL`, parent.ID, now),
		statement(`UPDATE oauth_refresh_tokens SET used_at=? WHERE id=? AND used_at IS NULL`, now, parent.ID),
		accessInsert(access, ad), refreshInsert(refresh, rd),
	})
	if err != nil {
		// A concurrent rotation may have won after our initial read. Detect reuse and revoke.
		p, u, r, readErr := oauthSelectRefresh(ctx, s.DB, old[:])
		if readErr == nil && (u.Valid || r.Valid) {
			if revokeErr := revokeFamily(ctx, p, now); revokeErr != nil {
				return emptyA, emptyR, revokeErr
			}
			if u.Valid {
				return emptyA, emptyR, mcpoauth.ErrTokenReused
			}
			return emptyA, emptyR, mcpoauth.ErrTokenRevoked
		}
		return emptyA, emptyR, err
	}
	return access, refresh, nil
}

func (s *OAuthStore) RevokeGrant(ctx context.Context, id string, now time.Time) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if id == "" || now.IsZero() {
		return errors.New("grant and time required")
	}
	res, err := d1driver.Batch(ctx, []d1driver.Statement{
		statement(`UPDATE oauth_grants SET revoked_at=COALESCE(revoked_at,?) WHERE id=?`, now, id),
		statement(`UPDATE oauth_access_tokens SET revoked_at=COALESCE(revoked_at,?) WHERE grant_id=?`, now, id),
		statement(`UPDATE oauth_refresh_tokens SET revoked_at=COALESCE(revoked_at,?) WHERE grant_id=?`, now, id),
	})
	if err != nil {
		return err
	}
	if res[0].Changes == 0 {
		return mcpoauth.ErrGrantNotFound
	}
	return nil
}

func (s *OAuthStore) RevokeRefreshToken(ctx context.Context, digest [32]byte, now time.Time) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if now.IsZero() {
		return errors.New("revocation time required")
	}
	token, _, _, err := oauthSelectRefresh(ctx, s.DB, digest[:])
	if errors.Is(err, mcpoauth.ErrTokenNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return revokeFamily(ctx, token, now)
}
