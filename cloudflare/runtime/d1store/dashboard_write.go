package d1store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/audit"
	"robloxkit/internal/credential"
	"robloxkit/internal/dashboard"
	"time"
)

func stmt(q string, v ...any) d1driver.Statement {
	args := make([]driver.Value, len(v))
	for i, x := range v {
		args[i] = x
	}
	return d1driver.Statement{SQL: q, Args: args}
}

// guarded commits the state change and audit together. The guard is created
// only if ownership and the observed state still match inside the batch.
func (s *DashboardStore) guarded(ctx context.Context, query string, args []any, changes []d1driver.Statement, event audit.Event) error {
	id, err := uuid()
	if err != nil {
		return err
	}
	if event.CorrelationID == "" {
		event.CorrelationID = id
	}
	auditStmt, err := auditStatement(event, id)
	if err != nil {
		return err
	}
	statements := []d1driver.Statement{stmt("INSERT INTO d1_operation_guards(id) SELECT ? FROM ("+query+")", append([]any{id}, args...)...)}
	for _, c := range changes {
		c.Args = append(c.Args, id)
		statements = append(statements, c)
	}
	statements = append(statements, auditStmt, stmt("DELETE FROM d1_operation_guards WHERE id=?", id))
	results, err := runBatch(ctx, statements)
	if err != nil {
		return fmt.Errorf("dashboard update: %w", err)
	}
	if results[0].Changes != 1 {
		return dashboard.ErrNotFound
	}
	return nil
}

const guardExists = " AND EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)"

func eventFor(c, u, action, kind, id string, before, after map[string]string) audit.Event {
	return audit.Event{Actor: audit.Actor{UserID: u, Kind: audit.ActorUser}, UserID: u, Action: action, CorrelationID: c, TargetType: kind, TargetID: id, Before: before, After: after}
}
func (s *DashboardStore) RenameDevice(ctx context.Context, c, u, id, name string) error {
	if u == "" || id == "" || name == "" {
		return errors.New("invalid rename")
	}
	var old string
	if err := s.DB.QueryRowContext(ctx, "SELECT name FROM devices WHERE id=? AND user_id=?", id, u).Scan(&old); errors.Is(err, sql.ErrNoRows) {
		return dashboard.ErrNotFound
	} else if err != nil {
		return err
	}
	return s.guarded(ctx, "SELECT 1 FROM devices WHERE id=? AND user_id=? AND name=?", []any{id, u, old},
		[]d1driver.Statement{stmt("UPDATE devices SET name=? WHERE id=? AND user_id=?"+guardExists, name, id, u)},
		eventFor(c, u, "device.rename", "device", id, map[string]string{"name": old}, map[string]string{"name": name}))
}
func (s *DashboardStore) deviceStatus(ctx context.Context, c, u, id, status string, now time.Time) error {
	if u == "" || id == "" || now.IsZero() {
		return errors.New("invalid device status change")
	}
	var old string
	if err := s.DB.QueryRowContext(ctx, "SELECT status FROM devices WHERE id=? AND user_id=?", id, u).Scan(&old); errors.Is(err, sql.ErrNoRows) {
		return dashboard.ErrNotFound
	} else if err != nil {
		return err
	}
	if old == status {
		return nil
	}
	changes := []d1driver.Statement{stmt("UPDATE devices SET status=? WHERE id=? AND user_id=?"+guardExists, status, id, u)}
	action := "device.restore"
	if status == "revoked" {
		action = "device.revoke"
		changes = append(changes, stmt("UPDATE device_credentials SET revoked_at=? WHERE device_id=? AND user_id=? AND revoked_at IS NULL"+guardExists, timestamp(now), id, u))
	}
	return s.guarded(ctx, "SELECT 1 FROM devices WHERE id=? AND user_id=? AND status=?", []any{id, u, old}, changes, eventFor(c, u, action, "device", id, map[string]string{"status": old}, map[string]string{"status": status}))
}
func (s *DashboardStore) RevokeDevice(ctx context.Context, c string, now time.Time, u, id string) error {
	return s.deviceStatus(ctx, c, u, id, "revoked", now)
}
func (s *DashboardStore) RestoreDevice(ctx context.Context, c string, now time.Time, u, id string) error {
	return s.deviceStatus(ctx, c, u, id, "active", now)
}
func (s *DashboardStore) RotateDeviceCredential(ctx context.Context, c, u, id string) (string, error) {
	if u == "" || id == "" || len(s.Pepper) == 0 {
		return "", errors.New("invalid credential rotation")
	}
	plain, digest, err := credential.Generate("rks_", 24, s.Pepper)
	if err != nil {
		return "", err
	}
	cid, err := uuid()
	if err != nil {
		return "", err
	}
	// The INSERT is guarded by the same ownership check as the revocation.
	insert := stmt("INSERT INTO device_credentials(id,user_id,device_id,credential_digest) SELECT ?,?,?,? WHERE EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)", cid, u, id, digest[:])
	// guarded appends the guard id to every statement.
	err = s.guarded(ctx, "SELECT 1 FROM devices WHERE id=? AND user_id=? AND status='active'", []any{id, u},
		[]d1driver.Statement{stmt("UPDATE device_credentials SET revoked_at=strftime('%Y-%m-%dT%H:%M:%f','now')||'000000Z' WHERE device_id=? AND user_id=? AND revoked_at IS NULL"+guardExists, id, u), insert},
		eventFor(c, u, "device.credential_rotate", "device", id, nil, map[string]string{"credential_id": cid}))
	if err != nil {
		return "", err
	}
	return plain, nil
}
func (s *DashboardStore) SetConnectorTarget(ctx context.Context, c, u, g, d, studio string) error {
	if u == "" || g == "" || d == "" {
		return errors.New("invalid connector target")
	}
	var od, os sql.NullString
	if err := s.DB.QueryRowContext(ctx, "SELECT device_id,studio_session_id FROM oauth_grants WHERE id=? AND user_id=? AND revoked_at IS NULL", g, u).Scan(&od, &os); errors.Is(err, sql.ErrNoRows) {
		return dashboard.ErrNotFound
	} else if err != nil {
		return err
	}
	var sid any
	if studio != "" {
		sid = studio
	}
	query := "SELECT 1 FROM oauth_grants WHERE id=? AND user_id=? AND revoked_at IS NULL AND device_id IS ? AND studio_session_id IS ? AND EXISTS(SELECT 1 FROM devices WHERE id=? AND user_id=?) AND (? IS NULL OR EXISTS(SELECT 1 FROM studio_sessions WHERE id=? AND user_id=?))"
	var oldD, oldS any
	if od.Valid {
		oldD = od.String
	}
	if os.Valid {
		oldS = os.String
	}
	return s.guarded(ctx, query, []any{g, u, oldD, oldS, d, u, sid, sid, u},
		[]d1driver.Statement{stmt("UPDATE oauth_grants SET device_id=?,studio_session_id=? WHERE id=? AND user_id=?"+guardExists, d, sid, g, u)},
		eventFor(c, u, "connector.target", "connector_grant", g, map[string]string{"device_id": od.String, "studio_session_id": os.String}, map[string]string{"device_id": d, "studio_session_id": studio}))
}
func (s *DashboardStore) RevokeConnector(ctx context.Context, c string, now time.Time, u, g string) error {
	if u == "" || g == "" || now.IsZero() {
		return errors.New("invalid connector revocation")
	}
	var revoked sql.NullTime
	if err := s.DB.QueryRowContext(ctx, "SELECT revoked_at FROM oauth_grants WHERE id=? AND user_id=?", g, u).Scan(&revoked); errors.Is(err, sql.ErrNoRows) {
		return dashboard.ErrNotFound
	} else if err != nil {
		return err
	}
	if revoked.Valid {
		return nil
	}
	return s.guarded(ctx, "SELECT 1 FROM oauth_grants WHERE id=? AND user_id=? AND revoked_at IS NULL", []any{g, u},
		[]d1driver.Statement{
			stmt("UPDATE oauth_grants SET revoked_at=? WHERE id=? AND user_id=?"+guardExists, timestamp(now), g, u),
			stmt("UPDATE oauth_access_tokens SET revoked_at=COALESCE(revoked_at,?) WHERE grant_id=? AND user_id=?"+guardExists, timestamp(now), g, u),
			stmt("UPDATE oauth_refresh_tokens SET revoked_at=COALESCE(revoked_at,?) WHERE grant_id=? AND user_id=?"+guardExists, timestamp(now), g, u)},
		eventFor(c, u, "connector.revoke", "connector_grant", g, map[string]string{"revoked": "false"}, map[string]string{"revoked": "true"}))
}
