
-- name: ListDisclosureBodyPurposes :many
SELECT dbp.*,
       db.name as body_name,
       dp.name as purpose_name
FROM disclosure_body_purposes dbp
         JOIN disclosure_bodies db on dbp.body_id = db.id
         JOIN disclosure_purposes dp on dbp.purpose_id = dp.id
WHERE (NOT COALESCE(@has_body_id::boolean, false)
    OR dbp.body_id = @body_id
          )
ORDER BY db.name;