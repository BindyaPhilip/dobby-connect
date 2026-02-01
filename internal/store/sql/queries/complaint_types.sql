-- name: GetComplaintTypeById :one
SELECT *
FROM complaint_types
WHERE id = $1;

-- name: ListComplaintTypes :many
SELECT *
FROM complaint_types
ORDER BY created_at DESC;

-- name: GetNatureOfComplaintById :one
SELECT *
FROM nature_of_complaints
WHERE id = $1;

-- name: ListNatureOfComplaints :many
SELECT *
FROM nature_of_complaints
WHERE
    (NOT COALESCE(@has_search::boolean, false)
        OR name ILIKE '%' || @search::text || '%'
        ) AND
    (NOT COALESCE(@has_complaint_type_id::boolean, false)
        OR complaint_type_id = @complaint_type_id
        )
ORDER BY created_at DESC;
