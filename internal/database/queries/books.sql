-- name: ListBooks :many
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
ORDER BY b.created_at DESC, b.id DESC
LIMIT sqlc.arg(limit) OFFSET sqlc.arg(offset);

-- name: CountBooks :one
SELECT COUNT(*) FROM books;

-- name: GetBookCoverPath :one
SELECT fa.dir_name AS author_dir, b.dir_name AS book_dir
FROM books b JOIN authors fa ON fa.id = b.folder_author_id
WHERE b.id = sqlc.arg(id);
