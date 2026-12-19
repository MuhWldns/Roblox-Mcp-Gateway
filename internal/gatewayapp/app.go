// Package gatewayapp composes the gateway handlers and their dependencies.
package gatewayapp

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"

	"path/filepath"
	"strings"

	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"robloxkit/internal/appconfig"
	"robloxkit/internal/audit"
	"robloxkit/internal/bridgehub"
	"robloxkit/internal/dashboard"
	"robloxkit/internal/dashboardauth"
	"robloxkit/internal/device"
	"robloxkit/internal/entitlement"
	"robloxkit/internal/health"
	"robloxkit/internal/httpserver"
	"robloxkit/internal/mcpgateway"
	"robloxkit/internal/mcpoauth"
	"robloxkit/internal/metrics"
	"robloxkit/internal/mysqlstore"
	"robloxkit/internal/session"
	"robloxkit/pkg/bridgeproto"
)

const defaultSessionLifetime = 12 * time.Hour

// systemClock pins policy evaluation to wall time.
type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

// slogWriter adapts the standard library logger — the health probes' failure
// notes — onto the structured JSON logger.
type slogWriter struct {
	logger *slog.Logger
}

func (w slogWriter) Write(p []byte) (int, error) {
	if msg := strings.TrimSpace(string(p)); msg != "" {
		w.logger.Warn(msg)
	}
	return len(p), nil
}

// App owns the gateway handler and lifecycle resources.
type App struct {
	Handler http.Handler
	Gate    *health.Gate
	Work    *httpserver.WorkGate
	Hub     *bridgehub.Hub
	Limits  *httpserver.Limiter
	DB      *sql.DB
}

// New opens the configured database and composes the gateway.
func New(ctx context.Context, config appconfig.Server, logger *slog.Logger) (*App, error) {
	db, err := mysqlstore.Open(ctx, config.MySQLDSN, mysqlstore.PoolConfig{
		MaxOpenConns: config.MySQLMaxOpenConns,
		MaxIdleConns: config.MySQLMaxIdleConns,
	})
	if err != nil {
		return nil, fmt.Errorf("database open failed: %w", err)
	}

	pepper := []byte(config.TokenPepper)
	clock := systemClock{}
	auditService := audit.NewService(mysqlstore.NewAuditStore(db))
	stores := Stores{
		Login:        mysqlstore.NewIdentityStore(db),
		Sessions:     mysqlstore.NewSessionStore(db),
		Audit:        mysqlstore.NewAuditStore(db),
		Entitlements: mysqlstore.NewEntitlementStore(db, clock, auditService),
		Devices:      mysqlstore.NewDeviceStore(db),
		Bridge:       bridgehub.NewSQLStore(db),
		Dashboard:    mysqlstore.NewDashboardStore(db, auditService, pepper),
		OAuth:        mysqlstore.NewOAuthStore(db),
		Usage:        mysqlstore.NewUsageStore(db),
	}
	return NewWithStores(ctx, config, logger, db, stores)
}

// Stores contains the persistence contracts shared by native and Worker deployments.
type Stores struct {
	Login        dashboardauth.Store
	Sessions     session.Store
	Audit        audit.Store
	Entitlements entitlement.Store
	Devices      interface {
		device.EnrollmentStore
		httpserver.IdentityReader
	}
	Bridge           bridgehub.Store
	Dashboard        dashboard.Store
	OAuth            mcpoauth.Store
	Usage            mcpgateway.UsageRecorder
	Consent          mcpoauth.ConsentWriter
	ExternalArtifact *device.ExternalArtifact
}

// NewWithStores composes the gateway around an already-open database.
func NewWithStores(ctx context.Context, config appconfig.Server, logger *slog.Logger, db *sql.DB, stores Stores) (*App, error) {
	ready := false
	defer func() {
		if !ready {
			_ = db.Close()
		}
	}()
	pepper := []byte(config.TokenPepper)
	clock := systemClock{}

	login, err := dashboardauth.New(pepper, stores.Login)
	if err != nil {
		return nil, fmt.Errorf("dashboard login setup failed: %w", err)
	}

	sessions := session.NewService(stores.Sessions, pepper, sessionLifetime())
	auditService := audit.NewService(stores.Audit)
	entitlements := entitlement.NewService(stores.Entitlements, clock)
	deviceStore := stores.Devices

	enrollment, err := device.NewEnrollment(deviceStore, entitlements, pepper, time.Now)
	if err != nil {
		return nil, fmt.Errorf("enrollment setup failed: %w", err)
	}
	enrollment.VerificationBaseURL = config.PublicAppURL.String()

	artifact := device.Artifact{
		Version:  env("BRIDGE_ARTIFACT_VERSION", "0.1.0"),
		Filename: env("BRIDGE_ARTIFACT_FILENAME", "RobloxBridge.exe"),
		Path:     env("BRIDGE_ARTIFACT_PATH", filepath.Join("bin", "RobloxBridge.exe")),
	}
	var download *device.DownloadHandler
	var downloadMetadata *device.DownloadMetadataHandler
	if stores.ExternalArtifact != nil {
		download, downloadMetadata, err = device.NewExternalDownloads(sessions, *stores.ExternalArtifact)
	} else {
		download, err = device.NewDownloadHandler(sessions, artifact)
		if err == nil {
			downloadMetadata, err = device.NewDownloadMetadataHandler(sessions, artifact)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("bridge artifact unavailable: %w", err)
	}
	// The OAuth discovery documents share the gateway origin: the issuer is
	// the public MCP resource origin, so the /mcp challenge, the well-known
	// document locations, and the issuer claim always agree.
	resource := config.MCPResourceURL
	issuer := &url.URL{Scheme: resource.Scheme, Host: resource.Host}
	metadata, err := mcpoauth.NewMetadata(issuer, resource, mcpoauth.SupportedScopes)
	if err != nil {
		return nil, fmt.Errorf("oauth metadata setup failed: %w", err)
	}

	dashboard := stores.Dashboard
	oauthStore := stores.OAuth
	// The readiness gate wraps the pool ping: while it is open, probes
	// reflect the database; once shutdown marks it unready, every probe
	// answers unavailable immediately without touching the pool.
	runtimeMetrics := metrics.New(time.Now())
	gate := health.NewGate(db, logger)
	probes := health.NewHandler(gate, log.New(slogWriter{logger: logger}, "", 0))

	// The Bridge hub serves the device-authenticated /bridge WebSocket
	// mount. Relayed MCP tool delivery lands with the connector gateway
	// wiring; the hub alone already carries hello, heartbeat, and
	// revocation traffic.
	var gatewayHandler func(ctx context.Context, device bridgehub.Device, env bridgeproto.Envelope)
	hub, err := bridgehub.NewHub(bridgehub.Config{
		Store:             stores.Bridge,
		Entitlements:      entitlements,
		Pepper:            pepper,
		HeartbeatInterval: config.BridgeHeartbeatInterval,
		HeartbeatTimeout:  config.BridgeTimeout,
		QueueDepth:        config.BridgeQueueLimit,
		Metrics:           runtimeMetrics,
		MaxEnvelopeBytes:  config.BridgeMaxMessageBytes,
		OnEnvelope: func(ctx context.Context, device bridgehub.Device, env bridgeproto.Envelope) {
			if gatewayHandler != nil {
				gatewayHandler(ctx, device, env)
			}
		},
	})
	if err != nil {
		return nil, fmt.Errorf("bridge hub setup failed: %w", err)
	}

	defer func() {
		if !ready {
			hub.Shutdown()
		}
	}()
	// The work gate fronts the MCP and WSS mounts: shutdown refuses new
	// work through it and drains admitted MCP requests before the hub
	// closes.
	work := httpserver.NewWorkGate()

	// Endpoint rate limits: one conservative default per class, keyed by
	// remote host for unauthenticated endpoints and by session user for
	// admin executes. The /mcp class is an outer brake on top of the
	// per-grant limiter inside the MCP gateway itself.
	limits, err := httpserver.NewLimiter(httpserver.LimiterConfig{
		Budgets: map[httpserver.Class]httpserver.Budget{
			httpserver.ClassLogin:  {Burst: 10, Refill: 10, Interval: time.Minute, MaxInFlight: 2},
			httpserver.ClassOAuth:  {Burst: 20, Refill: 20, Interval: time.Minute},
			httpserver.ClassEnroll: {Burst: 20, Refill: 20, Interval: time.Minute},
			httpserver.ClassWSS:    {Burst: 10, Refill: 10, Interval: time.Minute},
			httpserver.ClassAdmin:  {Burst: 20, Refill: 20, Interval: time.Minute},
			httpserver.ClassMCP:    {Burst: 120, Refill: 120, Interval: time.Minute, MaxInFlight: 8},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("rate limiter setup failed: %w", err)
	}

	// The connector OAuth provider (authorize, consent, token, register,
	// revoke) and the MCP gateway share the public origin and the oauth
	// pepper. The per-grant limiter inside the gateway bounds tool-call
	// rates; the outer ClassMCP budget above is an additional brake.
	mcpLimiter, err := httpserver.NewMCPLimiter(httpserver.MCPLimiterConfig{
		Requests:    240,
		Window:      time.Minute,
		MaxInFlight: 8,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp limiter setup failed: %w", err)
	}
	provider, err := mcpoauth.NewProvider(mcpoauth.Config{
		ConsentWriter: stores.Consent,
		Resource:      resource,
		Store:         oauthStore,
		DB:            db,
		Audits:        auditService,
		Entitlements:  entitlements,
		Sessions:      sessions,
		Identities:    deviceStore,
		Pepper:        pepper,
		LoginPath:     "/login",
	})
	if err != nil {
		return nil, fmt.Errorf("oauth provider setup failed: %w", err)
	}
	gateway, err := mcpgateway.NewGateway(mcpgateway.Config{
		OAuth:          oauthStore,
		Store:          stores.Bridge,
		Entitlements:   entitlements,
		Audit:          auditService,
		Registry:       hub.Registry(),
		Pending:        mcpgateway.NewPending(256),
		Limiter:        mcpLimiter,
		Metrics:        runtimeMetrics,
		Pepper:         pepper,
		Resource:       resource.String(),
		AllowedOrigins: []string{config.AllowedOrigin.String()},
		Implementation: mcp.Implementation{Name: "RobloxKit Remote Gateway", Version: "1.0"},
		Usage:          stores.Usage,
		Now:            time.Now,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp gateway setup failed: %w", err)
	}
	gatewayHandler = gateway.HandleEnvelope

	// The administration surface is enabled unconditionally; the configured
	// ADMIN_USER_IDS decide who may execute. An empty list leaves every
	// endpoint answering 403.
	router, err := httpserver.NewRouter(httpserver.Config{
		Limits: limits,

		Sessions:         sessions,
		Login:            login,
		IdentityReader:   deviceStore,
		Entitlements:     entitlements,
		Download:         download,
		DownloadMetadata: downloadMetadata,
		Enrollment:       enrollment,
		Dashboard:        dashboard,
		Registry:         httpserver.NewBridgeRegistry(hub.Registry()),
		Admin: &httpserver.AdminConfig{
			Entitlements: entitlements,
			OAuth:        oauthStore,
			AdminUsers:   splitAndTrim(env("ADMIN_USER_IDS", ""), ","),
		},
		Metrics: func() metrics.Snapshot {
			depth, capacity := gateway.AuditQueueSnapshot()
			return runtimeMetrics.Snapshot(time.Now(), depth, capacity, uint64(gateway.SuccessAuditDropped()))
		},
		Health:         probes,
		Metadata:       &metadata,
		MCP:            work.MCP(gateway.Handler()),
		OAuth:          provider.Handler(),
		Bridge:         work.WSS(hub),
		AllowedOrigin:  config.AllowedOrigin,
		TrustedProxies: config.TrustedProxies,
		StaticDir:      env("WEB_STATIC_DIR", ""),
	})
	if err != nil {
		return nil, fmt.Errorf("router setup failed: %w", err)
	}

	ready = true
	return &App{Handler: router, Gate: gate, Work: work, Hub: hub, DB: db, Limits: limits}, nil
}
func sessionLifetime() time.Duration {
	if parsed, err := time.ParseDuration(os.Getenv("SESSION_LIFETIME")); err == nil && parsed > 0 {
		return parsed
	}
	return defaultSessionLifetime
}

// splitAndTrim splits s by sep and trims whitespace from every element.
// An empty input produces a nil slice, not ["\"].
func splitAndTrim(s, sep string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
