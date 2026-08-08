-- name: UpsertPolicy :one
INSERT INTO global_policy (notification_type, channel, region, enabled)
VALUES ($1, $2, $3, $4)
ON CONFLICT (notification_type, channel, region)
DO UPDATE SET enabled = $4, updated_at = CURRENT_TIMESTAMP
RETURNING id, notification_type, channel, region, enabled, created_at, updated_at;

-- name: ListPolicies :many
SELECT id, notification_type, channel, region, enabled, created_at, updated_at FROM global_policy
ORDER BY created_at ASC
LIMIT $1 OFFSET $2;

-- name: CountPolicies :one
SELECT COUNT(*) FROM global_policy;

-- name: FindPolicyForEvaluation :one
SELECT id, notification_type, channel, region, enabled, created_at, updated_at FROM global_policy
WHERE notification_type = $1 AND channel = $2 AND region = $3;
