//go:build js && wasm

package gatewayapp

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	_ "robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/cloudflare/runtime/d1store"
	"robloxkit/internal/appconfig"
	"robloxkit/internal/d1oauth"
	"robloxkit/internal/device"
)

// NewD1 composes the gateway with D1 persistence and a host-served artifact.
func NewD1(ctx context.Context, config appconfig.Server, logger *slog.Logger, artifact device.ExternalArtifact) (*App, error) {
	db, err := sql.Open("d1", "")
	if err != nil {
		return nil, fmt.Errorf("open D1: %w", err)
	}
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("check D1: %w", err)
	}
	clock := systemClock{}
	pepper := []byte(config.TokenPepper)
	oauth := d1oauth.New(db)
	return NewWithStores(ctx, config, logger, db, Stores{
		Login: d1store.NewIdentityStore(db), Sessions: d1store.NewSessionStore(db),
		Audit: d1store.NewAuditStore(db), Entitlements: d1store.NewEntitlementStore(db, clock),
		Devices: d1store.NewDeviceStore(db), Bridge: d1store.NewBridgeStore(db),
		Dashboard: d1store.NewDashboardStore(db, pepper), OAuth: oauth, Consent: oauth,
		Usage: d1store.NewUsageStore(db), ExternalArtifact: &artifact,
	})
}
