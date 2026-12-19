// Package d1oauth implements the connector OAuth store using atomic D1 operations.
package d1oauth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"robloxkit/internal/mcpoauth"
	"time"
)

type OAuthStore struct{ DB *sql.DB }

var _ mcpoauth.Store = (*OAuthStore)(nil)

type oauthRowQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func New(db *sql.DB) *OAuthStore { return &OAuthStore{DB: db} }
func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func identityUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
func (s *OAuthStore) check(ctx context.Context) error {
	if ctx == nil {
		return errors.New("d1oauth: nil context")
	}
	if s == nil || s.DB == nil {
		return errors.New("d1oauth: nil database")
	}
	return nil
}

const oauthMaxCodeChallengeLength = 128

func oauthJSONStrings(value []string) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("d1oauth: encode json string list: %w", err)
	}
	return raw, nil
}

func oauthScanStrings(raw []byte) ([]string, error) {
	if len(raw) == 0 {
		return nil, errors.New("d1oauth: empty json string list")
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("d1oauth: decode json string list: %w", err)
	}
	return out, nil
}

func oauthSelectClient(ctx context.Context, q oauthRowQueryer, publicClientID string) (mcpoauth.Client, error) {
	var client mcpoauth.Client
	var redirects []byte
	err := q.QueryRowContext(ctx,
		`SELECT id, client_id, client_name, redirect_uris, created_at FROM oauth_clients WHERE client_id = ?`,
		publicClientID).Scan(&client.ID, &client.ClientID, &client.ClientName, &redirects, &client.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return mcpoauth.Client{}, mcpoauth.ErrClientNotFound
	}
	if err != nil {
		return mcpoauth.Client{}, fmt.Errorf("d1oauth: find client: %w", err)
	}
	client.RedirectURIs, err = oauthScanStrings(redirects)
	if err != nil {
		return mcpoauth.Client{}, err
	}
	client.CreatedAt = client.CreatedAt.UTC()
	return client, nil
}

func (s *OAuthStore) ClientByPublicID(ctx context.Context, publicClientID string) (mcpoauth.Client, error) {
	if err := s.check(ctx); err != nil {
		return mcpoauth.Client{}, err
	}
	return oauthSelectClient(ctx, s.DB, publicClientID)
}

// SessionConsent returns the remembered approval for one browser session and
// resolved internal OAuth client. The row carries no credential material.
func (s *OAuthStore) SessionConsent(ctx context.Context, webSessionID, clientID string) (mcpoauth.SessionConsent, error) {
	if webSessionID == "" {
		return mcpoauth.SessionConsent{}, errors.New("d1oauth: web session id is required")
	}
	if clientID == "" {
		return mcpoauth.SessionConsent{}, errors.New("d1oauth: OAuth client id is required")
	}
	if err := s.check(ctx); err != nil {
		return mcpoauth.SessionConsent{}, err
	}
	var consent mcpoauth.SessionConsent
	var scopes []byte
	err := s.DB.QueryRowContext(ctx,
		`SELECT web_session_id, client_id, grant_id, requested_scopes, resource, created_at, updated_at
		 FROM oauth_session_consents WHERE web_session_id = ? AND client_id = ?`,
		webSessionID, clientID,
	).Scan(&consent.WebSessionID, &consent.ClientID, &consent.GrantID, &scopes, &consent.Resource, &consent.CreatedAt, &consent.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return mcpoauth.SessionConsent{}, mcpoauth.ErrSessionConsentNotFound
	}
	if err != nil {
		return mcpoauth.SessionConsent{}, fmt.Errorf("d1oauth: find session consent: %w", err)
	}
	consent.RequestedScopes, err = oauthScanStrings(scopes)
	if err != nil {
		return mcpoauth.SessionConsent{}, err
	}
	consent.CreatedAt = consent.CreatedAt.UTC()
	consent.UpdatedAt = consent.UpdatedAt.UTC()
	return consent, nil
}

func (s *OAuthStore) SaveAuthorizationCode(ctx context.Context, code mcpoauth.AuthorizationCode, digest [32]byte) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if err := validateAuthorizationCode(code); err != nil {
		return err
	}
	scopes, err := oauthJSONStrings(code.Scopes)
	if err != nil {
		return err
	}
	createdAt := code.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	if _, err := s.DB.ExecContext(ctx,
		`INSERT INTO oauth_authorization_codes
		       (id, user_id, client_id, redirect_uri, code_challenge, scopes, device_id, studio_session_id, resource, expires_at, created_at, code_digest)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		code.ID, code.UserID, code.ClientID, code.RedirectURI, code.CodeChallenge, scopes,
		nullableString(code.DeviceID), nullableString(code.StudioSessionID), code.Resource,
		code.ExpiresAt.UTC(), createdAt.UTC(), digest[:]); err != nil {
		return fmt.Errorf("d1oauth: insert authorization code: %w", err)
	}
	return nil
}

func validateAuthorizationCode(code mcpoauth.AuthorizationCode) error {
	if code.ID == "" {
		return errors.New("d1oauth: authorization code id is required")
	}
	if code.UserID == "" {
		return errors.New("d1oauth: authorization code user is required")
	}
	if code.ClientID == "" {
		return errors.New("d1oauth: authorization code client is required")
	}
	if code.CodeChallenge == "" {
		return errors.New("d1oauth: authorization code PKCE challenge is required")
	}
	if len(code.CodeChallenge) > oauthMaxCodeChallengeLength {
		return fmt.Errorf("d1oauth: PKCE challenge exceeds %d characters", oauthMaxCodeChallengeLength)
	}
	if err := mcpoauth.ValidateRedirectURI(code.RedirectURI); err != nil {
		return fmt.Errorf("d1oauth: authorization code redirect URI: %w", err)
	}
	if err := mcpoauth.ValidateResourceURL(code.Resource); err != nil {
		return fmt.Errorf("d1oauth: authorization code resource: %w", err)
	}
	if err := mcpoauth.ValidateScopes(code.Scopes); err != nil {
		return err
	}
	if code.ExpiresAt.IsZero() {
		return errors.New("d1oauth: authorization code expiry is required")
	}
	return nil
}

func oauthSelectGrant(ctx context.Context, q oauthRowQueryer, userID, clientID, deviceID string) (mcpoauth.Grant, error) {
	var (
		grant   mcpoauth.Grant
		scopes  []byte
		studio  sql.NullString
		revoked sql.NullTime
	)
	err := q.QueryRowContext(ctx,
		`SELECT id, user_id, client_id, device_id, studio_session_id, scopes, resource, created_at, revoked_at
		 FROM oauth_grants WHERE user_id = ? AND client_id = ? AND device_id = ?`,
		userID, clientID, deviceID).Scan(&grant.ID, &grant.UserID, &grant.ClientID, &grant.DeviceID,
		&studio, &scopes, &grant.Resource, &grant.CreatedAt, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return mcpoauth.Grant{}, mcpoauth.ErrGrantNotFound
	}
	if err != nil {
		return mcpoauth.Grant{}, fmt.Errorf("d1oauth: find grant: %w", err)
	}
	grant.StudioSessionID = studio.String
	grant.Scopes, err = oauthScanStrings(scopes)
	if err != nil {
		return mcpoauth.Grant{}, err
	}
	if revoked.Valid {
		revokedWhen := revoked.Time.UTC()
		grant.RevokedAt = &revokedWhen
	}
	grant.CreatedAt = grant.CreatedAt.UTC()
	return grant, nil
}

func oauthSelectRefresh(ctx context.Context, q oauthRowQueryer, digest []byte) (mcpoauth.RefreshToken, sql.NullTime, sql.NullTime, error) {
	var (
		token   mcpoauth.RefreshToken
		parent  sql.NullString
		usedAt  sql.NullTime
		revoked sql.NullTime
	)
	err := q.QueryRowContext(ctx,
		`SELECT id, user_id, grant_id, family_id, parent_id, expires_at, used_at, revoked_at, created_at
		 FROM oauth_refresh_tokens WHERE token_digest = ?`,
		digest).Scan(&token.ID, &token.UserID, &token.GrantID, &token.FamilyID, &parent,
		&token.ExpiresAt, &usedAt, &revoked, &token.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return mcpoauth.RefreshToken{}, sql.NullTime{}, sql.NullTime{}, mcpoauth.ErrTokenNotFound
	}
	if err != nil {
		return mcpoauth.RefreshToken{}, sql.NullTime{}, sql.NullTime{}, fmt.Errorf("d1oauth: find refresh token: %w", err)
	}
	token.ParentID = parent.String
	token.ExpiresAt = token.ExpiresAt.UTC()
	token.CreatedAt = token.CreatedAt.UTC()
	return token, usedAt, revoked, nil
}

func oauthValidateTokenPair(access mcpoauth.AccessToken, refresh mcpoauth.RefreshToken) error {
	if access.ID == "" || refresh.ID == "" {
		return errors.New("d1oauth: token ids are required")
	}
	if access.UserID == "" || refresh.UserID == "" {
		return errors.New("d1oauth: token user is required")
	}
	if access.UserID != refresh.UserID {
		return errors.New("d1oauth: access and refresh tokens must share a user")
	}
	if access.GrantID == "" || refresh.GrantID == "" {
		return errors.New("d1oauth: token grant is required")
	}
	if access.GrantID != refresh.GrantID {
		return errors.New("d1oauth: access and refresh tokens must share a grant")
	}
	if access.ExpiresAt.IsZero() || refresh.ExpiresAt.IsZero() {
		return errors.New("d1oauth: token expiry is required")
	}
	return nil
}

func (s *OAuthStore) AccessTokenByDigest(ctx context.Context, digest [32]byte, now time.Time) (mcpoauth.AccessTokenInfo, error) {
	if err := s.check(ctx); err != nil {
		return mcpoauth.AccessTokenInfo{}, err
	}
	if now.IsZero() {
		return mcpoauth.AccessTokenInfo{}, errors.New("d1oauth: validation time is required")
	}
	var (
		info         mcpoauth.AccessTokenInfo
		scopes       []byte
		deviceID     sql.NullString
		studioID     sql.NullString
		tokenRevoked sql.NullTime
		grantRevoked sql.NullTime
	)
	err := s.DB.QueryRowContext(ctx,
		`SELECT a.id, a.user_id, a.grant_id, a.expires_at, a.revoked_at, a.created_at,
		        g.id, g.user_id, g.client_id, g.device_id, g.studio_session_id, g.scopes, g.resource, g.created_at, g.revoked_at
		 FROM oauth_access_tokens a
		 JOIN oauth_grants g ON g.id = a.grant_id AND g.user_id = a.user_id
		 WHERE a.token_digest = ?`,
		digest[:]).Scan(&info.Token.ID, &info.Token.UserID, &info.Token.GrantID, &info.Token.ExpiresAt,
		&tokenRevoked, &info.Token.CreatedAt, &info.Grant.ID, &info.Grant.UserID, &info.Grant.ClientID,
		&deviceID, &studioID, &scopes, &info.Grant.Resource, &info.Grant.CreatedAt, &grantRevoked)
	if errors.Is(err, sql.ErrNoRows) {
		return mcpoauth.AccessTokenInfo{}, mcpoauth.ErrTokenNotFound
	}
	if err != nil {
		return mcpoauth.AccessTokenInfo{}, fmt.Errorf("d1oauth: find access token: %w", err)
	}
	info.Grant.DeviceID = deviceID.String
	info.Grant.StudioSessionID = studioID.String
	info.Grant.Scopes, err = oauthScanStrings(scopes)
	if err != nil {
		return mcpoauth.AccessTokenInfo{}, err
	}
	if tokenRevoked.Valid {
		return mcpoauth.AccessTokenInfo{}, mcpoauth.ErrTokenRevoked
	}
	if !now.Before(info.Token.ExpiresAt) {
		return mcpoauth.AccessTokenInfo{}, mcpoauth.ErrTokenExpired
	}
	if grantRevoked.Valid {
		return mcpoauth.AccessTokenInfo{}, mcpoauth.ErrGrantRevoked
	}
	info.Token.ExpiresAt = info.Token.ExpiresAt.UTC()
	info.Token.CreatedAt = info.Token.CreatedAt.UTC()
	info.Grant.CreatedAt = info.Grant.CreatedAt.UTC()
	return info, nil
}

func (s *OAuthStore) RevokeAccessToken(ctx context.Context, digest [32]byte, now time.Time) error {
	if err := s.check(ctx); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE oauth_access_tokens SET revoked_at = COALESCE(revoked_at, ?) WHERE token_digest = ?`,
		now.UTC(), digest[:]); err != nil {
		return fmt.Errorf("d1oauth: revoke access token: %w", err)
	}
	return nil
}
