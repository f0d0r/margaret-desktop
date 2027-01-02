-- name: ListShelves :many
SELECT
    s.id,
    s.name,
    s.kind,
    s.built_in,
    (SELECT COUNT(*) FROM shelf_books sb WHERE sb.shelf_id = s.id) AS book_count
FROM shelves s
ORDER BY s.name COLLATE NOCASE ASC, s.id ASC;

-- name: GetShelfByID :one
SELECT
    s.id,
    s.name,
    s.kind,
    s.built_in,
    (SELECT COUNT(*) FROM shelf_books sb WHERE sb.shelf_id = s.id) AS book_count
FROM shelves s
WHERE s.id = sqlc.arg(id);

-- name: ListShelfRules :many
SELECT field, operator, value
FROM shelf_rules
WHERE shelf_id = sqlc.arg(shelf_id)
ORDER BY position ASC;

-- name: CreateShelf :one
INSERT INTO shelves (name, kind, built_in, created_at, updated_at)
VALUES (?, ?, 0, ?, ?)
RETURNING id, name, kind, built_in;

-- name: AddShelfRule :exec
INSERT INTO shelf_rules (shelf_id, position, field, operator, value)
VALUES (?, ?, ?, ?, ?);

-- name: UpdateShelf :exec
UPDATE shelves
SET name = sqlc.arg(name), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND built_in = 0;

-- name: DeleteShelfRules :exec
DELETE FROM shelf_rules WHERE shelf_id = sqlc.arg(shelf_id);

-- name: DeleteShelf :exec
DELETE FROM shelves WHERE id = sqlc.arg(id) AND built_in = 0;
