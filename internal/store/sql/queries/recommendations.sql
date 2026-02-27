-- name: UpsertRecommendation :one
INSERT INTO recommendations (application_id, section, recommendation, position)
VALUES ($1, $2, $3, $4)
ON CONFLICT (application_id, section)
    DO UPDATE SET
                  recommendation = EXCLUDED.recommendation,
                  position = EXCLUDED.position,
                  updated_at = now()
RETURNING *;

-- name: ListRecommendations :many
SELECT * FROM recommendations WHERE application_id = $1 ORDER BY position;



