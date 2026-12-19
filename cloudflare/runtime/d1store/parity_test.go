package d1store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"robloxkit/internal/entitlement"
	"sync"
	"testing"
	"time"
)

func TestConcurrentFingerprintClaim(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	if _, e := db.Exec("INSERT INTO users(id) VALUES ('u'),('v'); INSERT INTO user_identities(id,user_id,provider,provider_subject) VALUES ('i','u','dashboard','alice'),('j','v','dashboard','bob')"); e != nil {
		t.Fatal(e)
	}
	fp := sha256.Sum256([]byte("same-machine"))
	s := NewEntitlementStore(db, nil)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, v := range []struct{ user, subject, device string }{{"u", "alice", "d1"}, {"v", "bob", "d2"}} {
		wg.Add(1)
		go func(v struct{ user, subject, device string }) {
			defer wg.Done()
			_, _, e := s.BindFirstDevice(ctx, time.Now().UTC(), entitlement.FirstDeviceBinding{UserID: v.user, Provider: "dashboard", ProviderSubject: v.subject, DeviceID: v.device, FingerprintHash: hex.EncodeToString(fp[:]), CredentialDigest: sha256.Sum256([]byte(v.device))})
			results <- e
		}(v)
	}
	wg.Wait()
	close(results)
	wins, losses := 0, 0
	for e := range results {
		if e == nil {
			wins++
		} else if errors.Is(e, entitlement.ErrDeviceAlreadyUsed) {
			losses++
		} else {
			t.Fatal(e)
		}
	}
	if wins != 1 || losses != 1 {
		t.Fatalf("wins %d losses %d", wins, losses)
	}
	for _, table := range []string{"trial_entitlements", "trial_entitlement_identities", "devices", "device_credentials", "audit_logs"} {
		var n int
		want := 1
		if table == "trial_entitlements" || table == "trial_entitlement_identities" {
			want = 0
		}
		if e := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); e != nil || n != want {
			t.Fatalf("%s: %d want %d (%v)", table, n, want, e)
		}
	}
}
func TestDashboardAndSlots(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if _, e := db.Exec("INSERT INTO users(id) VALUES ('u'),('v'); INSERT INTO devices(id,user_id,name) VALUES ('d','u','PC'),('other','v','PC'),('extra','u','extra')"); e != nil {
		t.Fatal(e)
	}
	d := NewDashboardStore(db, []byte("sufficient-test-pepper"))
	if e := d.RenameDevice(ctx, "c", "v", "d", "changed"); e == nil {
		t.Fatal("cross-account rename accepted")
	}
	if e := d.RenameDevice(ctx, "c", "u", "d", "changed"); e != nil {
		t.Fatal(e)
	}
	if e := d.RevokeDevice(ctx, "c", now, "u", "d"); e != nil {
		t.Fatal(e)
	}
	if e := d.RestoreDevice(ctx, "c", now, "u", "d"); e != nil {
		t.Fatal(e)
	}
	if _, e := d.RotateDeviceCredential(ctx, "c", "u", "d"); e != nil {
		t.Fatal(e)
	}
	s := NewEntitlementStore(db, nil)
	l, e := s.CreateLicense(ctx, "u", "", 1)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.BindDeviceSlot(ctx, l.ID, "other"); e == nil {
		t.Fatal("cross-account slot accepted")
	}
	if _, e = s.BindDeviceSlot(ctx, l.ID, "d"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.BindDeviceSlot(ctx, l.ID, "extra"); !errors.Is(e, entitlement.ErrNoSlot) {
		t.Fatalf("slot limit %v", e)
	}
	if e = s.RevokeDevice(ctx, "d", now); e != nil {
		t.Fatal(e)
	}
	if _, e = s.BindDeviceSlot(ctx, l.ID, "extra"); !errors.Is(e, entitlement.ErrNoSlot) {
		t.Fatalf("revoked slot freed: %v", e)
	}
	decision, e := s.Authorize(ctx, now, entitlement.Subject{UserID: "u"})
	if e != nil || !decision.LicenseActive {
		t.Fatalf("license decision %+v %v", decision, e)
	}
}
