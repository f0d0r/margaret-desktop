-- name: ListAuthors :many
SELECT id, name, dir_name, dir_key, birth_date, death_date, bio, created_at, updated_at
FROM authors
ORDER BY name;
