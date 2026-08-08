-- name: GetDefaultPreferences :many
SELECT id, notification_type, channel, enabled FROM default_preference ORDER BY notification_type, channel;

-- name: GetDefaultPreference :one
SELECT id, notification_type, channel, enabled FROM default_preference
WHERE notification_type = $1 AND channel = $2;

-- name: GetUserPreferencesByUser :many
SELECT id, user_id, notification_type, channel, enabled, created_at, updated_at FROM user_preference
WHERE user_id = $1
ORDER BY notification_type, channel;

-- name: GetUserPreference :one
SELECT id, user_id, notification_type, channel, enabled, created_at, updated_at FROM user_preference
WHERE user_id = $1 AND notification_type = $2 AND channel = $3;

-- name: UpsertUserPreference :one
INSERT INTO user_preference (user_id, notification_type, channel, enabled)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, notification_type, channel)
DO UPDATE SET enabled = $4, updated_at = CURRENT_TIMESTAMP
RETURNING id, user_id, notification_type, channel, enabled, created_at, updated_at;

-- name: DeleteUserPreference :one
DELETE FROM user_preference
WHERE user_id = $1 AND notification_type = $2 AND channel = $3
RETURNING id;

-- name: GetQuietHours :one
SELECT id, user_id, start_time, end_time, timezone, updated_at FROM quiet_hours
WHERE user_id = $1;

-- name: UpsertQuietHours :one
INSERT INTO quiet_hours (user_id, start_time, end_time, timezone)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id)
DO UPDATE SET start_time = $2, end_time = $3, timezone = $4, updated_at = CURRENT_TIMESTAMP
RETURNING id, user_id, start_time, end_time, timezone, updated_at;

-- name: DeleteQuietHours :one
DELETE FROM quiet_hours WHERE user_id = $1
RETURNING id;
