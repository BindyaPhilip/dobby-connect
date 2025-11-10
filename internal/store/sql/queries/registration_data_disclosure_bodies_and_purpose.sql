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
SELECT rbapod.id,rbapod.disclosure_body_id,ddpb.name as disclosure_body_name,rbapod.disclosure_purpose_id,ddp.name as disclosure_purpose_name
FROM registration_bodies_and_purpose_of_disclosure rbapod
JOIN public.data_disclosure_person_body ddpb on ddpb.id = registration_bodies_and_purpose_of_disclosure.disclosure_body_id
JOIN public.data_disclosure_purpose ddp on rbapod.disclosure_purpose_id = ddp.id
WHERE registration_id = $1
ORDER BY rbapod.created_at DESC;