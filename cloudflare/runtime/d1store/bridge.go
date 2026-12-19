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
	DB *sql.DB
}

func NewBridgeStore(db *sql.DB) *BridgeStore { return &BridgeStore{bridgehub.NewSQLStore(db), db} }

var _ bridgehub.Store = (*BridgeStore)(nil)

func (s *BridgeStore) SyncActiveStudioSession(ctx context.Context, user, device string) error {
	id, err := uuid()
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO studio_sessions(id,user_id,device_id,studio_id,status,started_at)
 SELECT ?,?,?,'Studio Session 1','active',?
 WHERE NOT EXISTS(SELECT 1 FROM studio_sessions WHERE user_id=? AND device_id=? AND status='active')`, id, user, device, time.Now().UTC(), user, device)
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
