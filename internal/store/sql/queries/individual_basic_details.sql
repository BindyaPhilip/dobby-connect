-- name: UpsertIndividualBasicDetails :one
INSERT INTO individual_basic_details (id_number,
                                      id_type,
                                      first_name,
                                      middle_name,
                                      last_name,
                                      registration_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (registration_id) DO UPDATE SET id_number=excluded.id_number,
                                            id_type = excluded.id_type,
                                            first_name = excluded.first_name,
                                            middle_name = excluded.middle_name,
                                            last_name = excluded.last_name
RETURNING *;

-- name: FindIndividualByIdNumber :one
SELECT id,
       id_number,
       id_type,
       first_name,
       middle_name,
       last_name,
       registration_id
FROM individual_basic_details
WHERE id_number = $1;

-- name: FindIndividualByRegistrationId :one
SELECT id,
       id_number,
       id_type,
       first_name,
       middle_name,
       last_name,
       registration_id
FROM individual_basic_details
WHERE registration_id = $1;

-- name: ExistsIndividualBasicDetailByRegistrationNumber :one
SELECT EXISTS(SELECT 1 FROM individual_basic_details WHERE id_number = $1 AND registration_id != $2);