-- name: CreateRegistrationDisclosure :one
INSERT INTO registration_disclosure (registration_id,
                                     disclosure_body_id,
                                     other_disclosure_body,
                                     disclosure_purpose_id,
                                     other_disclosure_purpose)
VALUES ($1,
        $2,
        $3,
        $4,
        $5)
RETURNING id;

-- name: GetRegistrationDisclosureByRegistrationID :many
SELECT *
FROM registration_disclosure
WHERE registration_id = $1;

-- name: DeleteDataDisclosureBodiesAndPurposesByRegistrationID :exec
DELETE
FROM registration_disclosure
WHERE registration_id = $1;

-- name: ListRegistrationDisclosuresByRegistrationID :many
SELECT rbapod.id,
       rbapod.disclosure_body_id,
       rbapod.other_disclosure_body,
       ddpb.name as disclosure_body_name,
       rbapod.disclosure_purpose_id,
       rbapod.other_disclosure_purpose,
       ddp.name  as disclosure_purpose_name
FROM registration_disclosure rbapod
         JOIN disclosure_bodies ddpb on ddpb.id = rbapod.disclosure_body_id
         JOIN disclosure_purposes ddp on ddp.id = rbapod.disclosure_purpose_id
WHERE registration_id = $1
ORDER BY rbapod.created_at DESC;