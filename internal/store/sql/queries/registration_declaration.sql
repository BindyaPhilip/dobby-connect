-- name: UpsertRegistrationDeclaration :one
INSERT INTO registration_declaration (registration_id,
                                      declarant_name,
                                      person_submitting_name,
                                      person_submitting_title,
                                      date_submitted,
                                      created_at,
                                      updated_at)
VALUES ($1,
        $2,
        $3,
        $4,
        $5,
        now(),
        now())
ON CONFLICT (registration_id) DO UPDATE
SET declarant_name = $1,
    person_submitting_name=$2,
    person_submitting_title =$3,
    date_submitted = $4,
    updated_at=now()
RETURNING *;


-- name: FindRegistrationDeclarationByTrackingNumber :one
SELECT
    rd.*
FROM registration_declaration rd
         JOIN registrations r ON rd.registration_id = r.id
         JOIN applications a ON r.application_id = a.id
WHERE a.tracking_number = $1;