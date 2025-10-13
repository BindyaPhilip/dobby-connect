-- name: CreateRegistrationRenewal :one
INSERT INTO registration_renewals (registry_id, application_id)
VALUES ($1, $2)
RETURNING *;
