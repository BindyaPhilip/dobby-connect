-- name: CreateIndividualBasicDetails :one
INSERT INTO individual_basic_details (
    id_number,
    id_type,
    first_name,
    last_name,
    registration_id
) VALUES (
             $1, $2, $3, $4, $5
         )
RETURNING
    id,
    id_number,
    id_type,
    first_name,
    last_name,
    registration_id;

-- name: FindIndividualByIdNumber :one
SELECT
    id,
    id_number,
    id_type,
    first_name,
    last_name,
    registration_id
FROM individual_basic_details
WHERE id_number = $1;

-- name: FindIndividualByRegistrationId :one
SELECT
    id,
    id_number,
    id_type,
    first_name,
    last_name,
    registration_id
FROM individual_basic_details
WHERE registration_id = $1;

-- name: UpdateIndividualBasicDetails :one
UPDATE individual_basic_details
SET
    id_number = $2,
    id_type = $3,
    first_name = $4,
    last_name = $5
WHERE id = $1
RETURNING
    id,
    id_number,
    id_type,
    first_name,
    last_name,
    registration_id;

-- name: ExistsIndividualBasicDetailByRegistrationNumber :one
SELECT EXISTS(SELECT 1 FROM individual_basic_details WHERE id_number = $1 AND registration_id != $2);