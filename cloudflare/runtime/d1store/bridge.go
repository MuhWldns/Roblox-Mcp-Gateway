package d1store

import (
	"context"
	"database/sql"
	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/bridgehub"
	"time"
)

// BridgeStore reuses the SQL store's portable single-statement methods.
// Transactional and MySQL-specific methods are implemented below for D1.
type BridgeStore struct {
	*bridgehub.SQLStore
	DB  *sql.DB
	now func() time.Time
}

func NewBridgeStore(db *sql.DB) *BridgeStore {
	return &BridgeStore{SQLStore: bridgehub.NewSQLStore(db), DB: db, now: time.Now}
}

// DeviceAccessSQL grants personal access when the user has no licenses, and
// otherwise requires an active, non-revoked binding to an active license.
// Callers provide aliases u and d and a UTC timestamp as the sole argument.
const DeviceAccessSQL = `EXISTS (
	SELECT 1 FROM user_identities i
	WHERE i.user_id=u.id AND i.provider IN ('dashboard','roblox') AND i.status='active'
)
AND EXISTS (
	SELECT 1 FROM device_credentials c
	WHERE c.user_id=u.id AND c.device_id=d.id AND c.revoked_at IS NULL
	AND (c.expires_at IS NULL OR c.expires_at > ?)
)
AND (
	NOT EXISTS (SELECT 1 FROM licenses l WHERE l.user_id=u.id)
	OR EXISTS (
		SELECT 1 FROM license_device_bindings b
		JOIN licenses l ON l.id=b.license_id AND l.user_id=b.user_id
		WHERE b.user_id=u.id AND b.device_id=d.id AND b.status='active'
		AND b.revoked_at IS NULL AND l.status='active'
	)
)`

var _ bridgehub.Store = (*BridgeStore)(nil)

func (s *BridgeStore) HasActiveDeviceBinding(ctx context.Context, user, device string) (bool, error) {
	var active int
	err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users u JOIN devices d ON d.user_id=u.id WHERE u.id=? AND d.id=? AND u.status='active' AND d.status='active' AND `+DeviceAccessSQL+`)`, user, device, timestamp(s.now().UTC())).Scan(&active)
	return active != 0, err
}

func (s *BridgeStore) SyncActiveStudioSession(ctx context.Context, user, device string) error {
	id, err := uuid()
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO studio_sessions(id,user_id,device_id,studio_id,status,started_at)
 SELECT ?,?,?,'Studio Session 1','active',?
 WHERE NOT EXISTS(SELECT 1 FROM studio_sessions WHERE user_id=? AND device_id=? AND status='active')`, id, user, device, s.now().UTC(), user, device)
	return err
}
func (s *BridgeStore) RecordConnect(ctx context.Context, user, device string, now time.Time) (string, error) {
	id, err := uuid()
	if err != nil {
		return "", err
	}
	_, err = runBatch(ctx, []d1driver.Statement{
		stmt(`UPDATE devices SET reconnect_count=reconnect_count+1 WHERE id=? AND user_id=? AND EXISTS(SELECT 1 FROM bridge_connections WHERE device_id=? AND user_id=?)`, device, user, device, user),
		stmt("INSERT INTO bridge_connections(id,user_id,device_id,connected_at) VALUES (?,?,?,?)", id, user, device, timestamp(now)),
	})
	if err != nil {
		return "", err
	}
	return id, nil
}
