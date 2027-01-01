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

func seedBook(t *testing.T, conn *sql.DB, libraryPath string, folderAuthorID int64, authorIDsByName map[string]int64, spec seedBookSpec) int64 {
	t.Helper()
	res, err := conn.Exec(
		`INSERT INTO books (title, folder_author_id, dir_name, dir_key, rating, bookmarked, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		spec.title, folderAuthorID, spec.dirName, spec.dirName, spec.rating, spec.bookmarked,
		spec.createdAt, spec.createdAt,
	)
	if err != nil {
		t.Fatalf("insert book %q: %v", spec.title, err)
	}
	bookID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book last insert id: %v", err)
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

	if _, err := NewManager().ListBooks(database.PageParams{}); !errors.Is(err, ErrNoLibrary) {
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

	page, err := manager.ListBooks(database.PageParams{})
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
	first, err := manager.ListBooks(database.PageParams{Limit: 2, Offset: 0})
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
	if dune.Title != "Dune" || dune.Authors != "Brian Herbert, Frank Herbert" {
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
	second, err := manager.ListBooks(database.PageParams{Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("ListBooks page 2: %v", err)
	}
	if second.Total != 3 || len(second.Items) != 1 || second.Items[0].ID != childrenID {
		t.Fatalf("page2 = %+v, want [Children of Dune] with total 3", second)
	}

	// Zero limit falls back to the default page size.
	all, err := manager.ListBooks(database.PageParams{})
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

	assertTitles := func(params database.PageParams, want []string, wantTotal int64) {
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
	assertTitles(database.PageParams{Query: "  DUNE "},
		[]string{"Dune", "Dune Messiah", "Children of Dune"}, 3)
	// Filter by co-author name (not the folder author).
	assertTitles(database.PageParams{Query: "brian"}, []string{"Dune"}, 1)
	// Filter by author name, uppercase query.
	assertTitles(database.PageParams{Query: "ASIMOV"}, []string{"Foundation"}, 1)
	// "%" is a literal character in substring search, not a wildcard.
	assertTitles(database.PageParams{Query: "%"}, nil, 0)

	// Sorting.
	assertTitles(database.PageParams{Sort: "title"},
		[]string{"Children of Dune", "Dune", "Dune Messiah", "Foundation"}, 4)
	assertTitles(database.PageParams{Sort: "author"},
		[]string{"Dune", "Dune Messiah", "Children of Dune", "Foundation"}, 4)
	assertTitles(database.PageParams{Sort: "rating"},
		[]string{"Children of Dune", "Dune", "Foundation", "Dune Messiah"}, 4)
	// Unknown sort falls back to recent.
	assertTitles(database.PageParams{Sort: "bogus"},
		[]string{"Foundation", "Dune", "Dune Messiah", "Children of Dune"}, 4)

	// Pagination within a filtered, sorted set.
	assertTitles(database.PageParams{Query: "dune", Sort: "title", Limit: 2, Offset: 0},
		[]string{"Children of Dune", "Dune"}, 3)
	assertTitles(database.PageParams{Query: "dune", Sort: "title", Limit: 2, Offset: 2},
		[]string{"Dune Messiah"}, 3)
}
