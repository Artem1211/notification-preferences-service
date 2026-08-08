CREATE TYPE notification_type AS ENUM (
  'transactional_email',
  'marketing_email',
  'transactional_sms',
  'marketing_sms',
  'transactional_push',
  'marketing_push'
);

CREATE TYPE channel AS ENUM ('email', 'sms', 'push');

CREATE TABLE default_preference (
  id                TEXT NOT NULL DEFAULT gen_random_uuid()::text PRIMARY KEY,
  notification_type notification_type NOT NULL,
  channel           channel NOT NULL,
  enabled           BOOLEAN NOT NULL,
  UNIQUE (notification_type, channel)
);

INSERT INTO default_preference (notification_type, channel, enabled) VALUES
  ('transactional_email', 'email', TRUE),
  ('marketing_email', 'email', FALSE),
  ('transactional_sms', 'sms', TRUE),
  ('marketing_sms', 'sms', FALSE),
  ('transactional_push', 'push', TRUE),
  ('marketing_push', 'push', FALSE)
ON CONFLICT (notification_type, channel) DO NOTHING;
