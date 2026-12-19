package mcpgateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"robloxkit/internal/mcpoauth"
)

func TestVersionShim(t *testing.T) {
	const body = `{"jsonrpc":"2.0","id":9007199254740993,"method":"tools/call","params":{"name":"search_game_tree"}}`
	g := &Gateway{cfg: Config{MaxRequestBytes: 1024}}
	for _, tt := range []struct {
		name, version, input string
		inject               bool
	}{
		{"no header", "", body, false},
		{"older protocol", "2025-11-25", body, false},
		{"compatibility header", "2026-07-28", body, true},
		{"explicit metadata", "2026-07-28", `{"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"existing"}}}`, false},
		{"invalid trailing JSON", "2026-07-28", body + "{}", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(tt.input))
			req.Header.Set("Mcp-Protocol-Version", tt.version)
			w := httptest.NewRecorder()
			g.withProtocolVersion(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, err := io.Copy(w, r.Body); err != nil {
					t.Fatal(err)
				}
			})).ServeHTTP(w, req)
			got := w.Body.String()
			if !tt.inject && got != tt.input {
				t.Fatalf("unexpected rewrite: %s", got)
			}
			if tt.inject && (!strings.Contains(got, `"io.modelcontextprotocol/protocolVersion":"2026-07-28"`) ||
				!strings.Contains(got, `"id":9007199254740993`)) {
				t.Fatalf("wrong metadata or request ID: %s", got)
			}
		})
	}
}

// Exercise the actual stateless SDK catalog with a synthetic authenticated
// request. No MySQL, relay, or running Studio is needed for tools/list.
func TestSessionCatalogScopes(t *testing.T) {
	for _, tt := range []struct {
		name               string
		scopes             []string
		wantRead, wantExec bool
	}{
		{"connect", []string{mcpoauth.ScopeConnect}, false, false},
		{"read", []string{mcpoauth.ScopeConnect, mcpoauth.ScopeStudioRead}, true, false},
		{"execute", []string{mcpoauth.ScopeConnect, mcpoauth.ScopeStudioExec}, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := Gateway{cfg: Config{Implementation: mcp.Implementation{Name: "fixture", Version: "1.0"}}}
			sdk := mcp.NewStreamableHTTPHandler(g.newSessionServer, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
			handler := auth.RequireBearerToken(func(context.Context, string, *http.Request) (*auth.TokenInfo, error) {
				return &auth.TokenInfo{UserID: "fixture", Scopes: tt.scopes, Expiration: time.Now().Add(time.Hour),
					Extra: map[string]any{extraTokenDigest: strings.Repeat("a", 64)}}, nil
			}, &auth.RequireBearerTokenOptions{})(sdk)
			req := httptest.NewRequest(http.MethodPost, "https://example.test/mcp",
				strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
			req.Header.Set("Authorization", "Bearer fixture")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Mcp-Protocol-Version", "2025-11-25")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			var response struct {
				Result *mcp.ListToolsResult `json:"result"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Result == nil {
				t.Fatalf("unexpected tools/list response: %d %s", w.Code, w.Body.String())
			}
			seen := map[string]bool{}
			for _, tool := range response.Result.Tools {
				seen[tool.Name] = true
				scope, known := officialToolScopes[tool.Name]
				if !known || !scopeAllowed(tt.scopes, scope) {
					t.Errorf("out-of-scope tool %q", tool.Name)
				}
			}
			if seen["search_game_tree"] != tt.wantRead || seen["execute_luau"] != tt.wantExec {
				t.Fatalf("unexpected catalog %v", seen)
			}
		})
	}
}
