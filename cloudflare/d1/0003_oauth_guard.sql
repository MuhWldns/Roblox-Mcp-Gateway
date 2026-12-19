-- A failed CHECK aborts the entire D1 batch. Successful guards insert no rows.
CREATE TABLE oauth_write_assertions (
  ok INTEGER NOT NULL CHECK (ok = 1)
);
