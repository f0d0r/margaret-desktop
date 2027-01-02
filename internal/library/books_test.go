package library

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/database"
)

type seedBookSpec struct {
	title      string
	dirName    string
	createdAt  string
	rating     sql.NullFloat64
	bookmarked int64
	authors    []string // author names, in position order
	withCover  bool

	description    sql.NullString
	publisherID    sql.NullInt64
	publishedDate  sql.NullString
	seriesID       sql.NullInt64
	seriesPosition sql.NullString
	tags           []string
	identifiers    []seedIdentifier
	files          []seedFile
	languages      []string
}

type seedIdentifier struct {
	scheme string
	value  string
}

type seedFile struct {
	format   string
	fileName string
	size     int64
}

func seedAuthor(t *testing.T, conn *sql.DB, name, dirName string) int64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO authors (name, dir_name, dir_key, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, dirName, dirName, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert author %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("author last insert id: %v", err)
	}
	return id
}

func seedPublisher(t *testing.T, conn *sql.DB, name string) int64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO publishers (name, created_at, updated_at) VALUES (?, ?, ?)`,
		name, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert publisher %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("publisher last insert id: %v", err)
	}
	return id
}

func seedSeries(t *testing.T, conn *sql.DB, name string) int64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO series (name, created_at, updated_at) VALUES (?, ?, ?)`,
		name, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert series %q: %v", name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("series last insert id: %v", err)
	}
	return id
}

func seedTag(t *testing.T, conn *sql.DB, name string) int64 {
	t.Helper()
	var existingID int64
	if err := conn.QueryRow(`SELECT id FROM tags WHERE name_key = lower(?)`, name).Scan(&existingID); err == nil {
		return existingID
	}
	res2, err := conn.Exec(
		`INSERT INTO tags (name, name_key, created_at, updated_at) VALUES (?, lower(?), ?, ?)`,
		name, name, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert tag %q: %v", name, err)
	}
	id, err := res2.LastInsertId()
	if err != nil {
		t.Fatalf("tag last insert id: %v", err)
	}
	return id
}

func seedBook(t *testing.T, conn *sql.DB, libraryPath string, folderAuthorID int64, authorIDsByName map[string]int64, spec seedBookSpec) int64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO books (title, description, publisher_id, published_date, series_id, series_position,
		 folder_author_id, dir_name, dir_key, rating, bookmarked, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		spec.title, spec.description, spec.publisherID, spec.publishedDate, spec.seriesID, spec.seriesPosition,
		folderAuthorID, spec.dirName, spec.dirName, spec.rating, spec.bookmarked,
		spec.createdAt, spec.createdAt,
	)
	if err != nil {
		t.Fatalf("insert book %q: %v", spec.title, err)
	}
	bookID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book last insert id: %v", err)
	}
	for _, tagName := range spec.tags {
		tagID := seedTag(t, conn, tagName)
		if _, err := conn.Exec(
			`INSERT INTO book_tags (book_id, tag_id) VALUES (?, ?)`, bookID, tagID,
		); err != nil {
			t.Fatalf("insert book_tags for %q: %v", spec.title, err)
		}
	}
	for _, identifier := range spec.identifiers {
		if _, err := conn.Exec(
			`INSERT INTO book_identifiers (book_id, scheme, value, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			bookID, identifier.scheme, identifier.value, spec.createdAt, spec.createdAt,
		); err != nil {
			t.Fatalf("insert book_identifiers for %q: %v", spec.title, err)
		}
	}
	for _, file := range spec.files {
		if _, err := conn.Exec(
			`INSERT INTO book_files (book_id, format, file_name, file_key, size, mtime, sha256, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			bookID, file.format, file.fileName, strings.ToLower(file.fileName), file.size, 0,
			fmt.Sprintf("sha-%d-%s", bookID, file.fileName), spec.createdAt, spec.createdAt,
		); err != nil {
			t.Fatalf("insert book_files for %q: %v", spec.title, err)
		}
	}
	for position, code := range spec.languages {
		if _, err := conn.Exec(
			`INSERT INTO book_languages (book_id, language_code, position) VALUES (?, ?, ?)`,
			bookID, code, position,
		); err != nil {
			t.Fatalf("insert book_languages for %q: %v", spec.title, err)
		}
	}
	for position, name := range spec.authors {
		if _, err := conn.Exec(
			`INSERT INTO book_authors (book_id, author_id, position) VALUES (?, ?, ?)`,
			bookID, authorIDsByName[name], position,
		); err != nil {
			t.Fatalf("insert book_authors for %q: %v", spec.title, err)
		}
	}
	if spec.withCover {
		coverDir := filepath.Join(libraryPath, "Frank Herbert", spec.dirName)
		if err := os.MkdirAll(coverDir, 0o755); err != nil {
			t.Fatalf("create cover dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(coverDir, "cover.jpg"), []byte("fake-jpeg"), 0o644); err != nil {
			t.Fatalf("write cover.jpg: %v", err)
		}
	}
	return bookID
}

func TestListBooksNoLibraryReturnsError(t *testing.T) {
	setupIsolatedConfig(t)

	if _, err := NewManager().ListBooks(LibraryPageParams{}); !errors.Is(err, ErrNoLibrary) {
		t.Fatalf("ListBooks error = %v, want ErrNoLibrary", err)
	}
}

func TestListBooksEmptyLibrary(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := filepath.Join(t.TempDir(), "library")

	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	defer func() { _ = manager.Disconnect() }()

	page, err := manager.ListBooks(LibraryPageParams{})
	if err != nil {
		t.Fatalf("ListBooks: %v", err)
	}
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("page = %+v, want empty with total 0", page)
	}
	if page.Items == nil {
		t.Fatal("Items is nil, want empty (non-null) slice")
	}
}

func TestListBooksPaginationMappingAndCoverURL(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := filepath.Join(t.TempDir(), "library")

	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	defer func() { _ = manager.Disconnect() }()

	conn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}

	folderAuthorID := seedAuthor(t, conn, "Frank Herbert", "Frank Herbert")
	authorIDs := map[string]int64{
		"Frank Herbert": folderAuthorID,
		"Brian Herbert": seedAuthor(t, conn, "Brian Herbert", "Brian Herbert"),
	}

	duneID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Dune", dirName: "Dune", createdAt: "2026-01-03T00:00:00Z",
		rating: sql.NullFloat64{Float64: 4.5, Valid: true}, bookmarked: 1,
		authors: []string{"Brian Herbert", "Frank Herbert"}, withCover: true,
	})
	messiahID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Dune Messiah", dirName: "Dune Messiah", createdAt: "2026-01-02T00:00:00Z",
		authors: []string{"Frank Herbert"},
	})
	childrenID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Children of Dune", dirName: "Children of Dune", createdAt: "2026-01-01T00:00:00Z",
		authors: []string{"Frank Herbert"},
	})

	// First page: newest two, total counts all books.
	first, err := manager.ListBooks(LibraryPageParams{PageParams: database.PageParams{Limit: 2, Offset: 0}})
	if err != nil {
		t.Fatalf("ListBooks page 1: %v", err)
	}
	if first.Total != 3 {
		t.Fatalf("page1 total = %d, want 3", first.Total)
	}
	if len(first.Items) != 2 || first.Items[0].ID != duneID || first.Items[1].ID != messiahID {
		t.Fatalf("page1 items = %+v, want [Dune Dune Messiah]", first.Items)
	}

	dune := first.Items[0]
	if dune.Title != "Dune" || strings.Join(dune.Authors, ", ") != "Brian Herbert, Frank Herbert" {
		t.Fatalf("dune = %+v, want title/authors in position order", dune)
	}
	if !dune.Bookmarked {
		t.Fatal("dune.Bookmarked = false, want true")
	}
	if dune.Rating == nil || *dune.Rating != 4.5 {
		t.Fatalf("dune.Rating = %v, want 4.5", dune.Rating)
	}
	if dune.CoverURL == nil || !strings.HasPrefix(*dune.CoverURL, fmt.Sprintf("/library-covers/%d?v=", duneID)) {
		t.Fatalf("dune.CoverURL = %v, want /library-covers/%d?v=...", dune.CoverURL, duneID)
	}

	messiah := first.Items[1]
	if messiah.Rating != nil {
		t.Fatalf("messiah.Rating = %v, want nil", messiah.Rating)
	}
	if messiah.Bookmarked {
		t.Fatal("messiah.Bookmarked = true, want false")
	}
	if messiah.CoverURL != nil {
		t.Fatalf("messiah.CoverURL = %q, want nil (no cover.jpg)", *messiah.CoverURL)
	}

	// Second page: oldest book, no overlap with page 1.
	second, err := manager.ListBooks(LibraryPageParams{PageParams: database.PageParams{Limit: 2, Offset: 2}})
	if err != nil {
		t.Fatalf("ListBooks page 2: %v", err)
	}
	if second.Total != 3 || len(second.Items) != 1 || second.Items[0].ID != childrenID {
		t.Fatalf("page2 = %+v, want [Children of Dune] with total 3", second)
	}

	// Zero limit falls back to the default page size.
	all, err := manager.ListBooks(LibraryPageParams{})
	if err != nil {
		t.Fatalf("ListBooks defaults: %v", err)
	}
	if len(all.Items) != 3 || all.Total != 3 {
		t.Fatalf("defaults page = %+v, want all 3 books", all)
	}
}

func TestCoverFile(t *testing.T) {
	setupIsolatedConfig(t)

	if _, _, err := NewManager().CoverFile(1); !errors.Is(err, ErrNoLibrary) {
		t.Fatalf("CoverFile without library error = %v, want ErrNoLibrary", err)
	}

	libraryPath := filepath.Join(t.TempDir(), "library")
	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	defer func() { _ = manager.Disconnect() }()

	conn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	folderAuthorID := seedAuthor(t, conn, "Frank Herbert", "Frank Herbert")
	authorIDs := map[string]int64{"Frank Herbert": folderAuthorID}
	withCoverID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Dune", dirName: "Dune", createdAt: "2026-01-03T00:00:00Z",
		authors: []string{"Frank Herbert"}, withCover: true,
	})
	withoutCoverID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Dune Messiah", dirName: "Dune Messiah", createdAt: "2026-01-02T00:00:00Z",
		authors: []string{"Frank Herbert"},
	})

	path, info, err := manager.CoverFile(withCoverID)
	if err != nil {
		t.Fatalf("CoverFile(with cover): %v", err)
	}
	wantPath := filepath.Join(libraryPath, "Frank Herbert", "Dune", "cover.jpg")
	if path != wantPath {
		t.Fatalf("CoverFile path = %q, want %q", path, wantPath)
	}
	if info == nil || info.IsDir() {
		t.Fatalf("CoverFile info = %v, want a regular file", info)
	}

	if _, _, err := manager.CoverFile(withoutCoverID); !errors.Is(err, ErrCoverNotFound) {
		t.Fatalf("CoverFile(without cover) error = %v, want ErrCoverNotFound", err)
	}
	if _, _, err := manager.CoverFile(999999); !errors.Is(err, ErrCoverNotFound) {
		t.Fatalf("CoverFile(unknown id) error = %v, want ErrCoverNotFound", err)
	}
}

func TestGetBookDetails(t *testing.T) {
	setupIsolatedConfig(t)

	if _, err := NewManager().GetBookDetails(1); !errors.Is(err, ErrNoLibrary) {
		t.Fatalf("GetBookDetails without library error = %v, want ErrNoLibrary", err)
	}

	libraryPath := filepath.Join(t.TempDir(), "library")
	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	defer func() { _ = manager.Disconnect() }()

	conn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	folderAuthorID := seedAuthor(t, conn, "Frank Herbert", "Frank Herbert")
	coAuthorID := seedAuthor(t, conn, "Brian Herbert", "Brian Herbert")
	publisherID := seedPublisher(t, conn, "Ace Books")
	seriesID := seedSeries(t, conn, "Dune")
	authorIDs := map[string]int64{"Frank Herbert": folderAuthorID, "Brian Herbert": coAuthorID}
	bookID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Dune", dirName: "Dune", createdAt: "2026-01-03T00:00:00Z",
		rating:     sql.NullFloat64{Float64: 4.5, Valid: true},
		bookmarked: 1,
		authors:    []string{"Brian Herbert", "Frank Herbert"},
		withCover:  true,

		description:    sql.NullString{String: "On the desert planet Arrakis.", Valid: true},
		publisherID:    sql.NullInt64{Int64: publisherID, Valid: true},
		publishedDate:  sql.NullString{String: "1965", Valid: true},
		seriesID:       sql.NullInt64{Int64: seriesID, Valid: true},
		seriesPosition: sql.NullString{String: "1", Valid: true},
		tags:           []string{"Space Opera", "Science Fiction"},
		identifiers: []seedIdentifier{
			{scheme: "calibre", value: "11111111-2222-3333-4444-555555555555"},
			{scheme: "isbn", value: "9780441172719"},
		},
		files: []seedFile{
			{format: "MOBI", fileName: "Dune.mobi", size: 2400000},
			{format: "EPUB", fileName: "Dune.epub", size: 1800000},
		},
		languages: []string{"en", "de"},
	})

	details, err := manager.GetBookDetails(bookID)
	if err != nil {
		t.Fatalf("GetBookDetails: %v", err)
	}
	if details.ID != bookID || details.Title != "Dune" {
		t.Fatalf("details = %+v, want Dune", details)
	}
	if details.Description == nil || *details.Description != "On the desert planet Arrakis." {
		t.Fatalf("Description = %v, want set", details.Description)
	}
	if details.Publisher == nil || details.Publisher.ID != publisherID || details.Publisher.Name != "Ace Books" {
		t.Fatalf("Publisher = %+v, want Ace Books", details.Publisher)
	}
	if details.Series == nil || details.Series.ID != seriesID || details.Series.Name != "Dune" {
		t.Fatalf("Series = %+v, want Dune", details.Series)
	}
	if details.SeriesPosition == nil || *details.SeriesPosition != "1" {
		t.Fatalf("SeriesPosition = %v, want 1", details.SeriesPosition)
	}
	if details.PublishedDate == nil || *details.PublishedDate != "1965" {
		t.Fatalf("PublishedDate = %v, want 1965", details.PublishedDate)
	}
	if len(details.Authors) != 2 || details.Authors[0].Name != "Brian Herbert" || details.Authors[0].ID != coAuthorID ||
		details.Authors[1].Name != "Frank Herbert" || details.Authors[1].ID != folderAuthorID {
		t.Fatalf("Authors = %+v, want position order with IDs", details.Authors)
	}
	if len(details.Tags) != 2 || details.Tags[0].Name != "Science Fiction" || details.Tags[1].Name != "Space Opera" {
		t.Fatalf("Tags = %+v, want name order", details.Tags)
	}
	if len(details.Identifiers) != 2 || details.Identifiers[0].Scheme != "calibre" || details.Identifiers[0].ID == 0 ||
		details.Identifiers[1].Scheme != "isbn" || details.Identifiers[1].Value != "9780441172719" {
		t.Fatalf("Identifiers = %+v, want insertion order with IDs", details.Identifiers)
	}
	if len(details.Files) != 2 || details.Files[0].Format != "EPUB" || details.Files[0].ID == 0 ||
		details.Files[0].FileName != "Dune.epub" || details.Files[0].Size != 1800000 ||
		details.Files[1].Format != "MOBI" || details.Files[1].Size != 2400000 {
		t.Fatalf("Files = %+v, want format order", details.Files)
	}
	if len(details.Languages) != 2 || details.Languages[0] != "en" || details.Languages[1] != "de" {
		t.Fatalf("Languages = %v, want position order", details.Languages)
	}
	if details.Rating == nil || *details.Rating != 4.5 || !details.Bookmarked {
		t.Fatalf("Rating/Bookmarked = %v/%v, want 4.5/true", details.Rating, details.Bookmarked)
	}
	if details.CoverURL == nil || !strings.HasPrefix(*details.CoverURL, fmt.Sprintf("/library-covers/%d?v=", bookID)) {
		t.Fatalf("CoverURL = %v, want /library-covers/%d?v=...", details.CoverURL, bookID)
	}
	if details.CreatedAt != "2026-01-03T00:00:00Z" {
		t.Fatalf("CreatedAt = %q, want seeded value", details.CreatedAt)
	}

	plainID := seedBook(t, conn, libraryPath, folderAuthorID, authorIDs, seedBookSpec{
		title: "Dune Messiah", dirName: "Dune Messiah", createdAt: "2026-01-02T00:00:00Z",
		authors: []string{"Frank Herbert"},
	})
	plain, err := manager.GetBookDetails(plainID)
	if err != nil {
		t.Fatalf("GetBookDetails plain: %v", err)
	}
	if plain.Description != nil || plain.Publisher != nil || plain.Series != nil || plain.SeriesPosition != nil ||
		plain.PublishedDate != nil || plain.Rating != nil || plain.CoverURL != nil {
		t.Fatalf("plain nullable fields = %+v, want all nil", plain)
	}
	if len(plain.Authors) != 1 || plain.Authors[0].Name != "Frank Herbert" {
		t.Fatalf("plain.Authors = %+v, want the single seeded author", plain.Authors)
	}
	for name, slice := range map[string]int{
		"Tags": len(plain.Tags), "Identifiers": len(plain.Identifiers),
		"Files": len(plain.Files), "Languages": len(plain.Languages),
	} {
		if slice != 0 {
			t.Fatalf("plain.%s length = %d, want 0", name, slice)
		}
	}
	if plain.Tags == nil || plain.Identifiers == nil || plain.Files == nil || plain.Languages == nil {
		t.Fatalf("plain slices = %+v, want non-nil empty slices", plain)
	}

	if _, err := manager.GetBookDetails(999999); !errors.Is(err, ErrBookNotFound) {
		t.Fatalf("GetBookDetails(unknown id) error = %v, want ErrBookNotFound", err)
	}
}

func TestListBooksFilterAndSort(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := filepath.Join(t.TempDir(), "library")

	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	defer func() { _ = manager.Disconnect() }()

	conn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	frankID := seedAuthor(t, conn, "Frank Herbert", "Frank Herbert")
	authorIDs := map[string]int64{
		"Frank Herbert": frankID,
		"Brian Herbert": seedAuthor(t, conn, "Brian Herbert", "Brian Herbert"),
		"Isaac Asimov":  seedAuthor(t, conn, "Isaac Asimov", "Isaac Asimov"),
	}
	seedBook(t, conn, libraryPath, frankID, authorIDs, seedBookSpec{
		title: "Dune", dirName: "Dune", createdAt: "2026-01-03T00:00:00Z",
		rating:  sql.NullFloat64{Float64: 4.5, Valid: true},
		authors: []string{"Brian Herbert", "Frank Herbert"},
	})
	seedBook(t, conn, libraryPath, frankID, authorIDs, seedBookSpec{
		title: "Dune Messiah", dirName: "Dune Messiah", createdAt: "2026-01-02T00:00:00Z",
		authors: []string{"Frank Herbert"},
	})
	seedBook(t, conn, libraryPath, frankID, authorIDs, seedBookSpec{
		title: "Children of Dune", dirName: "Children of Dune", createdAt: "2026-01-01T00:00:00Z",
		rating:  sql.NullFloat64{Float64: 5.0, Valid: true},
		authors: []string{"Frank Herbert"},
	})
	seedBook(t, conn, libraryPath, authorIDs["Isaac Asimov"], authorIDs, seedBookSpec{
		title: "Foundation", dirName: "Foundation", createdAt: "2026-01-04T00:00:00Z",
		rating:  sql.NullFloat64{Float64: 4.0, Valid: true},
		authors: []string{"Isaac Asimov"},
	})

	assertTitles := func(params LibraryPageParams, want []string, wantTotal int64) {
		t.Helper()
		page, err := manager.ListBooks(params)
		if err != nil {
			t.Fatalf("ListBooks(%+v): %v", params, err)
		}
		got := make([]string, len(page.Items))
		for i, item := range page.Items {
			got[i] = item.Title
		}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("ListBooks(%+v) titles = %v, want %v", params, got, want)
		}
		if page.Total != wantTotal {
			t.Fatalf("ListBooks(%+v) total = %d, want %d", params, page.Total, wantTotal)
		}
	}

	// Filter by title substring (case-insensitive, trimmed), recent order.
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Query: "  DUNE "}},
		[]string{"Dune", "Dune Messiah", "Children of Dune"}, 3)
	// Filter by co-author name (not the folder author).
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Query: "brian"}}, []string{"Dune"}, 1)
	// Filter by author name, uppercase query.
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Query: "ASIMOV"}}, []string{"Foundation"}, 1)
	// "%" is a literal character in substring search, not a wildcard.
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Query: "%"}}, nil, 0)

	// Sorting.
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Sort: "title"}},
		[]string{"Children of Dune", "Dune", "Dune Messiah", "Foundation"}, 4)
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Sort: "author"}},
		[]string{"Dune", "Dune Messiah", "Children of Dune", "Foundation"}, 4)
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Sort: "rating"}},
		[]string{"Children of Dune", "Dune", "Foundation", "Dune Messiah"}, 4)
	// Unknown sort falls back to recent.
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Sort: "bogus"}},
		[]string{"Foundation", "Dune", "Dune Messiah", "Children of Dune"}, 4)

	// Pagination within a filtered, sorted set.
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Query: "dune", Sort: "title", Limit: 2, Offset: 0}},
		[]string{"Children of Dune", "Dune"}, 3)
	assertTitles(LibraryPageParams{PageParams: database.PageParams{Query: "dune", Sort: "title", Limit: 2, Offset: 2}},
		[]string{"Dune Messiah"}, 3)
}
