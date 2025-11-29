-- TraceBuddy HTTP logs initial schema
CREATE TABLE IF NOT EXISTS public.http_logs (
  id           BIGSERIAL PRIMARY KEY,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  method       VARCHAR(16) NOT NULL,
  path         TEXT NOT NULL,
  status       INT,
  duration_ms  INT,
  remote_addr  TEXT,
  user_agent   TEXT,
  request_headers JSONB,
  request_body    TEXT,
  response_headers JSONB,
  response_body    TEXT
);

CREATE INDEX IF NOT EXISTS idx_http_logs_created_at ON public.http_logs (created_at);
CREATE INDEX IF NOT EXISTS idx_http_logs_path ON public.http_logs (path);
