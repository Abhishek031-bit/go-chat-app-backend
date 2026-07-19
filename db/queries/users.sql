-- name: GetUserProfileByID :one
SELECT
    id,
    username,
    email,
    display_name,
    bio,
    avatar_url,
    is_online,
    last_seen,
    created_at
FROM users WHERE id = $1 LIMIT 1;

-- name: SearchUsers :many
SELECT
    id,
    username,
    display_name,
    avatar_url,
    is_online
FROM users
WHERE
    username ILIKE '%' || @search::text || '%'
    OR display_name ILIKE '%' || @search::text || '%'
ORDER BY username
LIMIT @page_size::int
OFFSET @page_offset::int;


-- name: UpdateProfile :one
UPDATE users SET
    display_name = $2,
    bio = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;
