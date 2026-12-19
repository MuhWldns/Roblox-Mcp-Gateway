package d1oauth

import (
	"database/sql"
	_ "modernc.org/sqlite"
	"strings"
	"testing"
	"time"

	"robloxkit/internal/mcpoauth"
	"robloxkit/internal/session"
)

func TestConsentCodeValidation(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	code := mcpoauth.AuthorizationCode{
		ID: "code", UserID: "user", ClientID: "client", CodeChallenge: strings.Repeat("a", 43),
		RedirectURI: "https://example.org/callback", Resource: "https://example.org/mcp",
		Scopes: []string{mcpoauth.ScopeConnect}, CreatedAt: now, ExpiresAt: now.Add(time.Minute),
	}
	if _, err := codeInsert(code, [32]byte{1}); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*mcpoauth.AuthorizationCode){
		"no PKCE":          func(c *mcpoauth.AuthorizationCode) { c.CodeChallenge = "" },
		"invalid resource": func(c *mcpoauth.AuthorizationCode) { c.Resource = "not a URL" },
		"invalid redirect": func(c *mcpoauth.AuthorizationCode) { c.RedirectURI = "not a URL" },
		"duplicate scope":  func(c *mcpoauth.AuthorizationCode) { c.Scopes = []string{"x", "x"} },
		"missing time":     func(c *mcpoauth.AuthorizationCode) { c.CreatedAt = time.Time{} },
		"expired":          func(c *mcpoauth.AuthorizationCode) { c.ExpiresAt = now },
	} {
		t.Run(name, func(t *testing.T) {
			bad := code
			change(&bad)
			if _, err := codeInsert(bad, [32]byte{1}); err == nil {
				t.Fatal("invalid code accepted")
			}
		})
	}
}

func TestConsentEligibilityUsesSharedDeviceAccessPredicate(t *testing.T) {
	db, err := sql.Open("sqlite", "file:consent-eligibility?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	fixture := `CREATE TABLE web_sessions(id TEXT,user_id TEXT,revoked_at TEXT,expires_at TEXT);
CREATE TABLE users(id TEXT,status TEXT);
CREATE TABLE devices(id TEXT,user_id TEXT,status TEXT);
CREATE TABLE studio_sessions(id TEXT,user_id TEXT,device_id TEXT,status TEXT);
CREATE TABLE user_identities(user_id TEXT,provider TEXT,status TEXT);
CREATE TABLE device_credentials(user_id TEXT,device_id TEXT,revoked_at TEXT,expires_at TEXT);
CREATE TABLE licenses(id TEXT,user_id TEXT,status TEXT);
CREATE TABLE license_device_bindings(user_id TEXT,device_id TEXT,license_id TEXT,status TEXT,revoked_at TEXT);
CREATE TABLE oauth_write_assertions(ok INTEGER CHECK(ok=1));`
	if _, err := db.Exec(fixture); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	stmt := eligibility(session.Session{ID: "session", UserID: "user"}, "device", "studio", now)
	seed := `INSERT INTO users VALUES('user','active'); INSERT INTO devices VALUES('device','user','active');
INSERT INTO web_sessions VALUES('session','user',NULL,'2027-01-01T00:00:00Z');
INSERT INTO studio_sessions VALUES('studio','user','device','active');
INSERT INTO user_identities VALUES('user','dashboard','active');
INSERT INTO device_credentials VALUES('user','device',NULL,NULL);`
	if _, err := db.Exec(seed); err != nil {
		t.Fatal(err)
	}
	check := func(name string, want bool) {
		t.Helper()
		args := make([]any, len(stmt.Args))
		for i, value := range stmt.Args {
			args[i] = value
		}
		args[2] = now.Format(time.RFC3339Nano)
		args[5] = now.Format(time.RFC3339Nano)
		_, err := db.Exec(stmt.SQL, args...)
		if (err == nil) != want {
			t.Fatalf("%s: eligibility error=%v, want allowed=%v", name, err, want)
		}
	}
	check("active personal device", true)
	if _, err := db.Exec(`UPDATE devices SET status='revoked'`); err != nil {
		t.Fatal(err)
	}
	check("inactive device", false)
	if _, err := db.Exec(`UPDATE devices SET status='active'; UPDATE web_sessions SET revoked_at='2026-12-18T11:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	check("revoked session", false)
	if _, err := db.Exec(`UPDATE web_sessions SET revoked_at=NULL; UPDATE studio_sessions SET status='inactive'`); err != nil {
		t.Fatal(err)
	}
	check("inactive studio", false)
}
