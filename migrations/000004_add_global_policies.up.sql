CREATE TABLE global_policy (
  id                TEXT NOT NULL DEFAULT gen_random_uuid()::text PRIMARY KEY,
  notification_type notification_type NOT NULL,
  channel           channel NOT NULL,
  region            TEXT NOT NULL,
  enabled           BOOLEAN NOT NULL DEFAULT FALSE,
  created_at        TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (notification_type, channel, region)
);
