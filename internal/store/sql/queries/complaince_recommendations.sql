-- name: UpsertComplianceRecommendation :one
INSERT INTO compliance_recommendations (compliance_id, section, recommendation, position)
VALUES ($1, $2, $3, $4)
ON CONFLICT (compliance_id, section)
    DO UPDATE SET
                  recommendation = EXCLUDED.recommendation,
                  position = EXCLUDED.position,
                  updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: ListComplianceRecommendations :many
SELECT * FROM compliance_recommendations WHERE compliance_id = $1;



