package mysqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"robloxkit/internal/dashboardauth"
)

func TestIdentityStoreKeysOnlyBySubjectAndUpdatesMutableDisplayName(t *testing.T) {
	db := identityTestDatabase(t)
	store := NewIdentityStore(db)

	first, err := store.UpsertDashboardIdentity(t.Context(), dashboardauth.Identity{Subject: "1516563360", DisplayName: "Builder Man"})
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if first.DisplayName != "Builder Man" {
		t.Fatalf("insert did not preserve display name: %#v", first)
	}
	changed, err := store.UpsertDashboardIdentity(t.Context(), dashboardauth.Identity{Subject: "1516563360", DisplayName: "Builder Renamed"})
	if err != nil {
		t.Fatalf("metadata upsert: %v", err)
	}
	if changed.ID != first.ID || changed.IdentityID != first.IdentityID {
		t.Fatalf("metadata update remapped account: first=%#v changed=%#v", first, changed)
	}
	if changed.DisplayName != "Builder Renamed" || changed.Subject != "1516563360" {
		t.Fatalf("updated user = %#v", changed)
	}

	other, err := store.UpsertDashboardIdentity(t.Context(), dashboardauth.Identity{Subject: "999", DisplayName: "Builder Renamed"})
	if err != nil {
		t.Fatalf("same metadata with another subject: %v", err)
	}
	if other.ID == first.ID || other.IdentityID == first.IdentityID {
		t.Fatalf("mutable metadata merged distinct subjects: first=%#v other=%#v", first, other)
	}

	var users, identities int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM user_identities").Scan(&identities); err != nil {
		t.Fatalf("count identities: %v", err)
	}
	if users != 2 || identities != 2 {
		t.Fatalf("rows users=%d identities=%d, want 2/2", users, identities)
	}
}

func TestIdentityStorePreservesCaseAndAccentDistinctSubjects(t *testing.T) {
	db := identityTestDatabase(t)
	store := NewIdentityStore(db)

	inputs := []string{"subject", "SUBJECT", "cafe", "café"}
	users := make(map[string]struct{}, len(inputs))
	identities := make(map[string]struct{}, len(inputs))
	for _, subject := range inputs {
		user, err := store.UpsertDashboardIdentity(t.Context(), dashboardauth.Identity{Subject: subject, DisplayName: subject})
		if err != nil {
			t.Fatalf("upsert subject %q: %v", subject, err)
		}
		users[user.ID] = struct{}{}
		identities[user.IdentityID] = struct{}{}
	}
	if len(users) != len(inputs) || len(identities) != len(inputs) {
		t.Fatalf("exact subjects collapsed: users=%d identities=%d, want %d each", len(users), len(identities), len(inputs))
	}
}

func TestIdentityStoreConcurrentCollisionReturnsOneStableUser(t *testing.T) {
	db := identityTestDatabase(t)
	store := NewIdentityStore(db)
	const workers = 12
	start := make(chan struct{})
	results := make(chan dashboardauth.User, workers)
	errors := make(chan error, workers)
	var ready sync.WaitGroup
	ready.Add(workers)
	for i := range workers {
		go func() {
			ready.Done()
			<-start
			user, err := store.UpsertDashboardIdentity(context.Background(), dashboardauth.Identity{
				Subject: "1516563360", DisplayName: fmt.Sprintf("Builder %d", i),
			})
			results <- user
			errors <- err
		}()
	}
	ready.Wait()
	close(start)

	var want dashboardauth.User
	for range workers {
		user := <-results
		if err := <-errors; err != nil {
			t.Fatalf("concurrent upsert: %v", err)
		}
		if want.ID == "" {
			want = user
		}
		if user.ID != want.ID || user.IdentityID != want.IdentityID {
			t.Fatalf("collision returned multiple mappings: want=%#v got=%#v", want, user)
		}
	}
	var users, identities int
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if err := db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM user_identities").Scan(&identities); err != nil {
		t.Fatalf("count identities: %v", err)
	}
	if users != 1 || identities != 1 {
		t.Fatalf("collision left duplicate rows users=%d identities=%d", users, identities)
	}
}

func TestIdentityStoreRejectsMissingSubject(t *testing.T) {
	store := NewIdentityStore(nil)
	if _, err := store.UpsertDashboardIdentity(t.Context(), dashboardauth.Identity{}); err == nil {
		t.Fatal("missing subject was accepted")
	}
}

func identityTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	rawDSN := os.Getenv("MYSQL_TEST_DSN")
	if rawDSN == "" {
		t.Skip("MYSQL_TEST_DSN is not configured")
	}
	base, err := mysql.ParseDSN(rawDSN)
	if err != nil {
		t.Fatalf("parse MYSQL_TEST_DSN: %v", err)
	}
	adminConfig := *base
	adminConfig.DBName = ""
	admin, err := sql.Open("mysql", adminConfig.FormatDSN())
	if err != nil {
		t.Fatalf("open admin database: %v", err)
	}
	t.Cleanup(func() {
		if err := admin.Close(); err != nil {
			t.Errorf("close admin database: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	if err := admin.PingContext(ctx); err != nil {
		t.Fatalf("ping MYSQL_TEST_DSN: %v", err)
	}
	dbName := fmt.Sprintf("robloxkit_identity_test_%d", time.Now().UnixNano())
	if !isSafeIdentifier(dbName) {
		t.Fatal("generated unsafe temporary database name")
	}
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE `"+dbName+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"); err != nil {
		t.Fatalf("create temporary database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.ExecContext(context.Background(), "DROP DATABASE IF EXISTS `"+dbName+"`"); err != nil {
			t.Errorf("drop temporary database: %v", err)
		}
	})
	target := *base
	target.DBName = dbName
	target.ParseTime = true
	target.Loc = time.UTC
	db, err := sql.Open("mysql", target.FormatDSN())
	if err != nil {
		t.Fatalf("open temporary database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close temporary database: %v", err)
		}
	})
	if _, err := Migrate(ctx, db, "up"); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	return db
}

func TestDashboardRegistrationIsolation(t *testing.T) {
	db := identityTestDatabase(t)
	store := NewIdentityStore(db)
	pepper := []byte("isolated-test-pepper")
	auth, err := dashboardauth.New(pepper, store)
	if err != nil {
		t.Fatal(err)
	}
	subject := dashboardauth.Subject("person@example.test", pepper)
	legacy, err := identityUUID()
	if err != nil {
		t.Fatal(err)
	}
	iid, err := identityUUID()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(t.Context(), "INSERT INTO users(id) VALUES (?)", legacy); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(t.Context(), "INSERT INTO user_identities(id,user_id,provider,provider_subject) VALUES (?,?,'roblox',?)", iid, legacy, subject); err != nil {
		t.Fatal(err)
	}
	const workers = 2
	type result struct {
		id  string
		err error
	}
	results := make(chan result, workers)
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		go func(email string) {
			<-start
			id, e := auth.Register(context.Background(), email, "long test password")
			results <- result{id, e}
		}([]string{" Person@example.test ", "PERSON@example.test"}[i])
	}
	close(start)
	var uid string
	duplicates := 0
	for i := 0; i < workers; i++ {
		r := <-results
		if errors.Is(r.err, dashboardauth.ErrExists) {
			duplicates++
			continue
		}
		if r.err != nil {
			t.Fatal(r.err)
		}
		uid = r.id
	}
	if uid == "" || uid == legacy || duplicates != 1 {
		t.Fatalf("unexpected uid=%s legacy=%s duplicates=%d", uid, legacy, duplicates)
	}
	got, err := auth.Authenticate(t.Context(), "person@example.test", "long test password")
	if err != nil || got != uid {
		t.Fatalf("login %s: %v", got, err)
	}
	if _, err = auth.Authenticate(t.Context(), "person@example.test", "incorrect"); !errors.Is(err, dashboardauth.ErrDenied) {
		t.Fatalf("wrong password: %v", err)
	}
	var count int
	if err = db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM users").Scan(&count); err != nil || count != 2 {
		t.Fatalf("user count %d: %v", count, err)
	}
}
