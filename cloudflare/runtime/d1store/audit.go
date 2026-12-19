package d1store

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"robloxkit/cloudflare/runtime/d1driver"
	"robloxkit/internal/audit"
	"time"
)

func values(v ...driver.Value) []driver.Value { return v }
func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type AuditStore struct{ DB *sql.DB }

func NewAuditStore(db *sql.DB) *AuditStore { return &AuditStore{db} }
func auditStatement(e audit.Event, guard string) (d1driver.Statement, error) {
	e = audit.Redact(e)
	id, err := uuid()
	if err != nil {
		return d1driver.Statement{}, err
	}
	when := e.CreatedAt
	if when.IsZero() {
		when = time.Now().UTC()
	}
	var stmt d1driver.Statement
	if e.Actor.Kind == audit.ActorAdmin {
		before, err := json.Marshal(e.Before)
		if err != nil {
			return stmt, err
		}
		after, err := json.Marshal(e.After)
		if err != nil {
			return stmt, err
		}
		stmt = d1driver.Statement{SQL: `INSERT INTO admin_actions(id,actor_user_id,action,correlation_id,reason,target_type,target_id,before_state,after_state,created_at) SELECT ?, (SELECT id FROM users WHERE id=?),?,?,?,?,?,?,?,?`, Args: values(id, e.Actor.UserID, e.Action, e.CorrelationID, nullString(e.Reason), nullString(e.TargetType), nullString(e.TargetID), string(before), string(after), timestamp(when))}
	} else {
		var metadata any
		if len(e.Before) > 0 || len(e.After) > 0 {
			b, err := json.Marshal(struct {
				Before map[string]string `json:"before"`
				After  map[string]string `json:"after"`
			}{e.Before, e.After})
			if err != nil {
				return stmt, err
			}
			metadata = string(b)
		}
		stmt = d1driver.Statement{SQL: `INSERT INTO audit_logs(id,user_id,actor_user_id,action,correlation_id,reason,target_type,target_id,metadata,created_at) SELECT ?, (SELECT id FROM users WHERE id=?), (SELECT id FROM users WHERE id=?),?,?,?,?,?,?,?`, Args: values(id, e.UserID, e.Actor.UserID, e.Action, e.CorrelationID, nullString(e.Reason), nullString(e.TargetType), nullString(e.TargetID), metadata, timestamp(when))}
	}
	if guard != "" {
		stmt.SQL += ` WHERE EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)`
		stmt.Args = append(stmt.Args, guard)
	}
	return stmt, nil
}
func (s *AuditStore) Append(ctx context.Context, e audit.Event) error {
	stmt, err := auditStatement(e, "")
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, stmt.SQL, asAny(stmt.Args)...)
	return err
}

type UsageStore struct{ DB *sql.DB }

func NewUsageStore(db *sql.DB) *UsageStore { return &UsageStore{db} }
func (s *UsageStore) Increment(ctx context.Context, id string, u audit.Usage) error {
	if id == "" || u.UserID == "" || u.Operation == "" || u.Outcome == "" || u.Units < 0 {
		return errors.New("invalid usage")
	}
	var meta any
	if len(u.Metadata) > 0 {
		m := map[string]string{}
		for k, v := range u.Metadata {
			m[audit.RedactString(k, 128)] = audit.RedactString(v, 512)
		}
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		meta = string(b)
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO usage_records(id,user_id,device_id,studio_session_id,operation,outcome,units,request_id,metadata) VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, usageRecordID(id), u.UserID, nullString(u.DeviceID), nullString(u.StudioSessionID), u.Operation, u.Outcome, u.Units, id, meta)
	return err
}

var usageRecordNamespace = [16]byte{
	0x72, 0x6f, 0x62, 0x6c, 0x6f, 0x78, 0x6b, 0x69,
	0x74, 0x2d, 0x75, 0x73, 0x61, 0x67, 0x65, 0x31,
}

// usageRecordID derives the deterministic record id for one gateway
// request id (UUIDv5 layout, SHA-1 based).
func usageRecordID(gatewayRequestID string) string {
	sum := sha1.New()
	sum.Write(usageRecordNamespace[:])
	sum.Write([]byte(gatewayRequestID))
	var digest [20]byte
	copy(digest[:], sum.Sum(nil))
	digest[6] = (digest[6] & 0x0f) | 0x50
	digest[8] = (digest[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		digest[0:4], digest[4:6], digest[6:8], digest[8:10], digest[10:16])
}

func asAny(v []driver.Value) []any {
	out := make([]any, len(v))
	for i, x := range v {
		out[i] = x
	}
	return out
}

// AppendInTx is unavailable on D1, which disallows interactive transactions.
// D1 callers must include audit statements in their atomic batch.
func (s *AuditStore) AppendInTx(ctx context.Context, tx *sql.Tx, event audit.Event) error {
	return errors.New("d1store: interactive audit transactions are unsupported")
}
