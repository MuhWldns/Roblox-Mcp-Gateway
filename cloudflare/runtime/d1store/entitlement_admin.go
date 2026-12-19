package d1store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/audit"
	"robloxkit/internal/entitlement"
	"time"
)

// atomic applies changes and an audit only when the predicate holds.
func (s *EntitlementStore) atomic(ctx context.Context, predicate string, args []any, changes []d1driver.Statement, e audit.Event) (bool, error) {
	id, err := uuid()
	if err != nil {
		return false, err
	}
	if e.CorrelationID == "" {
		e.CorrelationID = id
	}
	a, err := auditStatement(e, id)
	if err != nil {
		return false, err
	}
	q := []d1driver.Statement{stmt("INSERT INTO d1_operation_guards(id) SELECT ? FROM ("+predicate+")", append([]any{id}, args...)...)}
	for _, c := range changes {
		c.Args = append(c.Args, id)
		q = append(q, c)
	}
	q = append(q, a, stmt("DELETE FROM d1_operation_guards WHERE id=?", id))
	r, err := runBatch(ctx, q)
	if err != nil {
		return false, err
	}
	return r[0].Changes == 1, nil
}
func (s *EntitlementStore) TransferDevice(ctx context.Context, now time.Time, actor entitlement.AdminActor, license, old, newID, reason string) error {
	if license == "" || old == "" || newID == "" || old == newID {
		return errors.New("invalid transfer")
	}
	var user, binding string
	err := s.DB.QueryRowContext(ctx, `SELECT b.user_id,b.id FROM license_device_bindings b WHERE b.license_id=? AND b.device_id=? AND b.status='active'`, license, old).Scan(&user, &binding)
	if errors.Is(err, sql.ErrNoRows) {
		return entitlement.ErrBindingNotFound
	}
	if err != nil {
		return err
	}
	id, err := uuid()
	if err != nil {
		return err
	}
	gate := `EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`
	ok, err := s.atomic(ctx, `SELECT 1 FROM license_device_bindings WHERE id=? AND user_id=? AND device_id=? AND status='active' AND EXISTS(SELECT 1 FROM devices WHERE id=? AND user_id=?)`, []any{binding, user, old, newID, user},
		[]d1driver.Statement{
			stmt("UPDATE license_device_bindings SET device_id=? WHERE id=? AND "+gate, newID, binding),
			stmt("INSERT INTO license_transfer_requests(id,user_id,license_id,old_device_id,new_device_id,status,reason) SELECT ?,?,?,?,?,'completed',? WHERE "+gate, id, user, license, old, newID, reason)},
		audit.Event{Actor: audit.Actor{UserID: actor.UserID, Kind: audit.ActorAdmin}, Action: "license.transfer_device", CorrelationID: id, Reason: reason, UserID: user, TargetType: "license", TargetID: license, Before: map[string]string{"device_id": old}, After: map[string]string{"device_id": newID}, CreatedAt: now})
	if err != nil {
		return err
	}
	if !ok {
		return entitlement.ErrNotFound
	}
	return nil
}
func (s *EntitlementStore) RecoverIdentity(ctx context.Context, now time.Time, actor entitlement.AdminActor, user, identity, reason, evidence string) error {
	if user == "" {
		return errors.New("invalid recovery")
	}
	id, err := uuid()
	if err != nil {
		return err
	}
	gate := `EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`
	ok, err := s.atomic(ctx, "SELECT 1 FROM users WHERE id=?", []any{user}, []d1driver.Statement{
		stmt("UPDATE device_credentials SET revoked_at=? WHERE user_id=? AND revoked_at IS NULL AND "+gate, timestamp(now), user),
		stmt("UPDATE web_sessions SET revoked_at=? WHERE user_id=? AND revoked_at IS NULL AND "+gate, timestamp(now), user),
		stmt("INSERT INTO account_recovery_cases(id,user_id,status,reason,evidence_ref) SELECT ?,?,'completed',?,? WHERE "+gate, id, user, reason, evidence)},
		audit.Event{Actor: audit.Actor{UserID: actor.UserID, Kind: audit.ActorAdmin}, Action: "identity.recover", CorrelationID: id, Reason: reason, UserID: user, TargetType: "user", TargetID: user, After: map[string]string{"new_identity_id": identity}, CreatedAt: now})
	if err != nil {
		return err
	}
	if !ok {
		return entitlement.ErrNotFound
	}
	return nil
}
func (s *EntitlementStore) ExtendTrial(ctx context.Context, actor entitlement.AdminActor, id string, end time.Time, reason string) error {
	if id == "" || end.IsZero() {
		return errors.New("invalid extension")
	}
	var user string
	var current time.Time
	err := s.DB.QueryRowContext(ctx, "SELECT user_id,ends_at FROM trial_entitlements WHERE id=?", id).Scan(&user, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return entitlement.ErrNotFound
	}
	if err != nil {
		return err
	}
	if !end.After(current) {
		return entitlement.ErrInvalidExtension
	}
	ok, err := s.atomic(ctx, "SELECT 1 FROM trial_entitlements WHERE id=? AND ends_at=?", []any{id, timestamp(current)}, []d1driver.Statement{
		stmt("UPDATE trial_entitlements SET ends_at=?,extension_reason=?,extended_by=? WHERE id=? AND "+`EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`, timestamp(end), nullString(reason), nullString(actor.UserID), id)},
		audit.Event{Actor: audit.Actor{UserID: actor.UserID, Kind: audit.ActorAdmin}, Action: "trial.extend", Reason: reason, UserID: user, TargetType: "trial_entitlement", TargetID: id, Before: map[string]string{"ends_at": current.Format(time.RFC3339Nano)}, After: map[string]string{"ends_at": end.Format(time.RFC3339Nano)}})
	if err != nil {
		return err
	}
	if !ok {
		return entitlement.ErrInvalidExtension
	}
	return nil
}
func (s *EntitlementStore) CreateLicense(ctx context.Context, user, identity string, slots int) (entitlement.License, error) {
	var l entitlement.License
	if user == "" || slots <= 0 {
		return l, errors.New("invalid license")
	}
	id, err := uuid()
	if err != nil {
		return l, err
	}
	_, err = s.DB.ExecContext(ctx, "INSERT INTO licenses(id,user_id,roblox_identity_id,status,device_slots) VALUES (?,?,?,'active',?)", id, user, nullString(identity), slots)
	if err != nil {
		return l, err
	}
	return entitlement.License{ID: id, UserID: user, RobloxIdentityID: identity, DeviceSlots: slots, Status: "active"}, nil
}
func (s *EntitlementStore) CreateDevice(ctx context.Context, user, id, name string) error {
	if user == "" || id == "" {
		return errors.New("invalid device")
	}
	_, err := s.DB.ExecContext(ctx, "INSERT INTO devices(id,user_id,name,status) VALUES (?,?,?,'active')", id, user, name)
	return err
}
func (s *EntitlementStore) BindDeviceSlot(ctx context.Context, license, device string) (entitlement.Binding, error) {
	var b entitlement.Binding
	var user string
	err := s.DB.QueryRowContext(ctx, "SELECT user_id FROM licenses WHERE id=?", license).Scan(&user)
	if errors.Is(err, sql.ErrNoRows) {
		return b, entitlement.ErrNotFound
	}
	if err != nil {
		return b, err
	}
	id, err := uuid()
	if err != nil {
		return b, err
	}
	var ordinal int
	// Check capacity and allocate inside the same batch as the audit.
	guard, err := uuid()
	if err != nil {
		return b, err
	}
	a, err := auditStatement(audit.Event{Actor: audit.Actor{UserID: user, Kind: audit.ActorUser}, Action: "license.bind_slot", CorrelationID: guard, UserID: user, TargetType: "license_device_binding", TargetID: id, After: map[string]string{"license_id": license, "device_id": device}}, guard)
	if err != nil {
		return b, err
	}
	r, err := runBatch(ctx, []d1driver.Statement{
		stmt(`INSERT INTO d1_operation_guards(id) SELECT ? FROM licenses l JOIN devices d ON d.id=? AND d.user_id=l.user_id AND d.status='active' WHERE l.id=? AND l.status='active' AND (SELECT COUNT(*) FROM license_device_bindings WHERE license_id=l.id)<l.device_slots AND NOT EXISTS(SELECT 1 FROM license_device_bindings WHERE license_id=l.id AND device_id=d.id)`, guard, device, license),
		stmt(`INSERT INTO license_device_bindings(id,user_id,license_id,device_id,slot_ordinal,status) SELECT ?,?,?,?,COALESCE((SELECT MAX(slot_ordinal) FROM license_device_bindings WHERE license_id=?),0)+1,'active' WHERE EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`, id, user, license, device, license, guard),
		a, stmt("DELETE FROM d1_operation_guards WHERE id=?", guard)})
	if err != nil {
		return b, err
	}
	if r[0].Changes != 1 {
		return b, entitlement.ErrNoSlot
	}
	if err = s.DB.QueryRowContext(ctx, "SELECT slot_ordinal FROM license_device_bindings WHERE id=?", id).Scan(&ordinal); err != nil {
		return b, fmt.Errorf("read allocated slot: %w", err)
	}
	return entitlement.Binding{ID: id, UserID: user, LicenseID: license, DeviceID: device, SlotOrdinal: ordinal, Status: "active"}, nil
}
func (s *EntitlementStore) RevokeDevice(ctx context.Context, id string, when time.Time) error {
	var user string
	err := s.DB.QueryRowContext(ctx, "SELECT user_id FROM devices WHERE id=?", id).Scan(&user)
	if errors.Is(err, sql.ErrNoRows) {
		return entitlement.ErrNotFound
	}
	if err != nil {
		return err
	}
	gate := `EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`
	ok, err := s.atomic(ctx, "SELECT 1 FROM devices WHERE id=? AND user_id=?", []any{id, user}, []d1driver.Statement{
		stmt("UPDATE devices SET status='revoked' WHERE id=? AND "+gate, id),
		stmt("UPDATE license_device_bindings SET status='revoked',revoked_at=? WHERE device_id=? AND status='active' AND "+gate, timestamp(when), id),
		stmt("UPDATE device_credentials SET revoked_at=? WHERE device_id=? AND revoked_at IS NULL AND "+gate, timestamp(when), id)},
		audit.Event{Actor: audit.Actor{Kind: audit.ActorSystem}, Action: "device.revoke", UserID: user, TargetType: "device", TargetID: id, Before: map[string]string{"status": "active"}, After: map[string]string{"status": "revoked"}, CreatedAt: when})
	if err != nil {
		return err
	}
	if !ok {
		return entitlement.ErrNotFound
	}
	return nil
}
