PRAGMA user_version = 1;

CREATE TABLE IF NOT EXISTS pages (
  url           TEXT PRIMARY KEY,
  fetched_at    INTEGER NOT NULL,
  status        INTEGER,
  content_type  TEXT,
  html          BLOB,
  markdown      TEXT,
  meta_json     TEXT,
  hash          TEXT
);
CREATE INDEX IF NOT EXISTS idx_pages_fetched ON pages(fetched_at);
