-- name: CreateDPOMembership :one
INSERT INTO dpo_detail_memberships (dpo_detail_id,
                                    professional_membership_id,
                                    assigned_at)
VALUES ($1, $2, COALESCE($3, now()))
ON CONFLICT (dpo_detail_id, professional_membership_id)
    DO UPDATE SET assigned_at = dpo_detail_memberships.assigned_at
RETURNING dpo_detail_id, professional_membership_id, assigned_at;

-- name: DeleteDPOMembership :exec
DELETE
FROM dpo_detail_memberships
WHERE dpo_detail_id = $1;

-- name: CreateDPOQualification :one
INSERT INTO dpo_detail_qualifications (dpo_detail_id,
                                       education_qualification_id,
                                       course,
                                       assigned_at)
VALUES ($1, $2, $3, COALESCE($3, now()))
ON CONFLICT (dpo_detail_id, education_qualification_id)
    DO UPDATE SET assigned_at = dpo_detail_qualifications.assigned_at
RETURNING dpo_detail_id, education_qualification_id, assigned_at;

-- name: DeleteDPOQualification :exec
DELETE
FROM dpo_detail_qualifications
WHERE dpo_detail_id = $1;

-- name: ListDPOQualificationsByDPO :many
SELECT ddq.dpo_detail_id,
       ddq.education_qualification_id,
       pq.name        AS qualification_name,
       pq.description AS qualification_description,
       pq.status      AS qualification_status,
       ddq.assigned_at
FROM dpo_detail_qualifications ddq
         JOIN education_qualifications pq ON pq.id = ddq.education_qualification_id
WHERE ddq.dpo_detail_id = $1
ORDER BY ddq.assigned_at DESC;

-- name: ListDPOMembershipsByDPO :many
SELECT ddm.dpo_detail_id,
       ddm.professional_membership_id,
       pm.name        AS membership_name,
       pm.description AS membership_description,
       pm.status      AS membership_status,
       ddm.assigned_at
FROM dpo_detail_memberships ddm
         JOIN professional_memberships pm ON pm.id = ddm.professional_membership_id
WHERE ddm.dpo_detail_id = $1
ORDER BY ddm.assigned_at DESC;

-- name: InsertDPOCertification :one
INSERT INTO dpo_detail_certifications (dpo_detail_id,
                                       professional_certification_id,
                                       assigned_at)
VALUES ($1, $2, COALESCE($3, now()))
ON CONFLICT (dpo_detail_id, professional_certification_id)
    DO UPDATE SET assigned_at = dpo_detail_certifications.assigned_at
RETURNING dpo_detail_id, professional_certification_id, assigned_at;

-- name: ListDPOCertificationsByDPO :many
SELECT ddc.dpo_detail_id,
       ddc.professional_certification_id,
       pc.name        AS certification_name,
       pc.description AS certification_description,
       pc.status      AS certification_status,
       ddc.assigned_at
FROM dpo_detail_certifications ddc
         JOIN professional_certifications pc ON pc.id = ddc.professional_certification_id
WHERE ddc.dpo_detail_id = $1
ORDER BY ddc.assigned_at DESC;

-- name: DeleteDPOCertification :exec
DELETE
FROM dpo_detail_certifications
WHERE dpo_detail_id = $1;

-- name: CreateDPODetail :one
INSERT INTO dpo_details (email,
                         phone,
                         type,
                         first_name,
                         last_name,
                         years_of_experience,
                         other_titles,
                         registration_id,
                         village_id,
                         country_id,
                         address,
                         title_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (registration_id) DO UPDATE
    SET email               = EXCLUDED.email,
        phone               = EXCLUDED.phone,
        type                = EXCLUDED.type,
        first_name          = EXCLUDED.first_name,
        last_name           = EXCLUDED.last_name,
        years_of_experience = EXCLUDED.years_of_experience,
        other_titles        = EXCLUDED.other_titles,
        village_id          = EXCLUDED.village_id,
        country_id          = EXCLUDED.country_id,
        address             = EXCLUDED.address,
        title_id            = EXCLUDED.title_id,
        updated_at          = now()
RETURNING *;

-- name: DeleteDPODetail :exec
DELETE
FROM dpo_details
WHERE id = $1;

-- name: GetDPODetailByRegistrationId :one
SELECT dd.*,
       pdt.name as title_name
FROM dpo_details dd
         JOIN pdpo_dpo_titles pdt on dd.title_id = pdt.id
WHERE registration_id = $1;

-- name: GetDPODetailByTrackingNumber :one
SELECT dd.*,
       pdt.name as title_name
FROM dpo_details dd
         JOIN registrations r ON dd.registration_id = r.id
         JOIN applications a ON r.application_id = a.id
         JOIN pdpo_dpo_titles pdt on dd.title_id = pdt.id
WHERE a.tracking_number = $1;

-- name: GetDPODetailById :one
SELECT dd.*,
       pdt.name as title_name
FROM dpo_details dd
         JOIN pdpo_dpo_titles pdt on dd.title_id = pdt.id
WHERE dd.id = $1;