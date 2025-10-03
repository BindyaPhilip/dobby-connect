-- name: CreateDataDisclosureBodyAndPurpose :one
INSERT INTO registration_bodies_and_purpose_of_disclosure (registration_id,
                                                           disclosure_body_id,
                                                           disclosure_purpose_id)
VALUES ($1,
        $2,
        $3)
RETURNING id;

-- name: GetDataDisclosureBodyAndPurposeByRegistrationID :one
SELECT * FROM registration_bodies_and_purpose_of_disclosure WHERE registration_id = $1;

-- name: DeleteDataDisclosureBodiesAndPurposesByRegistrationID :exec
DELETE
FROM registration_bodies_and_purpose_of_disclosure
WHERE registration_id = $1;

-- name: ListDataDisclosureBodyAndPurposesByRegistrationID :many
SELECT *
FROM registration_bodies_and_purpose_of_disclosure
WHERE registration_id = $1
ORDER BY created_at DESC;