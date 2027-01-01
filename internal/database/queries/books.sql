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
