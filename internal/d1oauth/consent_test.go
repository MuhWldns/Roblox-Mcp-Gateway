package d1oauth

import (
	"strings"
	"testing"
	"time"

	"robloxkit/internal/mcpoauth"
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
