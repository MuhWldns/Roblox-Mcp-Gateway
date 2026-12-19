import sqlite3
import unittest
from pathlib import Path

SCHEMA = Path(__file__).with_name("0001_initial.sql")

class SchemaTest(unittest.TestCase):
    def setUp(self):
        self.db = sqlite3.connect(":memory:")
        self.db.execute("PRAGMA foreign_keys=ON")
        self.db.executescript(SCHEMA.read_text(encoding="utf-8-sig"))
        self.db.execute("INSERT INTO users(id) VALUES ('a'),('b')")
        self.db.execute("INSERT INTO devices(id,user_id,name) VALUES ('d','a','PC')")

    def tearDown(self):
        self.db.close()

    def test_fingerprint_unique_and_length(self):
        self.db.execute("UPDATE devices SET fingerprint_hash=? WHERE id='d'", (bytes(32),))
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("INSERT INTO devices(id,user_id,name,fingerprint_hash) VALUES ('d2','b','PC',?)", (bytes(32),))
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("UPDATE devices SET fingerprint_hash=? WHERE id='d'", (b"short",))

    def test_cross_account_foreign_key(self):
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("INSERT INTO device_credentials(id,user_id,device_id,credential_digest) VALUES ('c','b','d',?)", (bytes(32),))

    def test_trial_append_only(self):
        self.db.execute("INSERT INTO trial_entitlements(id,user_id,started_at,ends_at) VALUES ('t','a','2026','2027')")
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("DELETE FROM trial_entitlements WHERE id='t'")
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("UPDATE trial_entitlements SET ends_at='2025' WHERE id='t'")
        self.db.execute("UPDATE trial_entitlements SET ends_at='2028' WHERE id='t'")
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("UPDATE trial_entitlements SET user_id='b',ends_at='2029' WHERE id='t'")

    def test_audit_append_only(self):
        self.db.execute("INSERT INTO audit_logs(id,action,correlation_id) VALUES ('x','test','r')")
        for sql in ("UPDATE audit_logs SET action='changed' WHERE id='x'", "DELETE FROM audit_logs WHERE id='x'"):
            with self.assertRaises(sqlite3.IntegrityError):
                self.db.execute(sql)

    def test_session_rotation_guard(self):
        self.db.execute("INSERT INTO web_sessions(id,user_id,token_digest,expires_at) VALUES ('s','a',?,'2030')", (bytes(32),))
        def rotate(next_id):
            with self.db:
                n=self.db.execute("INSERT INTO d1_operation_guards(id) SELECT ? FROM web_sessions WHERE token_digest=? AND revoked_at IS NULL AND expires_at>?", (next_id,bytes(32),"2027")).rowcount
                self.db.execute("UPDATE web_sessions SET revoked_at='2027' WHERE token_digest=? AND EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)",(bytes(32),next_id))
                self.db.execute("INSERT INTO web_sessions(id,user_id,token_digest,expires_at) SELECT ?,'a',?,'2030' WHERE EXISTS(SELECT 1 FROM d1_operation_guards WHERE id=?)",(next_id,next_id.encode().ljust(32,b'!'),next_id))
                self.db.execute("DELETE FROM d1_operation_guards WHERE id=?",(next_id,))
                return n
        self.db.commit()
        self.assertEqual(rotate("next"),1)
        self.assertEqual(rotate("other"),0)
        self.assertEqual(self.db.execute("SELECT COUNT(*) FROM web_sessions").fetchone()[0],2)

if __name__ == "__main__":
    unittest.main()
