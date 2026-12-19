package mysqlstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"robloxkit/internal/dashboardauth"
)

// IdentityStore transactionally binds a local dashboard account to exactly one
// internal user. The provider namespace isolates existing Roblox subjects.
type IdentityStore struct {
	DB *sql.DB
}

func NewIdentityStore(db *sql.DB) *IdentityStore {
	return &IdentityStore{DB: db}
}

func (s *IdentityStore) UpsertDashboardIdentity(ctx context.Context, identity dashboardauth.Identity) (dashboardauth.User, error) {
	if ctx == nil {
		return dashboardauth.User{}, errors.New("mysqlstore: nil context")
	}
	subject := identity.Subject
	if subject == "" {
		return dashboardauth.User{}, errors.New("mysqlstore: empty dashboard subject")
	}
	if s == nil || s.DB == nil {
		return dashboardauth.User{}, errors.New("mysqlstore: nil database")
	}
	candidateUserID, err := identityUUID()
	if err != nil {
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: generate user id: %w", err)
	}
	candidateIdentityID, err := identityUUID()
	if err != nil {
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: generate identity id: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: begin identity upsert: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO users (id) VALUES (?)`, candidateUserID); err != nil {
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: create identity user: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_identities (id,user_id,provider,provider_subject,display_name) VALUES (?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE display_name = VALUES(display_name)`, candidateIdentityID, candidateUserID, dashboardauth.Provider, subject, nullableString(identity.DisplayName)); err != nil {
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: upsert account identity: %w", err)
	}

	var out dashboardauth.User
	var displayName sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT u.id, i.id, i.provider_subject, i.display_name FROM user_identities i JOIN users u ON u.id = i.user_id WHERE i.provider = ? AND i.provider_subject = ? AND i.status = 'active' AND u.status = 'active' FOR UPDATE`, dashboardauth.Provider, subject).Scan(&out.ID, &out.IdentityID, &out.Subject, &displayName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dashboardauth.User{}, dashboardauth.ErrDenied
		}
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: read account identity: %w", err)
	}
	out.DisplayName = displayName.String
	if out.ID != candidateUserID {
		if _, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, candidateUserID); err != nil {
			return dashboardauth.User{}, fmt.Errorf("mysqlstore: discard collision user: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return dashboardauth.User{}, fmt.Errorf("mysqlstore: commit identity upsert: %w", err)
	}
	return out, nil
}

func identityUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16]), nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableBytes(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return value
}

func (s *IdentityStore) CreateDashboardAccount(ctx context.Context, identity dashboardauth.Identity, hash []byte) (string, error) {
	uid, err := identityUUID()
	if err != nil {
		return "", err
	}
	iid, err := identityUUID()
	if err != nil {
		return "", err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin registration: %w", err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO users (id) VALUES (?)", uid); err != nil {
		return "", fmt.Errorf("create user: %w", err)
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO user_identities (id,user_id,provider,provider_subject,display_name) VALUES (?,?,?,?,?)", iid, uid, dashboardauth.Provider, identity.Subject, identity.DisplayName); err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return "", dashboardauth.ErrExists
		}
		return "", fmt.Errorf("create identity: %w", err)
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO dashboard_credentials (user_id,password_hash) VALUES (?,?)", uid, hash); err != nil {
		return "", fmt.Errorf("create credentials: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("commit registration: %w", err)
	}
	return uid, nil
}
func (s *IdentityStore) DashboardPassword(ctx context.Context, subject string) (string, []byte, error) {
	var uid string
	var hash []byte
	err := s.DB.QueryRowContext(ctx, "SELECT u.id,c.password_hash FROM user_identities i JOIN users u ON u.id=i.user_id JOIN dashboard_credentials c ON c.user_id=u.id WHERE i.provider=? AND i.provider_subject=? AND i.status='active' AND u.status='active'", dashboardauth.Provider, subject).Scan(&uid, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, dashboardauth.ErrDenied
	}
	if err != nil {
		return "", nil, fmt.Errorf("read dashboard credentials: %w", err)
	}
	return uid, hash, nil
}
