-- +goose Up
CREATE TABLE authors (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    dir_name    TEXT NOT NULL,
    dir_key     TEXT NOT NULL UNIQUE,
    birth_date  TEXT,
    death_date  TEXT,
    bio         TEXT,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE TABLE publishers (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    url        TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE series (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE books (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    title            TEXT NOT NULL,
    description      TEXT,
    publisher_id     INTEGER REFERENCES publishers(id) ON DELETE SET NULL,
    published_date   TEXT,
    series_id        INTEGER REFERENCES series(id) ON DELETE SET NULL,
    series_position  TEXT,
    folder_author_id INTEGER NOT NULL REFERENCES authors(id) ON DELETE RESTRICT,
    dir_name         TEXT NOT NULL,
    dir_key          TEXT NOT NULL,
    rating           REAL CHECK (rating IS NULL OR (rating >= 0 AND rating <= 5)),
    bookmarked       INTEGER NOT NULL DEFAULT 0 CHECK (bookmarked IN (0, 1)),
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL,
    UNIQUE (folder_author_id, dir_key)
);

CREATE INDEX idx_books_created_at_id ON books(created_at DESC, id DESC);

CREATE TABLE book_authors (
    book_id   INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    author_id INTEGER NOT NULL REFERENCES authors(id) ON DELETE RESTRICT,
    position  INTEGER NOT NULL,
    PRIMARY KEY (book_id, author_id),
    UNIQUE (book_id, position)
);

CREATE INDEX idx_book_authors_author_id ON book_authors(author_id);

CREATE TABLE book_files (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    format     TEXT NOT NULL,
    file_name  TEXT NOT NULL,
    file_key   TEXT NOT NULL,
    size       INTEGER NOT NULL,
    mtime      INTEGER NOT NULL,
    sha256     TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (book_id, file_key),
    UNIQUE (sha256)
);

CREATE INDEX idx_books_series_id ON books(series_id);
CREATE INDEX idx_books_publisher_id ON books(publisher_id);

CREATE TABLE shelves (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('manual', 'smart')),
    built_in   INTEGER NOT NULL DEFAULT 0 CHECK (built_in IN (0, 1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE shelf_rules (
    shelf_id INTEGER NOT NULL REFERENCES shelves(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    field    TEXT NOT NULL,
    operator TEXT NOT NULL,
    value    TEXT NOT NULL,
    PRIMARY KEY (shelf_id, position)
);

CREATE TABLE shelf_books (
    shelf_id INTEGER NOT NULL REFERENCES shelves(id) ON DELETE CASCADE,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    added_at TEXT NOT NULL,
    PRIMARY KEY (shelf_id, book_id)
);

CREATE INDEX idx_shelf_books_book_id ON shelf_books(book_id);

CREATE TABLE tags (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    name_key   TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE book_tags (
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, tag_id)
);

CREATE INDEX idx_book_tags_tag_id ON book_tags(tag_id);

CREATE TABLE book_languages (
    book_id       INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    language_code TEXT NOT NULL,
    position      INTEGER NOT NULL,
    PRIMARY KEY (book_id, language_code),
    UNIQUE (book_id, position)
);

CREATE INDEX idx_book_languages_code ON book_languages(language_code);

CREATE TABLE book_identifiers (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    scheme     TEXT NOT NULL CHECK (length(trim(scheme)) > 0),
    value      TEXT NOT NULL CHECK (length(trim(value)) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (book_id, scheme, value)
);
CREATE INDEX idx_book_identifiers_book_id
    ON book_identifiers(book_id);
CREATE INDEX idx_book_identifiers_scheme_value
    ON book_identifiers(scheme, value);

-- +goose Down
DROP INDEX IF EXISTS idx_book_identifiers_scheme_value;
DROP INDEX IF EXISTS idx_book_identifiers_book_id;
DROP TABLE IF EXISTS book_identifiers;
DROP INDEX IF EXISTS idx_book_languages_code;
DROP TABLE IF EXISTS book_languages;
DROP INDEX IF EXISTS idx_book_tags_tag_id;
DROP TABLE IF EXISTS book_tags;
DROP INDEX IF EXISTS idx_shelf_books_book_id;
DROP TABLE IF EXISTS shelf_books;
DROP TABLE IF EXISTS shelf_rules;
DROP TABLE IF EXISTS shelves;
DROP INDEX IF EXISTS idx_books_series_id;
DROP INDEX IF EXISTS idx_books_publisher_id;
DROP TABLE IF EXISTS book_files;
DROP INDEX IF EXISTS idx_book_authors_author_id;
DROP TABLE IF EXISTS book_authors;
DROP INDEX IF EXISTS idx_books_created_at_id;
DROP TABLE IF EXISTS books;
DROP TABLE IF EXISTS series;
DROP TABLE IF EXISTS publishers;
DROP TABLE IF EXISTS authors;
