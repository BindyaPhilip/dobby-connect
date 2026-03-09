-- name: GetUserProfileByUserID :one
SELECT
    up.id AS profile_id,
    up.name,
    u.username,
    u.phone
FROM auth.user_profiles up
JOIN auth.users u ON u.id = up.user_id
WHERE up.user_id = $1;
