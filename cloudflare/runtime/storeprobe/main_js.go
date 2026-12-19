//go:build js && wasm

package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"robloxkit/cloudflare/runtime/d1store"
	"robloxkit/internal/dashboardauth"
	"robloxkit/internal/entitlement"
	"robloxkit/internal/session"
	"syscall/js"
	"time"
)

func probe() error {
	ctx := context.Background()
	db, e := sql.Open("d1", "")
	if e != nil {
		return e
	}
	defer db.Close()
	uid := fmt.Sprint(time.Now().UnixNano())
	identity := d1store.NewIdentityStore(db)
	user, e := identity.UpsertDashboardIdentity(ctx, dashboardIdentity(uid))
	if e != nil {
		return fmt.Errorf("identity: %w", e)
	}
	fp := sha256.Sum256([]byte(uid))
	cred := sha256.Sum256([]byte(uid + "credential"))
	ent := d1store.NewEntitlementStore(db, nil)
	in := entitlement.FirstDeviceBinding{UserID: user.ID, Provider: "dashboard", ProviderSubject: uid, DeviceID: uid, FingerprintHash: hex.EncodeToString(fp[:]), CredentialDigest: cred}
	now := time.Now().UTC()
	trial, _, e := ent.BindFirstDevice(ctx, now, in)
	if e != nil {
		return fmt.Errorf("bind: %w", e)
	}
	decision, e := ent.Authorize(ctx, now, entitlement.Subject{UserID: user.ID})
	if e != nil || !decision.TrialActive {
		return fmt.Errorf("authorize %+v: %v", decision, e)
	}
	in.CredentialDigest = sha256.Sum256([]byte(uid + "new"))
	again, _, e := ent.BindFirstDevice(ctx, now, in)
	if e != nil || again.ID != trial.ID {
		return fmt.Errorf("reclaim: %v", e)
	}
	ss := d1store.NewSessionStore(db)
	old := sha256.Sum256([]byte(uid + "old"))
	next := sha256.Sum256([]byte(uid + "next"))
	sess := session.Session{ID: uid, UserID: user.ID, CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	if e = ss.Insert(ctx, sess, old); e != nil {
		return fmt.Errorf("session insert: %w", e)
	}
	if _, e = ss.ValidateAndTouch(ctx, old, now); e != nil {
		return fmt.Errorf("session touch: %w", e)
	}
	sess.ID = uid + "2"
	if e = ss.Rotate(ctx, old, sess, next, now); e != nil {
		return fmt.Errorf("rotate: %w", e)
	}
	dashboard := d1store.NewDashboardStore(db, []byte("local-test-pepper"))
	if e = dashboard.RenameDevice(ctx, uid, user.ID, uid, "PC"); e != nil {
		return fmt.Errorf("rename: %w", e)
	}
	if e = dashboard.RevokeDevice(ctx, uid, now, user.ID, uid); e != nil {
		return fmt.Errorf("revoke: %w", e)
	}
	return nil
}
func main() {
	js.Global().Set("robloxkitStoreProbe", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		f := js.FuncOf(func(_ js.Value, args []js.Value) any {
			resolve := args[0]
			go func() {
				if e := probe(); e != nil {
					resolve.Invoke(e.Error())
					return
				}
				resolve.Invoke("store probe ok")
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(f)
		f.Release()
		return p
	}))
	select {}
}

func dashboardIdentity(s string) dashboardauth.Identity {
	return dashboardauth.Identity{Subject: s, DisplayName: s}
}
