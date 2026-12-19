package d1store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"

	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/dashboardauth"
)

type IdentityStore struct{ DB *sql.DB }

func NewIdentityStore(db *sql.DB) *IdentityStore { return &IdentityStore{DB: db} }
func uuid() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
func (s *IdentityStore) UpsertDashboardIdentity(ctx context.Context, identity dashboardauth.Identity) (dashboardauth.User, error) {
	var out dashboardauth.User
	if identity.Subject == "" {
		return out, errors.New("empty identity subject")
	}
	uid, err := uuid()
	if err != nil {
		return out, err
	}
	iid, err := uuid()
	if err != nil {
		return out, err
	}
	a := func(v ...driver.Value) []driver.Value { return v }
	_, err = runBatch(ctx, []d1driver.Statement{
		{SQL: `INSERT INTO users(id) SELECT ? WHERE NOT EXISTS (SELECT 1 FROM user_identities WHERE provider=? AND provider_subject=?)`, Args: a(uid, dashboardauth.Provider, identity.Subject)},
		{SQL: `INSERT INTO user_identities(id,user_id,provider,provider_subject,display_name) SELECT ?,?,?,?,? WHERE EXISTS (SELECT 1 FROM users WHERE id=?)`, Args: a(iid, uid, dashboardauth.Provider, identity.Subject, identity.DisplayName, uid)},
		{SQL: `UPDATE user_identities SET display_name=? WHERE provider=? AND provider_subject=? AND status='active' AND EXISTS (SELECT 1 FROM users WHERE id=user_identities.user_id AND status='active')`, Args: a(identity.DisplayName, dashboardauth.Provider, identity.Subject)},
	})
	if err != nil {
		return out, fmt.Errorf("upsert identity: %w", err)
	}
	var display sql.NullString
	err = s.DB.QueryRowContext(ctx, `SELECT u.id,i.id,i.provider_subject,i.display_name FROM user_identities i JOIN users u ON u.id=i.user_id WHERE i.provider=? AND i.provider_subject=? AND i.status='active' AND u.status='active'`, dashboardauth.Provider, identity.Subject).Scan(&out.ID, &out.IdentityID, &out.Subject, &display)
	if errors.Is(err, sql.ErrNoRows) {
		return out, dashboardauth.ErrDenied
	}
	out.DisplayName = display.String
	return out, err
}
func (s *IdentityStore) CreateDashboardAccount(ctx context.Context, identity dashboardauth.Identity, hash []byte) (string, error) {
	uid, err := uuid()
	if err != nil {
		return "", err
	}
	iid, err := uuid()
	if err != nil {
		return "", err
	}
	a := func(v ...driver.Value) []driver.Value { return v }
	_, err = runBatch(ctx, []d1driver.Statement{
		{SQL: `INSERT INTO users(id) VALUES (?)`, Args: a(uid)},
		{SQL: `INSERT INTO user_identities(id,user_id,provider,provider_subject,display_name) VALUES (?,?,?,?,?)`, Args: a(iid, uid, dashboardauth.Provider, identity.Subject, identity.DisplayName)},
		{SQL: `INSERT INTO dashboard_credentials(user_id,password_hash) VALUES (?,?)`, Args: a(uid, hash)},
	})
	if err != nil {
		var exists int
		e := s.DB.QueryRowContext(ctx, `SELECT 1 FROM user_identities WHERE provider=? AND provider_subject=?`, dashboardauth.Provider, identity.Subject).Scan(&exists)
		if e == nil {
			return "", dashboardauth.ErrExists
		}
		return "", fmt.Errorf("create account: %w", err)
	}
	return uid, nil
}
func (s *IdentityStore) DashboardPassword(ctx context.Context, subject string) (string, []byte, error) {
	var uid string
	var hash []byte
	err := s.DB.QueryRowContext(ctx, `SELECT u.id,c.password_hash FROM user_identities i JOIN users u ON u.id=i.user_id JOIN dashboard_credentials c ON c.user_id=u.id WHERE i.provider=? AND i.provider_subject=? AND i.status='active' AND u.status='active'`, dashboardauth.Provider, subject).Scan(&uid, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, dashboardauth.ErrDenied
	}
	return uid, hash, err
}
