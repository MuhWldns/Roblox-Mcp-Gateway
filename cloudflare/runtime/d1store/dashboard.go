package d1store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"robloxkit/internal/dashboard"
	"time"
)

type DashboardStore struct {
	DB     *sql.DB
	Pepper []byte
}

func NewDashboardStore(db *sql.DB, pepper []byte) *DashboardStore {
	return &DashboardStore{DB: db, Pepper: pepper}
}
func (s *DashboardStore) check(ctx context.Context) error {
	if ctx == nil || s == nil || s.DB == nil {
		return errors.New("invalid dashboard store")
	}
	return nil
}

func (s *DashboardStore) AdminUsers(ctx context.Context, after string, limit int) ([]dashboard.UserRow, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id, COALESCE(i.display_name, ''), COALESCE(i.provider_subject, '') FROM users u LEFT JOIN user_identities i ON i.id = (SELECT MIN(ui.id) FROM user_identities ui WHERE ui.user_id = u.id AND ui.provider IN ('dashboard','roblox') AND ui.status = 'active') WHERE u.id > ? ORDER BY u.id LIMIT ?`, after, limit)
	if err != nil {
		return nil, fmt.Errorf("d1store: list admin users: %w", err)
	}
	defer rows.Close()
	out := make([]dashboard.UserRow, 0)
	for rows.Next() {
		var user dashboard.UserRow
		if err := rows.Scan(&user.ID, &user.DisplayName, &user.Subject); err != nil {
			return nil, err
		}
		out = append(out, user)
	}
	return out, rows.Err()
}

func (s *DashboardStore) Devices(ctx context.Context, userID string) ([]dashboard.DeviceRow, error) {
	if err := s.check(ctx); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("d1store: empty user id")
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, name, hostname, platform, bridge_version, status,
		        last_heartbeat_at, official_mcp_state, reconnect_count, last_error,
		        created_at, updated_at
		 FROM devices WHERE user_id = ? ORDER BY created_at, id`,
		userID)
	if err != nil {
		return nil, fmt.Errorf("d1store: list devices: %w", err)
	}
	defer rows.Close()
	devices := []dashboard.DeviceRow{}
	for rows.Next() {
		var row dashboard.DeviceRow
		if err := rows.Scan(
			&row.ID, &row.Name, &row.Hostname, &row.Platform, &row.BridgeVersion,
			&row.Status, &row.LastHeartbeat, &row.MCPState, &row.ReconnectCount,
			&row.LastError, &row.CreatedAt, &row.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("d1store: scan device: %w", err)
		}
		devices = append(devices, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("d1store: iterate devices: %w", err)
	}
	return devices, nil
}

// Studios lists the user's Studio sessions, newest first, bounded to keep
// responses small.
func (s *DashboardStore) Studios(ctx context.Context, userID string) ([]dashboard.StudioRow, error) {
	if err := s.check(ctx); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("d1store: empty user id")
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, device_id, studio_id, status, started_at, ended_at FROM studio_sessions WHERE user_id = ? ORDER BY started_at DESC, id LIMIT 200`,
		userID)
	if err != nil {
		return nil, fmt.Errorf("d1store: list studios: %w", err)
	}
	defer rows.Close()
	studios := []dashboard.StudioRow{}
	for rows.Next() {
		var row dashboard.StudioRow
		var ended sql.NullTime
		if err := rows.Scan(&row.ID, &row.DeviceID, &row.StudioID, &row.Status, &row.StartedAt, &ended); err != nil {
			return nil, fmt.Errorf("d1store: scan studio: %w", err)
		}
		if ended.Valid {
			endedAt := ended.Time.UTC()
			row.EndedAt = &endedAt
		}
		studios = append(studios, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("d1store: iterate studios: %w", err)
	}
	return studios, nil
}

// Connectors lists the user's connector grants with their client metadata.
func (s *DashboardStore) Connectors(ctx context.Context, userID string) ([]dashboard.ConnectorRow, error) {
	if err := s.check(ctx); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("d1store: empty user id")
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT g.id, c.client_id, c.client_name, g.device_id, g.studio_session_id, g.scopes, g.resource, g.created_at, g.revoked_at
		 FROM oauth_grants g
		 JOIN oauth_clients c ON c.id = g.client_id
		 WHERE g.user_id = ?
		 ORDER BY g.created_at DESC, g.id LIMIT 200`,
		userID)
	if err != nil {
		return nil, fmt.Errorf("d1store: list connectors: %w", err)
	}
	defer rows.Close()
	connectors := []dashboard.ConnectorRow{}
	for rows.Next() {
		var (
			row     dashboard.ConnectorRow
			device  sql.NullString
			studio  sql.NullString
			scopes  []byte
			revoked sql.NullTime
		)
		if err := rows.Scan(&row.ID, &row.ClientID, &row.ClientName, &device, &studio, &scopes, &row.Resource, &row.CreatedAt, &revoked); err != nil {
			return nil, fmt.Errorf("d1store: scan connector: %w", err)
		}
		row.DeviceID = device.String
		row.StudioSessionID = studio.String
		if err := json.Unmarshal(scopes, &row.Scopes); err != nil {
			return nil, fmt.Errorf("d1store: decode connector scopes: %w", err)
		}
		if revoked.Valid {
			revokedAt := revoked.Time.UTC()
			row.RevokedAt = &revokedAt
		}
		connectors = append(connectors, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("d1store: iterate connectors: %w", err)
	}
	return connectors, nil
}

// License returns the user's newest active license together with owner
// identity, trial, subscription, transfer, recovery, and usage totals.
func (s *DashboardStore) License(ctx context.Context, userID string) (*dashboard.LicenseRow, error) {
	if err := s.check(ctx); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("d1store: empty user id")
	}
	var row dashboard.LicenseRow
	err := s.DB.QueryRowContext(ctx,
		`SELECT l.status, l.device_slots,
		        ui.provider_subject AS roblox_username,
		        l.id AS license_id,
		        sub.id AS subscription_id, sub.status AS subscription_state
		 FROM licenses l
		 LEFT JOIN user_identities ui ON ui.user_id = l.user_id AND ui.provider IN ('dashboard','roblox') AND ui.status = 'active'
		 LEFT JOIN subscriptions sub ON sub.id = l.subscription_id AND sub.user_id = l.user_id
		 WHERE l.user_id = ? AND l.status = 'active'
		 ORDER BY l.created_at DESC LIMIT 1`,
		userID).Scan(&row.Status, &row.DeviceSlots, &row.RobloxUsername,
		&row.LicenseID, &row.SubscriptionID, &row.SubscriptionState)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("d1store: read license: %w", err)
	}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM license_device_bindings WHERE user_id = ? AND license_id = ? AND status = 'active' AND revoked_at IS NULL`,
		userID, row.LicenseID).Scan(&row.ActiveBindings); err != nil {
		return nil, fmt.Errorf("d1store: count active bindings: %w", err)
	}

	// Trial window.
	_ = s.DB.QueryRowContext(ctx,
		`SELECT started_at, ends_at FROM trial_entitlements WHERE user_id = ? ORDER BY ends_at DESC LIMIT 1`,
		userID).Scan(&row.TrialStartedAt, &row.TrialEndsAt)
	if row.TrialEndsAt != nil {
		active := time.Now().Before(*row.TrialEndsAt)
		row.TrialActive = &active
	}

	// Pending transfer requests.
	_ = s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM license_transfer_requests WHERE user_id = ? AND status = 'pending'`,
		userID).Scan(&row.PendingTransfers)

	// Open recovery cases.
	_ = s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM account_recovery_cases WHERE user_id = ? AND status = 'open'`,
		userID).Scan(&row.OpenRecoveryCases)

	// Usage totals.
	_ = s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM usage_records WHERE user_id = ? AND occurred_at >= ?`,
		userID, time.Now().AddDate(0, 0, -30)).Scan(&row.UsageLast30Days)
	_ = s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM usage_records WHERE user_id = ? AND occurred_at >= ?`,
		userID, time.Now().AddDate(0, 0, -7)).Scan(&row.UsageLast7Days)

	return &row, nil
}

// StudioSessionsActive counts the user's Studio sessions that are live
// right now.
func (s *DashboardStore) StudioSessionsActive(ctx context.Context, userID string) (int, error) {
	if err := s.check(ctx); err != nil {
		return 0, err
	}
	if userID == "" {
		return 0, errors.New("d1store: empty user id")
	}
	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM studio_sessions WHERE user_id = ? AND status = 'active' AND ended_at IS NULL`,
		userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("d1store: count active studios: %w", err)
	}
	return count, nil
}
