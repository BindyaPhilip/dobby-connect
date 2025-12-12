-- name: GetApplicationKpi :one
SELECT
    COUNT(*) AS total,
    a.type AS application_type
FROM applications a
GROUP BY application_type;