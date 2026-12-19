package d1store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"io"
	"modernc.org/sqlite"
	"os"
	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/audit"
	"robloxkit/internal/entitlement"
	"robloxkit/internal/session"
	"strings"
	"testing"
	"time"
)

// SQLite test adapter mirrors the D1 driver's UTC timestamp conversion.
type testDriver struct{ base sqlite.Driver }

func (d *testDriver) Open(name string) (driver.Conn, error) {
	c, e := d.base.Open(name)
	return &testConn{c}, e
}

type testConn struct{ driver.Conn }

func (c *testConn) ExecContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Result, error) {
	for i := range a {
		if v, ok := a[i].Value.(time.Time); ok {
			a[i].Value = timestamp(v)
		}
	}
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, q, a)
}
func (c *testConn) QueryContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	for i := range a {
		if v, ok := a[i].Value.(time.Time); ok {
			a[i].Value = timestamp(v)
		}
	}
	r, e := c.Conn.(driver.QueryerContext).QueryContext(ctx, q, a)
	if e != nil {
		return nil, e
	}
	return &testRows{r}, nil
}

type testRows struct{ driver.Rows }

func (r *testRows) Next(v []driver.Value) error {
	err := r.Rows.Next(v)
	if err != nil && err != io.EOF {
		return err
	}
	if err != nil {
		return err
	}
	for i, x := range v {
		if s, ok := x.(string); ok && len(s) >= 20 && s[10] == 'T' && strings.HasSuffix(s, "Z") {
			if t, e := time.Parse(time.RFC3339Nano, s); e == nil {
				v[i] = t
			}
		}
	}
	return nil
}
func init() { sql.Register("d1-sqlite-test", &testDriver{}) }
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, e := sql.Open("d1-sqlite-test", "file:"+t.TempDir()+"/test.db?_pragma=foreign_keys(1)")
	if e != nil {
		t.Fatal(e)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	schema, e := os.ReadFile("../../d1/0001_initial.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(schema)); e != nil {
		t.Fatal(e)
	}
	original := runBatch
	runBatch = func(ctx context.Context, statements []d1driver.Statement) ([]d1driver.Result, error) {
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			return nil, e
		}
		defer tx.Rollback()
		out := make([]d1driver.Result, len(statements))
		for i, s := range statements {
			r, e := tx.ExecContext(ctx, s.SQL, asAny(s.Args)...)
			if e != nil {
				return nil, e
			}
			out[i].Changes, _ = r.RowsAffected()
		}
		return out, tx.Commit()
	}
	t.Cleanup(func() { runBatch = original })
	return db
}
func TestEnrollmentAndSessionParity(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	must := func(q string, a ...any) {
		t.Helper()
		if _, e := db.ExecContext(ctx, q, a...); e != nil {
			t.Fatal(e)
		}
	}
	must("INSERT INTO users(id) VALUES ('u'),('v')")
	must("INSERT INTO user_identities(id,user_id,provider,provider_subject) VALUES ('i','u','dashboard','alice'),('j','v','dashboard','bob')")
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	fp := sha256.Sum256([]byte("fingerprint"))
	cred := sha256.Sum256([]byte("credential"))
	in := entitlement.FirstDeviceBinding{UserID: "u", Provider: "dashboard", ProviderSubject: "alice", DeviceID: "d", FingerprintHash: hex.EncodeToString(fp[:]), CredentialDigest: cred}
	s := NewEntitlementStore(db, nil)
	_, _, e := s.BindFirstDevice(ctx, now, in)
	if e != nil {
		t.Fatal(e)
	}
	decision, e := s.Authorize(ctx, now, entitlement.Subject{UserID: "u"})
	if e != nil || !decision.Active || decision.TrialActive {
		t.Fatalf("decision %+v %v", decision, e)
	}
	if _, e = db.ExecContext(ctx, `INSERT INTO trial_entitlements(id,user_id,started_at,ends_at) VALUES ('old','u',?,?)`, timestamp(now.Add(-time.Hour)), timestamp(now.Add(-time.Minute))); e != nil {
		t.Fatal(e)
	}
	decision, e = s.Authorize(ctx, now, entitlement.Subject{UserID: "u"})
	if e != nil || !decision.Active {
		t.Fatalf("expired historical trial gated access: %+v %v", decision, e)
	}
	in.UserID = "v"
	in.ProviderSubject = "bob"
	in.DeviceID = "other"
	if _, _, e = s.BindFirstDevice(ctx, now, in); !errors.Is(e, entitlement.ErrDeviceAlreadyUsed) {
		t.Fatalf("fingerprint collision: %v", e)
	}
	in.UserID = "u"
	in.ProviderSubject = "alice"
	in.DeviceID = "d"
	in.CredentialDigest = sha256.Sum256([]byte("new"))
	again, _, e := s.BindFirstDevice(ctx, now.Add(time.Hour), in)
	if e != nil || again.ID != "" {
		t.Fatalf("repeat binding created an entitlement: %+v %v", again, e)
	}
	var historicalID string
	if e = db.QueryRowContext(ctx, `SELECT id FROM trial_entitlements WHERE user_id='u'`).Scan(&historicalID); e != nil || historicalID != "old" {
		t.Fatalf("repeat binding changed historical trial row: id=%q err=%v", historicalID, e)
	}
	decision, e = s.Authorize(ctx, now.AddDate(20, 0, 0), entitlement.Subject{UserID: "u"})
	if e != nil || !decision.Active || decision.TrialActive {
		t.Fatalf("personal access years later: %+v %v", decision, e)
	}
	ss := NewSessionStore(db)
	old := sha256.Sum256([]byte("old"))
	next := sha256.Sum256([]byte("next"))
	v := session.Session{ID: "s", UserID: "u", CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	if e = ss.Insert(ctx, v, old); e != nil {
		t.Fatal(e)
	}
	if _, e = ss.ValidateAndTouch(ctx, old, now); e != nil {
		t.Fatal(e)
	}
	v.ID = "s2"
	if e = ss.Rotate(ctx, old, v, next, now); e != nil {
		t.Fatal(e)
	}
	if e = ss.Rotate(ctx, old, v, next, now); !errors.Is(e, session.ErrRevoked) {
		t.Fatalf("double rotate: %v", e)
	}
	if _, e = ss.ValidateAndTouch(ctx, old, now); !errors.Is(e, session.ErrRevoked) {
		t.Fatalf("revoked: %v", e)
	}
	if e = s.RevokeDevice(ctx, "d", now); e != nil {
		t.Fatal(e)
	}
	var n int
	if e = db.QueryRow("SELECT COUNT(*) FROM audit_logs").Scan(&n); e != nil || n != 3 {
		t.Fatalf("audit %d %v", n, e)
	}
	if e = NewAuditStore(db).Append(ctx, audit.Event{Action: "test", CorrelationID: "test"}); e != nil {
		t.Fatal(e)
	}
}
