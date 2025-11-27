-- name: CreateDataDisclosureCountryPurposeDescription :one
INSERT INTO registration_countries_and_purpose_of_disclosure (registration_id,
                                                              country_id,
                                                              purpose,
                                                              description)
VALUES ($1,
        $2,
        $3,
        $4)
RETURNING id;

-- name: GetDataDisclosureCountryPurposeDescriptionByRegistrationID :one
SELECT *
FROM registration_countries_and_purpose_of_disclosure
WHERE registration_id = $1;

-- name: DeleteDataDisclosureCountryPurposeDescriptionByRegistrationID :exec
DELETE
FROM registration_countries_and_purpose_of_disclosure
WHERE registration_id = $1;

-- name: ListDataDisclosureCountryPurposeDescriptionByRegistrationID :many
SELECT rcapod.*,au.name as country_name
FROM registration_countries_and_purpose_of_disclosure rcapod
JOIN admin_units au ON rcapod.country_id = au.id
WHERE registration_id = $1
ORDER BY created_at DESC;