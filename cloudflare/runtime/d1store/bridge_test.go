package d1store

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"
)

func TestHasActiveDeviceBinding(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	must := func(q string, a ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, a...); err != nil {
			t.Fatal(err)
		}
	}
	must("INSERT INTO users(id) VALUES ('u'),('v')")
	must("INSERT INTO user_identities(id,user_id,provider,provider_subject) VALUES ('i','u','dashboard','alice'),('j','v','dashboard','bob')")
	must("INSERT INTO devices(id,user_id,name) VALUES ('d','u','PC')")
	digest := sha256.Sum256([]byte("credential"))
	must("INSERT INTO device_credentials(id,user_id,device_id,credential_digest) VALUES ('c','u','d',?)", digest[:])
	s := NewBridgeStore(db)
	s.now = func() time.Time { return now }
	check := func(user string, want bool) {
		t.Helper()
		got, err := s.HasActiveDeviceBinding(ctx, user, "d")
		if err != nil || got != want {
			t.Fatalf("HasActiveDeviceBinding(%q)=(%v,%v), want %v", user, got, err, want)
		}
	}
	check("u", true) // personal access needs no license
	check("v", false)
	must("UPDATE device_credentials SET expires_at=? WHERE id='c'", timestamp(now))
	check("u", false)
	must("UPDATE device_credentials SET expires_at=NULL WHERE id='c'")
	must("INSERT INTO licenses(id,user_id,status) VALUES ('l','u','active')")
	check("u", false)
	must("INSERT INTO license_device_bindings(id,user_id,license_id,device_id,slot_ordinal,status) VALUES ('b','u','l','d',1,'active')")
	check("u", true)
	must("UPDATE license_device_bindings SET revoked_at=? WHERE id='b'", timestamp(now))
	check("u", false)
	must("UPDATE license_device_bindings SET revoked_at=NULL WHERE id='b'")
	must("UPDATE device_credentials SET revoked_at=? WHERE id='c'", timestamp(now))
	check("u", false)
	// Ensure identity providers outside SQLStore's accepted set grant no access.
	must("UPDATE device_credentials SET revoked_at=NULL WHERE id='c'")
	must("UPDATE user_identities SET provider='other' WHERE id='i'")
	check("u", false)
}
