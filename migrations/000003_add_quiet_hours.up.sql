CREATE TABLE quiet_hours (
  id         TEXT NOT NULL DEFAULT gen_random_uuid()::text PRIMARY KEY,
  user_id    TEXT NOT NULL UNIQUE,
  start_time TEXT NOT NULL,
  end_time   TEXT NOT NULL,
  timezone   TEXT NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP
);
