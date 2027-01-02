-- name: ListShelves :many
SELECT id, name, kind, built_in
FROM shelves
ORDER BY name COLLATE NOCASE ASC, id ASC;

-- name: CreateShelf :one
INSERT INTO shelves (name, kind, built_in, created_at, updated_at)
VALUES (?, ?, 0, ?, ?)
RETURNING id, name, kind, built_in;

-- name: AddShelfRule :exec
INSERT INTO shelf_rules (shelf_id, position, field, operator, value)
VALUES (?, ?, ?, ?, ?);
