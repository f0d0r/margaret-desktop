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
WHERE (sqlc.arg(term) = ''
   OR instr(lower(b.title), lower(sqlc.arg(term))) > 0
   OR EXISTS (SELECT 1
              FROM book_authors ba
              JOIN authors a ON a.id = ba.author_id
              WHERE ba.book_id = b.id
                AND instr(lower(a.name), lower(sqlc.arg(term))) > 0))
  AND (
    sqlc.arg(shelf_id) = 0
    OR EXISTS (
      SELECT 1
      FROM shelves sh
      WHERE sh.id = sqlc.arg(shelf_id)
        AND (
          (sh.kind = 'manual' AND EXISTS (
            SELECT 1 FROM shelf_books sb
            WHERE sb.shelf_id = sh.id AND sb.book_id = b.id
          ))
          OR (
            sh.kind = 'smart'
            AND EXISTS (
              SELECT 1 FROM shelf_rules r WHERE r.shelf_id = sh.id
            )
            AND NOT EXISTS (
              SELECT 1 FROM shelf_rules r
              WHERE r.shelf_id = sh.id
                AND NOT (
                  CASE r.field
                    WHEN 'bookmarked' THEN
                      CASE r.operator
                        WHEN 'is' THEN b.bookmarked = CASE WHEN lower(r.value) = 'true' THEN 1 ELSE 0 END
                        WHEN 'is-not' THEN b.bookmarked <> CASE WHEN lower(r.value) = 'true' THEN 1 ELSE 0 END
                        ELSE 0
                      END
                    WHEN 'title' THEN
                      CASE WHEN r.operator = 'contains'
                           THEN instr(lower(b.title), lower(r.value)) > 0
                           ELSE 0 END
                    WHEN 'series' THEN
                      CASE r.operator
                        WHEN 'is' THEN lower(COALESCE((SELECT s.name FROM series s WHERE s.id = b.series_id), '')) = lower(r.value)
                        WHEN 'is-not' THEN lower(COALESCE((SELECT s.name FROM series s WHERE s.id = b.series_id), '')) <> lower(r.value)
                        WHEN 'contains' THEN instr(lower(COALESCE((SELECT s.name FROM series s WHERE s.id = b.series_id), '')), lower(r.value)) > 0
                        ELSE 0
                      END
                    WHEN 'author' THEN
                      CASE r.operator
                        WHEN 'is' THEN EXISTS (
                          SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                          WHERE ba.book_id = b.id AND lower(a.name) = lower(r.value)
                        )
                        WHEN 'is-not' THEN NOT EXISTS (
                          SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                          WHERE ba.book_id = b.id AND lower(a.name) = lower(r.value)
                        )
                        WHEN 'contains' THEN EXISTS (
                          SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                          WHERE ba.book_id = b.id AND instr(lower(a.name), lower(r.value)) > 0
                        )
                        ELSE 0
                      END
                    WHEN 'format' THEN
                      CASE r.operator
                        WHEN 'is' THEN EXISTS (
                          SELECT 1 FROM book_files bf
                          WHERE bf.book_id = b.id AND lower(bf.format) = lower(r.value)
                        )
                        WHEN 'is-not' THEN NOT EXISTS (
                          SELECT 1 FROM book_files bf
                          WHERE bf.book_id = b.id AND lower(bf.format) = lower(r.value)
                        )
                        ELSE 0
                      END
                    WHEN 'language' THEN
                      CASE r.operator
                        WHEN 'is' THEN EXISTS (
                          SELECT 1 FROM book_languages bl
                          WHERE bl.book_id = b.id AND lower(bl.language_code) = lower(r.value)
                        )
                        WHEN 'is-not' THEN NOT EXISTS (
                          SELECT 1 FROM book_languages bl
                          WHERE bl.book_id = b.id AND lower(bl.language_code) = lower(r.value)
                        )
                        ELSE 0
                      END
                    WHEN 'rating' THEN
                      CASE WHEN r.operator = 'at-least' AND b.rating IS NOT NULL
                           THEN b.rating >= CAST(r.value AS REAL)
                           ELSE 0 END
                    WHEN 'added' THEN
                      CASE r.operator
                        WHEN 'within' THEN COALESCE(julianday('now') - julianday(b.created_at), 0) <= CAST(r.value AS REAL)
                        WHEN 'over' THEN COALESCE(julianday('now') - julianday(b.created_at), 0) > CAST(r.value AS REAL)
                        ELSE 0
                      END
                    ELSE 0
                  END
                )
            )
          )
        )
    )
  )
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
WHERE (sqlc.arg(term) = ''
   OR instr(lower(b.title), lower(sqlc.arg(term))) > 0
   OR EXISTS (SELECT 1
              FROM book_authors ba
              JOIN authors a ON a.id = ba.author_id
              WHERE ba.book_id = b.id
                AND instr(lower(a.name), lower(sqlc.arg(term))) > 0))
  AND (
    sqlc.arg(shelf_id) = 0
    OR EXISTS (
      SELECT 1
      FROM shelves sh
      WHERE sh.id = sqlc.arg(shelf_id)
        AND (
          (sh.kind = 'manual' AND EXISTS (
            SELECT 1 FROM shelf_books sb
            WHERE sb.shelf_id = sh.id AND sb.book_id = b.id
          ))
          OR (
            sh.kind = 'smart'
            AND EXISTS (
              SELECT 1 FROM shelf_rules r WHERE r.shelf_id = sh.id
            )
            AND NOT EXISTS (
              SELECT 1 FROM shelf_rules r
              WHERE r.shelf_id = sh.id
                AND NOT (
                  CASE r.field
                    WHEN 'bookmarked' THEN
                      CASE r.operator
                        WHEN 'is' THEN b.bookmarked = CASE WHEN lower(r.value) = 'true' THEN 1 ELSE 0 END
                        WHEN 'is-not' THEN b.bookmarked <> CASE WHEN lower(r.value) = 'true' THEN 1 ELSE 0 END
                        ELSE 0
                      END
                    WHEN 'title' THEN
                      CASE WHEN r.operator = 'contains'
                           THEN instr(lower(b.title), lower(r.value)) > 0
                           ELSE 0 END
                    WHEN 'series' THEN
                      CASE r.operator
                        WHEN 'is' THEN lower(COALESCE((SELECT s.name FROM series s WHERE s.id = b.series_id), '')) = lower(r.value)
                        WHEN 'is-not' THEN lower(COALESCE((SELECT s.name FROM series s WHERE s.id = b.series_id), '')) <> lower(r.value)
                        WHEN 'contains' THEN instr(lower(COALESCE((SELECT s.name FROM series s WHERE s.id = b.series_id), '')), lower(r.value)) > 0
                        ELSE 0
                      END
                    WHEN 'author' THEN
                      CASE r.operator
                        WHEN 'is' THEN EXISTS (
                          SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                          WHERE ba.book_id = b.id AND lower(a.name) = lower(r.value)
                        )
                        WHEN 'is-not' THEN NOT EXISTS (
                          SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                          WHERE ba.book_id = b.id AND lower(a.name) = lower(r.value)
                        )
                        WHEN 'contains' THEN EXISTS (
                          SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                          WHERE ba.book_id = b.id AND instr(lower(a.name), lower(r.value)) > 0
                        )
                        ELSE 0
                      END
                    WHEN 'format' THEN
                      CASE r.operator
                        WHEN 'is' THEN EXISTS (
                          SELECT 1 FROM book_files bf
                          WHERE bf.book_id = b.id AND lower(bf.format) = lower(r.value)
                        )
                        WHEN 'is-not' THEN NOT EXISTS (
                          SELECT 1 FROM book_files bf
                          WHERE bf.book_id = b.id AND lower(bf.format) = lower(r.value)
                        )
                        ELSE 0
                      END
                    WHEN 'language' THEN
                      CASE r.operator
                        WHEN 'is' THEN EXISTS (
                          SELECT 1 FROM book_languages bl
                          WHERE bl.book_id = b.id AND lower(bl.language_code) = lower(r.value)
                        )
                        WHEN 'is-not' THEN NOT EXISTS (
                          SELECT 1 FROM book_languages bl
                          WHERE bl.book_id = b.id AND lower(bl.language_code) = lower(r.value)
                        )
                        ELSE 0
                      END
                    WHEN 'rating' THEN
                      CASE WHEN r.operator = 'at-least' AND b.rating IS NOT NULL
                           THEN b.rating >= CAST(r.value AS REAL)
                           ELSE 0 END
                    WHEN 'added' THEN
                      CASE r.operator
                        WHEN 'within' THEN COALESCE(julianday('now') - julianday(b.created_at), 0) <= CAST(r.value AS REAL)
                        WHEN 'over' THEN COALESCE(julianday('now') - julianday(b.created_at), 0) > CAST(r.value AS REAL)
                        ELSE 0
                      END
                    ELSE 0
                  END
                )
            )
          )
        )
    )
  );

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
