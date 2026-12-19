package d1store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/device"
	"robloxkit/internal/session"
)

type SessionStore struct{ DB *sql.DB }

func NewSessionStore(db *sql.DB) *SessionStore { return &SessionStore{DB: db} }
func (s *SessionStore) Insert(ctx context.Context, v session.Session, digest [32]byte) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO web_sessions (id,user_id,token_digest,expires_at,revoked_at,created_at,last_seen_at) VALUES (?,?,?,?,?,?,?)`, v.ID, v.UserID, digest[:], v.ExpiresAt.UTC(), nullableTime(v.RevokedAt), v.CreatedAt.UTC(), optionalTime(v.LastSeenAt))
	return err
}
func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC()
}
func optionalTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC()
}

func (s *SessionStore) ValidateAndTouch(ctx context.Context, digest [32]byte, when time.Time) (session.Session, error) {
	var v session.Session
	err := s.DB.QueryRowContext(ctx, `UPDATE web_sessions SET last_seen_at = ? WHERE token_digest = ? AND revoked_at IS NULL AND expires_at > ? RETURNING id,user_id,expires_at,created_at`, when.UTC(), digest[:], when.UTC()).Scan(&v.ID, &v.UserID, &v.ExpiresAt, &v.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		var revoked sql.NullTime
		var expiry time.Time
		e := s.DB.QueryRowContext(ctx, `SELECT revoked_at,expires_at FROM web_sessions WHERE token_digest = ?`, digest[:]).Scan(&revoked, &expiry)
		if errors.Is(e, sql.ErrNoRows) {
			return v, session.ErrNotFound
		}
		if e != nil {
			return v, e
		}
		if revoked.Valid {
			return v, session.ErrRevoked
		}
		return v, session.ErrExpired
	}
	if err != nil {
		return v, fmt.Errorf("touch session: %w", err)
	}
	v.LastSeenAt = when.UTC()
	return v, nil
}
func (s *SessionStore) Rotate(ctx context.Context, old [32]byte, next session.Session, digest [32]byte, when time.Time) error {
	// The guard exists only within this atomic batch. A failed eligibility check
	// creates no guard and therefore no replacement session.
	a := func(v ...driver.Value) []driver.Value { return v }
	results, err := runBatch(ctx, []d1driver.Statement{
		{SQL: `INSERT INTO d1_operation_guards(id) SELECT ? FROM web_sessions WHERE token_digest=? AND user_id=? AND revoked_at IS NULL AND expires_at > ?`, Args: a(next.ID, old[:], next.UserID, timestamp(when))},
		{SQL: `UPDATE web_sessions SET revoked_at=? WHERE token_digest=? AND EXISTS (SELECT 1 FROM d1_operation_guards WHERE id=?)`, Args: a(timestamp(when), old[:], next.ID)},
		{SQL: `INSERT INTO web_sessions(id,user_id,token_digest,expires_at,created_at,last_seen_at) SELECT ?,?,?,?,?,? WHERE EXISTS (SELECT 1 FROM d1_operation_guards WHERE id=?)`, Args: a(next.ID, next.UserID, digest[:], timestamp(next.ExpiresAt), timestamp(next.CreatedAt), optionalTimestamp(next.LastSeenAt), next.ID)},
		{SQL: `DELETE FROM d1_operation_guards WHERE id=?`, Args: a(next.ID)},
	})
	if err != nil {
		return fmt.Errorf("rotate session: %w", err)
	}
	if results[0].Changes != 1 {
		return session.ErrRevoked
	}
	return nil
}
func timestamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000000000Z") }
func optionalTimestamp(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return timestamp(t)
}
func (s *SessionStore) Revoke(ctx context.Context, id string, when time.Time) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE web_sessions SET revoked_at=COALESCE(revoked_at,?) WHERE id=?`, when.UTC(), id)
	return err
}
func (s *SessionStore) RevokeAll(ctx context.Context, id string, when time.Time) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE web_sessions SET revoked_at=COALESCE(revoked_at,?) WHERE user_id=? AND revoked_at IS NULL`, when.UTC(), id)
	return err
}

type DeviceStore struct{ DB *sql.DB }

func NewDeviceStore(db *sql.DB) *DeviceStore { return &DeviceStore{DB: db} }
func (s *DeviceStore) InsertEnrollmentCode(ctx context.Context, c device.EnrollmentCode) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO device_enrollment_codes(id,user_id,code_digest,expires_at) VALUES (?,?,?,?)`, c.ID, c.UserID, c.CodeDigest[:], c.ExpiresAt.UTC())
	return err
}
func (s *DeviceStore) ConsumeEnrollmentCode(ctx context.Context, digest [32]byte, now time.Time) (device.EnrollmentRecord, error) {
	var r device.EnrollmentRecord
	// UPDATE RETURNING is the single-use linearization point.
	err := s.DB.QueryRowContext(ctx, `UPDATE device_enrollment_codes SET consumed_at=? WHERE code_digest=? AND consumed_at IS NULL AND expires_at>? AND EXISTS (SELECT 1 FROM user_identities i WHERE i.user_id=device_enrollment_codes.user_id AND i.provider IN ('dashboard','roblox') AND i.status='active') RETURNING id,user_id,(SELECT id FROM user_identities WHERE user_id=device_enrollment_codes.user_id AND provider IN ('dashboard','roblox') AND status='active' ORDER BY provider,id LIMIT 1),(SELECT provider FROM user_identities WHERE user_id=device_enrollment_codes.user_id AND provider IN ('dashboard','roblox') AND status='active' ORDER BY provider,id LIMIT 1),(SELECT provider_subject FROM user_identities WHERE user_id=device_enrollment_codes.user_id AND provider IN ('dashboard','roblox') AND status='active' ORDER BY provider,id LIMIT 1)`, now.UTC(), digest[:], now.UTC()).Scan(&r.ID, &r.UserID, &r.IdentityID, &r.Provider, &r.ProviderSubject)
	if errors.Is(err, sql.ErrNoRows) {
		var consumed, expiry sql.NullTime
		e := s.DB.QueryRowContext(ctx, `SELECT consumed_at,expires_at FROM device_enrollment_codes WHERE code_digest=?`, digest[:]).Scan(&consumed, &expiry)
		if errors.Is(e, sql.ErrNoRows) {
			return r, device.ErrCodeNotFound
		}
		if e != nil {
			return r, e
		}
		if consumed.Valid {
			return r, device.ErrCodeConsumed
		}
		if !now.Before(expiry.Time) {
			return r, device.ErrCodeExpired
		}
		return r, errors.New("enrollment owner has no account identity")
	}
	return r, err
}
func (s *DeviceStore) AccountIdentity(ctx context.Context, userID string) (device.AccountIdentity, error) {
	var r device.AccountIdentity
	var display sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT id,provider,provider_subject,display_name FROM user_identities WHERE user_id=? AND provider IN ('dashboard','roblox') AND status='active' ORDER BY provider,id LIMIT 1`, userID).Scan(&r.IdentityID, &r.Provider, &r.Subject, &display)
	r.DisplayName = display.String
	return r, err
}
