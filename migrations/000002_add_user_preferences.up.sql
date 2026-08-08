CREATE TABLE user_preference (
  id                TEXT NOT NULL DEFAULT gen_random_uuid()::text PRIMARY KEY,
  user_id           TEXT NOT NULL,
  notification_type notification_type NOT NULL,
  channel           channel NOT NULL,
  enabled           BOOLEAN NOT NULL,
  created_at        TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (user_id, notification_type, channel)
);

CREATE INDEX user_preference_user_id_idx ON user_preference (user_id);
