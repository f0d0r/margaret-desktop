package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/db"
)

const (
	defaultPageLimit = 100
	maxPageLimit     = 500
)

// ErrCoverNotFound is returned by CoverFile when the book does not exist or
// has no cover.jpg in the library folder.
var ErrCoverNotFound = errors.New("cover not found")

// ListBooks returns one page of books in the open library, ordered by most
// recently added first. Query and Sort in params are accepted for forward
// compatibility but not applied yet (search/sorting is a follow-up).
func (m *Manager) ListBooks(params database.PageParams) (database.Page[BookListItem], error) {
	params = normalizePageParams(params)

	sess, err := m.currentSession()
	if err != nil {
		return database.Page[BookListItem]{}, err
	}

	ctx := context.Background()
	rows, err := sess.queries.ListBooks(ctx, db.ListBooksParams{
		Offset: int64(params.Offset),
		Limit:  int64(params.Limit),
	})
	if err != nil {
		return database.Page[BookListItem]{}, fmt.Errorf("list books: %w", err)
	}

	total, err := sess.queries.CountBooks(ctx)
	if err != nil {
		return database.Page[BookListItem]{}, fmt.Errorf("count books: %w", err)
	}

	items := make([]BookListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, BookListItem{
			ID:         row.ID,
			Title:      row.Title,
			Authors:    row.Authors,
			Bookmarked: row.Bookmarked != 0,
			Rating:     float64Ptr(row.Rating),
			CoverURL:   coverURL(sess.root, row),
		})
	}

	return database.Page[BookListItem]{Items: items, Total: total}, nil
}

// CoverFile resolves the cover.jpg path and file info for a book in the open
// library. It returns ErrCoverNotFound when the book does not exist or has no
// cover file.
func (m *Manager) CoverFile(bookID int64) (string, os.FileInfo, error) {
	sess, err := m.currentSession()
	if err != nil {
		return "", nil, err
	}

	row, err := sess.queries.GetBookCoverPath(context.Background(), bookID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrCoverNotFound
	}
	if err != nil {
		return "", nil, fmt.Errorf("lookup book cover: %w", err)
	}

	path, ok := coverPath(sess.root, row.AuthorDir, row.BookDir)
	if !ok {
		return "", nil, ErrCoverNotFound
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil, ErrCoverNotFound
	}
	if err != nil {
		return "", nil, fmt.Errorf("stat cover: %w", err)
	}
	if info.IsDir() {
		return "", nil, ErrCoverNotFound
	}
	return path, info, nil
}

func normalizePageParams(params database.PageParams) database.PageParams {
	if params.Limit <= 0 {
		params.Limit = defaultPageLimit
	}
	if params.Limit > maxPageLimit {
		params.Limit = maxPageLimit
	}
	if params.Offset < 0 {
		params.Offset = 0
	}
	return params
}

func float64Ptr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

// coverURL builds the frontend URL for a book's cover file, or nil when the
// book has no cover.jpg inside the library folder.
func coverURL(root string, row db.ListBooksRow) *string {
	path, ok := coverPath(root, row.AuthorDir, row.BookDir)
	if !ok {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	url := fmt.Sprintf("/library-covers/%d?v=%d", row.ID, info.ModTime().Unix())
	return &url
}

func coverPath(root, authorDir, bookDir string) (string, bool) {
	root = filepath.Clean(root)
	path := filepath.Join(root, authorDir, bookDir, "cover.jpg")
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return path, true
}
