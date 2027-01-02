-- name: ListBooks :many
WITH params AS (
    SELECT CAST(sqlc.arg(sort_key) AS TEXT) AS sort_key
)
SELECT
    b.id,
    b.title,
    CAST(COALESCE((SELECT GROUP_CONCAT(name, ', ')
              FROM (SELECT a.name AS name
                    FROM book_authors ba
                    JOIN authors a ON a.id = ba.author_id
                    WHERE ba.book_id = b.id
                    ORDER BY ba.position)), '') AS TEXT) AS authors,
    b.bookmarked,
    b.rating,
    fa.dir_name AS author_dir,
    b.dir_name AS book_dir
FROM books b
JOIN authors fa ON fa.id = b.folder_author_id
CROSS JOIN params
WHERE sqlc.arg(term) = ''
   OR instr(lower(b.title), lower(sqlc.arg(term))) > 0
   OR EXISTS (SELECT 1
              FROM book_authors ba
              JOIN authors a ON a.id = ba.author_id
              WHERE ba.book_id = b.id
                AND instr(lower(a.name), lower(sqlc.arg(term))) > 0)
ORDER BY
    CASE WHEN params.sort_key = 'rating' THEN (b.rating IS NULL) END ASC,
    CASE WHEN params.sort_key = 'recent' THEN b.created_at END DESC,
    CASE WHEN params.sort_key = 'title' THEN b.title END COLLATE NOCASE ASC,
    CASE WHEN params.sort_key = 'author' THEN authors END COLLATE NOCASE ASC,
    CASE WHEN params.sort_key = 'rating' THEN b.rating END DESC,
    CASE WHEN params.sort_key IN ('recent', 'rating') THEN -b.id ELSE b.id END ASC
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountBooks :one
SELECT COUNT(*) FROM books b
WHERE sqlc.arg(term) = ''
   OR instr(lower(b.title), lower(sqlc.arg(term))) > 0
   OR EXISTS (SELECT 1
              FROM book_authors ba
              JOIN authors a ON a.id = ba.author_id
              WHERE ba.book_id = b.id
                AND instr(lower(a.name), lower(sqlc.arg(term))) > 0);

-- name: GetBookCoverPath :one
SELECT fa.dir_name AS author_dir, b.dir_name AS book_dir
FROM books b JOIN authors fa ON fa.id = b.folder_author_id
WHERE b.id = sqlc.arg(id);

-- name: GetBookDetails :one
SELECT
    b.id,
    b.title,
    b.description,
    b.published_date,
    b.series_position,
    b.rating,
    b.bookmarked,
    b.created_at,
    p.id AS publisher_id,
    p.name AS publisher_name,
    s.id AS series_id,
    s.name AS series_name,
    fa.dir_name AS author_dir,
    b.dir_name AS book_dir
FROM books b
JOIN authors fa ON fa.id = b.folder_author_id
LEFT JOIN publishers p ON p.id = b.publisher_id
LEFT JOIN series s ON s.id = b.series_id
WHERE b.id = sqlc.arg(id);

-- name: ListBookAuthors :many
SELECT a.id, a.name
FROM book_authors ba
JOIN authors a ON a.id = ba.author_id
WHERE ba.book_id = sqlc.arg(book_id)
ORDER BY ba.position;

-- name: ListBookTags :many
SELECT t.id, t.name
FROM book_tags bt
JOIN tags t ON t.id = bt.tag_id
WHERE bt.book_id = sqlc.arg(book_id)
ORDER BY t.name COLLATE NOCASE ASC;

-- name: ListBookIdentifiers :many
SELECT id, scheme, value
FROM book_identifiers
WHERE book_id = sqlc.arg(book_id)
ORDER BY id ASC;

-- name: ListBookFiles :many
SELECT id, format, file_name, size
FROM book_files
WHERE book_id = sqlc.arg(book_id)
ORDER BY format COLLATE NOCASE ASC, id ASC;

-- name: ListBookLanguages :many
SELECT language_code
FROM book_languages
WHERE book_id = sqlc.arg(book_id)
ORDER BY position ASC;
