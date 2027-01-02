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
	"github.com/f0d0r/margaret-desktop/internal/mapper"
)

const (
	defaultPageLimit = 100
	maxPageLimit     = 500
)

// ErrCoverNotFound is returned by CoverFile when the book does not exist or
// has no cover.jpg in the library folder.
var ErrCoverNotFound = errors.New("cover not found")

// ErrBookNotFound is returned by GetBookDetails when no book has the given ID.
var ErrBookNotFound = errors.New("book not found")

// ListBooks returns one page of books in the open library, filtered by
// params.Query (case-insensitive substring match on title or any author name),
// optionally restricted to params.ShelfID (0 means all books), and ordered by
// params.Sort (recent | title | author | rating; unknown values fall back to
// recent). Total counts the filtered set.
func (m *Manager) ListBooks(params LibraryPageParams) (database.Page[BookListItem], error) {
	params = normalizePageParams(params)

	sess, err := m.currentSession()
	if err != nil {
		return database.Page[BookListItem]{}, err
	}

	ctx := context.Background()
	items := make([]BookListItem, 0, params.Limit)
	appendRow := func(id int64, title, authors string, bookmarked int64, rating sql.NullFloat64, authorDir, bookDir string) {
		authorNames := []string{}
		if authors != "" {
			authorNames = strings.Split(authors, ", ")
		}
		items = append(items, BookListItem{
			ID:         id,
			Title:      title,
			Authors:    authorNames,
			Bookmarked: bookmarked != 0,
			Rating:     mapper.Float64(rating),
			CoverURL:   coverURL(sess.root, id, authorDir, bookDir),
		})
	}

	rows, err := sess.queries.ListBooks(ctx, db.ListBooksParams{
		Term: params.Query, ShelfID: params.ShelfID, SortKey: params.Sort,
		Offset: int64(params.Offset), Limit: int64(params.Limit),
	})
	if err != nil {
		return database.Page[BookListItem]{}, fmt.Errorf("list books: %w", err)
	}
	for _, row := range rows {
		appendRow(row.ID, row.Title, row.Authors, row.Bookmarked, row.Rating, row.AuthorDir, row.BookDir)
	}

	total, err := sess.queries.CountBooks(ctx, db.CountBooksParams{
		Term: params.Query, ShelfID: params.ShelfID,
	})
	if err != nil {
		return database.Page[BookListItem]{}, fmt.Errorf("count books: %w", err)
	}

	return database.Page[BookListItem]{Items: items, Total: total}, nil
}

// GetBookDetails returns the full details of one book (inspector data plus
// relational IDs for the future metadata editor). It returns ErrBookNotFound
// when no book has the given ID.
func (m *Manager) GetBookDetails(bookID int64) (BookDetails, error) {
	sess, err := m.currentSession()
	if err != nil {
		return BookDetails{}, err
	}

	ctx := context.Background()
	row, err := sess.queries.GetBookDetails(ctx, bookID)
	if errors.Is(err, sql.ErrNoRows) {
		return BookDetails{}, ErrBookNotFound
	}
	if err != nil {
		return BookDetails{}, fmt.Errorf("get book details: %w", err)
	}

	details := BookDetails{
		ID:             row.ID,
		Title:          row.Title,
		Description:    mapper.String(row.Description),
		SeriesPosition: mapper.String(row.SeriesPosition),
		PublishedDate:  mapper.String(row.PublishedDate),
		Rating:         mapper.Float64(row.Rating),
		Bookmarked:     row.Bookmarked != 0,
		CoverURL:       coverURL(sess.root, row.ID, row.AuthorDir, row.BookDir),
		CreatedAt:      row.CreatedAt,
		Publisher:      publisherRef(row.PublisherID, row.PublisherName),
		Series:         seriesRef(row.SeriesID, row.SeriesName),
	}

	authorRows, err := sess.queries.ListBookAuthors(ctx, bookID)
	if err != nil {
		return BookDetails{}, fmt.Errorf("list book authors: %w", err)
	}
	details.Authors = make([]AuthorRef, 0, len(authorRows))
	for _, authorRow := range authorRows {
		details.Authors = append(details.Authors, AuthorRef{ID: authorRow.ID, Name: authorRow.Name})
	}

	tagRows, err := sess.queries.ListBookTags(ctx, bookID)
	if err != nil {
		return BookDetails{}, fmt.Errorf("list book tags: %w", err)
	}
	details.Tags = make([]TagRef, 0, len(tagRows))
	for _, tagRow := range tagRows {
		details.Tags = append(details.Tags, TagRef{ID: tagRow.ID, Name: tagRow.Name})
	}

	identifierRows, err := sess.queries.ListBookIdentifiers(ctx, bookID)
	if err != nil {
		return BookDetails{}, fmt.Errorf("list book identifiers: %w", err)
	}
	details.Identifiers = make([]BookIdentifierRef, 0, len(identifierRows))
	for _, identifierRow := range identifierRows {
		details.Identifiers = append(details.Identifiers, BookIdentifierRef{
			ID: identifierRow.ID, Scheme: identifierRow.Scheme, Value: identifierRow.Value,
		})
	}

	fileRows, err := sess.queries.ListBookFiles(ctx, bookID)
	if err != nil {
		return BookDetails{}, fmt.Errorf("list book files: %w", err)
	}
	details.Files = make([]BookFileRef, 0, len(fileRows))
	for _, fileRow := range fileRows {
		details.Files = append(details.Files, BookFileRef{
			ID: fileRow.ID, Format: fileRow.Format, FileName: fileRow.FileName, Size: fileRow.Size,
		})
	}

	languages, err := sess.queries.ListBookLanguages(ctx, bookID)
	if err != nil {
		return BookDetails{}, fmt.Errorf("list book languages: %w", err)
	}
	details.Languages = languages
	if details.Languages == nil {
		details.Languages = []string{}
	}

	return details, nil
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

func normalizePageParams(params LibraryPageParams) LibraryPageParams {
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
	if params.ShelfID < 0 {
		params.ShelfID = 0
	}
	return params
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
