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

// ListBooks returns one page of books in the open library, filtered by
// params.Query (case-insensitive substring match on title or any author name)
// and ordered by params.Sort (recent | title | author | rating; unknown values
// fall back to recent). Total counts the filtered set.
func (m *Manager) ListBooks(params database.PageParams) (database.Page[BookListItem], error) {
	params = normalizePageParams(params)

	sess, err := m.currentSession()
	if err != nil {
		return database.Page[BookListItem]{}, err
	}

	ctx := context.Background()
	items := make([]BookListItem, 0, params.Limit)
	appendRow := func(id int64, title, authors string, bookmarked int64, rating sql.NullFloat64, authorDir, bookDir string) {
		items = append(items, BookListItem{
			ID:         id,
			Title:      title,
			Authors:    authors,
			Bookmarked: bookmarked != 0,
			Rating:     float64Ptr(rating),
			CoverURL:   coverURL(sess.root, id, authorDir, bookDir),
		})
	}

	rows, err := sess.queries.ListBooks(ctx, db.ListBooksParams{
		Term: params.Query, SortKey: params.Sort, Offset: int64(params.Offset), Limit: int64(params.Limit),
	})
	if err != nil {
		return database.Page[BookListItem]{}, fmt.Errorf("list books: %w", err)
	}
	for _, row := range rows {
		appendRow(row.ID, row.Title, row.Authors, row.Bookmarked, row.Rating, row.AuthorDir, row.BookDir)
	}

	total, err := sess.queries.CountBooks(ctx, params.Query)
	if err != nil {
		return database.Page[BookListItem]{}, fmt.Errorf("count books: %w", err)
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
	params.Query = strings.TrimSpace(params.Query)
	switch params.Sort {
	case "recent", "title", "author", "rating":
		// keep
	default:
		params.Sort = "recent"
	}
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
func coverURL(root string, bookID int64, authorDir, bookDir string) *string {
	path, ok := coverPath(root, authorDir, bookDir)
	if !ok {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	url := fmt.Sprintf("/library-covers/%d?v=%d", bookID, info.ModTime().Unix())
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
