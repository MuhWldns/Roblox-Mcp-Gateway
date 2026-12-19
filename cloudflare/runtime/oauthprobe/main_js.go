//go:build js && wasm

// OAuth store integration fixture for local D1 only.
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"syscall/js"
	"time"

	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/d1oauth"
	"robloxkit/internal/mcpoauth"
	"robloxkit/internal/session"
)

func probe() error {
	ctx := context.Background()
	db, err := sql.Open("d1", "")
	if err != nil {
		return err
	}
	defer db.Close()
	s := d1oauth.New(db)
	now := time.Now().UTC()
	suffix := fmt.Sprint(now.UnixNano())
	user, device := "user-"+suffix, "device-"+suffix
	_, err = d1driver.Batch(ctx, []d1driver.Statement{
		{SQL: `INSERT INTO users(id) VALUES (?)`, Args: []driverValue{user}},
		{SQL: `INSERT INTO devices(id,user_id,name) VALUES (?,?,?)`, Args: []driverValue{device, user, "test"}},
	})
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	client, err := s.RegisterClient(ctx, mcpoauth.Client{ClientID: "client-" + suffix, ClientName: "fixture", RedirectURIs: []string{"https://example.com/callback"}})
	if err != nil {
		return fmt.Errorf("client: %w", err)
	}
	grant, err := s.SaveGrant(ctx, mcpoauth.Grant{ID: "grant-" + suffix, UserID: user, ClientID: client.ID, DeviceID: device, Scopes: []string{mcpoauth.ScopeConnect}, Resource: "https://example.com/mcp", CreatedAt: now})
	if err != nil {
		return fmt.Errorf("grant: %w", err)
	}
	var codeDigest, accessDigest, refreshDigest, nextAccess, nextRefresh [32]byte
	codeDigest[0] = 1
	accessDigest[0] = 2
	refreshDigest[0] = 3
	nextAccess[0] = 4
	nextRefresh[0] = 5
	// Use unique digests across repeated runs.
	for i := 1; i < 9; i++ {
		b := byte(now.UnixNano() >> (8 * (i - 1)))
		codeDigest[i] = b
		accessDigest[i] = b
		refreshDigest[i] = b
		nextAccess[i] = b
		nextRefresh[i] = b
	}
	code := mcpoauth.AuthorizationCode{ID: "code-" + suffix, UserID: user, ClientID: client.ID, RedirectURI: "https://example.com/callback", CodeChallenge: "challenge", Scopes: []string{mcpoauth.ScopeConnect}, DeviceID: device, Resource: "https://example.com/mcp", CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	if err = s.SaveAuthorizationCode(ctx, code, codeDigest); err != nil {
		return fmt.Errorf("save code: %w", err)
	}
	binding := mcpoauth.CodeBinding{ClientID: client.ID, RedirectURI: code.RedirectURI, Resource: code.Resource}
	if _, err = s.ConsumeAuthorizationCode(ctx, codeDigest, binding, now); err != nil {
		return fmt.Errorf("consume: %w", err)
	}
	if _, err = s.ConsumeAuthorizationCode(ctx, codeDigest, binding, now); !errors.Is(err, mcpoauth.ErrCodeUsed) {
		return fmt.Errorf("code reuse: %v", err)
	}
	a := mcpoauth.AccessToken{ID: "access-" + suffix, UserID: user, GrantID: grant.ID, ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	r := mcpoauth.RefreshToken{ID: "refresh-" + suffix, UserID: user, GrantID: grant.ID, ExpiresAt: now.Add(time.Hour), CreatedAt: now}
	if err = s.IssueTokens(ctx, a, accessDigest, r, refreshDigest); err != nil {
		return fmt.Errorf("issue: %w", err)
	}
	if _, err = s.AccessTokenByDigest(ctx, accessDigest, now); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	a.ID = "access-next-" + suffix
	r.ID = "refresh-next-" + suffix
	if _, _, err = s.RotateRefreshToken(ctx, refreshDigest, a, nextAccess, r, nextRefresh, now); err != nil {
		return fmt.Errorf("rotate: %w", err)
	}
	if _, _, err = s.RotateRefreshToken(ctx, refreshDigest, a, nextAccess, r, nextRefresh, now); !errors.Is(err, mcpoauth.ErrTokenReused) {
		return fmt.Errorf("refresh reuse: %v", err)
	}
	if _, err = s.AccessTokenByDigest(ctx, nextAccess, now); err == nil {
		return errors.New("reused refresh did not revoke access")
	}
	studio, web := "studio-"+suffix, "web-"+suffix
	_, err = d1driver.Batch(ctx, []d1driver.Statement{
		{SQL: `INSERT INTO studio_sessions(id,user_id,device_id,studio_id,status,started_at) VALUES (?,?,?,?,'active',?)`, Args: []driver.Value{studio, user, device, studio, now}},
		{SQL: `INSERT INTO web_sessions(id,user_id,token_digest,expires_at) VALUES (?,?,?,?)`, Args: []driver.Value{web, user, append([]byte{9}, codeDigest[1:]...), now.Add(time.Hour)}},
		{SQL: `INSERT INTO trial_entitlements(id,user_id,started_at,ends_at) VALUES (?,?,?,?)`, Args: []driver.Value{"trial-" + suffix, user, now.Add(-time.Hour), now.Add(time.Hour)}},
	})
	if err != nil {
		return fmt.Errorf("consent seed: %w", err)
	}
	webSession := session.Session{ID: web, UserID: user}
	grant.StudioSessionID = studio
	code.ID = "approved-" + suffix
	code.StudioSessionID = studio
	// Reuse an existing digest to fail the last statement of the batch.
	// The revoked grant, consent and audit must remain untouched.
	if err = s.Approve(ctx, webSession, grant, code, codeDigest); err == nil {
		return errors.New("duplicate code digest was accepted")
	}
	var writes int
	if err = db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM oauth_grants WHERE id=? AND revoked_at IS NULL) +
		(SELECT COUNT(*) FROM oauth_session_consents WHERE web_session_id=?) +
		(SELECT COUNT(*) FROM audit_logs WHERE user_id=?)`, grant.ID, web, user).Scan(&writes); err != nil || writes != 0 {
		return fmt.Errorf("failed approval left %d writes: %v", writes, err)
	}
	approvedDigest := codeDigest
	approvedDigest[0] = 6
	if err = s.Approve(ctx, webSession, grant, code, approvedDigest); err != nil {
		return fmt.Errorf("approve: %w", err)
	}
	consent, err := s.SessionConsent(ctx, web, client.ID)
	if err != nil {
		return fmt.Errorf("consent read: %w", err)
	}
	code.ID = "remembered-" + suffix
	rememberedDigest := codeDigest
	rememberedDigest[0] = 7
	if err = s.Remember(ctx, webSession, client, consent, code, rememberedDigest); err != nil {
		return fmt.Errorf("remember: %w", err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE devices SET status='revoked' WHERE id=?`, device); err != nil {
		return err
	}
	code.ID = "denied-" + suffix
	deniedDigest := codeDigest
	deniedDigest[0] = 8
	if err = s.Remember(ctx, webSession, client, consent, code, deniedDigest); !errors.Is(err, mcpoauth.ErrConsentChanged) {
		return fmt.Errorf("revoked device consent: %v", err)
	}
	var n int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM oauth_authorization_codes WHERE code_digest=?", deniedDigest[:]).Scan(&n); err != nil || n != 0 {
		return fmt.Errorf("revoked device issued %d codes: %v", n, err)
	}
	return nil
}

type driverValue = driver.Value

func main() {
	js.Global().Set("robloxkitOAuthProbe", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve := callbacks[0]
			go func() {
				if err := probe(); err != nil {
					resolve.Invoke(err.Error())
					return
				}
				resolve.Invoke("oauth probe ok")
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
	select {}
}
