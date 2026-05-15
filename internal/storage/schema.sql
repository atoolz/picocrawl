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

CREATE TABLE IF NOT EXISTS runs (
  id            TEXT PRIMARY KEY,
  started_at    INTEGER NOT NULL,
  finished_at   INTEGER,
  config_json   TEXT,
  status        TEXT,
  total_urls    INTEGER DEFAULT 0,
  done_urls     INTEGER DEFAULT 0,
  failed_urls   INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS run_urls (
  run_id        TEXT NOT NULL,
  url           TEXT NOT NULL,
  status        TEXT NOT NULL,
  depth         INTEGER DEFAULT 0,
  error         TEXT,
  PRIMARY KEY (run_id, url)
);
CREATE INDEX IF NOT EXISTS idx_run_urls_status ON run_urls(run_id, status);

CREATE TABLE IF NOT EXISTS extractions (
  url           TEXT NOT NULL,
  schema_name   TEXT NOT NULL,
  llm_name      TEXT,
  result_json   TEXT,
  created_at    INTEGER,
  PRIMARY KEY (url, schema_name)
);
