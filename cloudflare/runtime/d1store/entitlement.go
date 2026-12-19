package d1store

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/audit"
	"robloxkit/internal/entitlement"
	"time"
)

type EntitlementStore struct {
	DB    *sql.DB
	Clock entitlement.Clock
}

func NewEntitlementStore(db *sql.DB, clock entitlement.Clock) *EntitlementStore {
	return &EntitlementStore{db, clock}
}
func (s *EntitlementStore) Authorize(ctx context.Context, now time.Time, sub entitlement.Subject) (entitlement.Decision, error) {
	// Personal-use access has no expiry. Historical trial rows are retained
	// for audit/history only and never gate an account.
	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM licenses WHERE user_id=? AND status='active'`, sub.UserID).Scan(&count); err != nil {
		return entitlement.Decision{}, err
	}
	return entitlement.Decision{Active: true, LicenseActive: count > 0}, nil
}
func (s *EntitlementStore) BindFirstDevice(ctx context.Context, now time.Time, in entitlement.FirstDeviceBinding) (entitlement.Entitlement, entitlement.Binding, error) {
	var empty entitlement.Entitlement
	var no entitlement.Binding
	if in.UserID == "" || in.Provider == "" || in.ProviderSubject == "" || in.DeviceID == "" || in.CredentialDigest == [32]byte{} {
		return empty, no, errors.New("invalid first device binding")
	}
	var fp any
	if in.FingerprintHash != "" {
		b, err := hex.DecodeString(in.FingerprintHash)
		if err != nil || len(b) != 32 {
			return empty, no, errors.New("invalid fingerprint")
		}
		fp = b
	}
	var ent entitlement.Entitlement
	guard, err := uuid()
	if err != nil {
		return empty, no, err
	}
	cid, err := uuid()
	if err != nil {
		return empty, no, err
	}
	// The eligibility predicate is evaluated inside the same D1 transaction
	// as every write. A competing claim invalidates the predicate.
	query := `INSERT INTO d1_operation_guards(id) SELECT ?
 WHERE EXISTS(SELECT 1 FROM users u JOIN user_identities i ON i.user_id=u.id WHERE u.id=? AND u.status='active' AND i.provider=? AND i.provider_subject=? AND i.status='active')
 AND NOT EXISTS(SELECT 1 FROM devices WHERE fingerprint_hash=? AND id<>?)
 AND `
	args := []any{guard, in.UserID, in.Provider, in.ProviderSubject, fp, in.DeviceID}
	query += `NOT EXISTS(SELECT 1 FROM devices WHERE id=? AND (user_id<>? OR status<>'active'))`
	args = append(args, in.DeviceID, in.UserID)
	statements := []d1driver.Statement{stmt(query, args...)}
	gate := `EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`
	name := in.Name
	if name == "" {
		name = in.DeviceID
	}
	statements = append(statements,
		stmt(`INSERT INTO devices(id,user_id,name,hostname,platform,bridge_version,fingerprint_hash) SELECT ?,?,?,?,?,?,? WHERE `+gate+` AND NOT EXISTS(SELECT 1 FROM devices WHERE id=?)`, in.DeviceID, in.UserID, name, nullString(in.Hostname), nullString(in.Platform), nullString(in.BridgeVersion), fp, guard, in.DeviceID),
		stmt(`UPDATE devices SET name=COALESCE(NULLIF(?,''),name),hostname=COALESCE(NULLIF(?,''),hostname),platform=COALESCE(NULLIF(?,''),platform),bridge_version=COALESCE(NULLIF(?,''),bridge_version),fingerprint_hash=COALESCE(?,fingerprint_hash) WHERE id=? AND user_id=? AND `+gate, in.Name, in.Hostname, in.Platform, in.BridgeVersion, fp, in.DeviceID, in.UserID, guard),
		stmt(`UPDATE device_credentials SET revoked_at=? WHERE device_id=? AND user_id=? AND revoked_at IS NULL AND `+gate, timestamp(now), in.DeviceID, in.UserID, guard),
		stmt(`INSERT INTO device_credentials(id,user_id,device_id,credential_digest) SELECT ?,?,?,? WHERE `+gate, cid, in.UserID, in.DeviceID, in.CredentialDigest[:], guard))
	action := "device.bind"
	targetType := "device"
	target := in.DeviceID
	correlation := in.AuditCorrelation
	if correlation == "" {
		correlation = guard
	}
	auditStmt, err := auditStatement(audit.Event{Actor: audit.Actor{UserID: in.UserID, Kind: audit.ActorUser}, UserID: in.UserID, Action: action, CorrelationID: correlation, TargetType: targetType, TargetID: target, After: map[string]string{"device_id": in.DeviceID}, CreatedAt: now}, guard)
	if err != nil {
		return empty, no, err
	}
	statements = append(statements, auditStmt, stmt("DELETE FROM d1_operation_guards WHERE id=?", guard))
	results, err := runBatch(ctx, statements)
	if err != nil {
		// Unique historical provider subjects and fingerprints reject the entire batch.
		var owner string
		if fp != nil && s.DB.QueryRowContext(ctx, `SELECT user_id FROM devices WHERE fingerprint_hash=? AND id<>?`, fp, in.DeviceID).Scan(&owner) == nil {
			return empty, no, entitlement.ErrDeviceAlreadyUsed
		}
		return empty, no, fmt.Errorf("bind first device: %w", err)
	}
	if results[0].Changes != 1 {
		var owner, status string
		if fp != nil && s.DB.QueryRowContext(ctx, `SELECT user_id FROM devices WHERE fingerprint_hash=? AND id<>?`, fp, in.DeviceID).Scan(&owner) == nil {
			return empty, no, entitlement.ErrDeviceAlreadyUsed
		}
		if s.DB.QueryRowContext(ctx, `SELECT user_id,status FROM devices WHERE id=?`, in.DeviceID).Scan(&owner, &status) == nil {
			if owner != in.UserID {
				return empty, no, entitlement.ErrDeviceOwnedByOther
			}
			if status != "active" {
				return empty, no, errors.New("device is revoked")
			}
		}
		return empty, no, errors.New("device binding rejected")
	}
	return ent, entitlement.Binding{UserID: in.UserID, DeviceID: in.DeviceID, Status: "active"}, nil
}
