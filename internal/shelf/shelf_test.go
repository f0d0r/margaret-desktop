package shelf

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/config"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

func openTestLibrary(t *testing.T) (*library.Manager, *Manager) {
	t.Helper()
	t.Setenv(config.DirEnv, t.TempDir())

	libraryManager := library.NewManager()
	if err := libraryManager.OpenLibrary(filepath.Join(t.TempDir(), "library")); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	t.Cleanup(func() { _ = libraryManager.Disconnect() })

	return libraryManager, NewManager(libraryManager)
}

func TestListShelvesNoLibraryReturnsError(t *testing.T) {
	t.Setenv(config.DirEnv, t.TempDir())

	manager := NewManager(library.NewManager())
	if _, err := manager.ListShelves(); !errors.Is(err, library.ErrNoLibrary) {
		t.Fatalf("ListShelves error = %v, want ErrNoLibrary", err)
	}
}

func TestListShelvesEmptyLibrary(t *testing.T) {
	_, manager := openTestLibrary(t)

	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if shelves == nil {
		t.Fatal("shelves is nil, want empty (non-null) slice")
	}
	if len(shelves) != 0 {
		t.Fatalf("len(shelves) = %d, want 0", len(shelves))
	}
}

func TestListShelvesMappingAndOrder(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)

	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	_, err = conn.Exec(
		`INSERT INTO shelves (name, kind, built_in, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?), (?, ?, ?, ?, ?), (?, ?, ?, ?, ?)`,
		"Zeta", "manual", 0, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
		"alpha", "smart", 1, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
		"Beta", "manual", 0, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert shelves: %v", err)
	}

	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	want := []Shelf{
		{ID: shelves[0].ID, Name: "alpha", Kind: "smart", BuiltIn: true},
		{ID: shelves[1].ID, Name: "Beta", Kind: "manual", BuiltIn: false},
		{ID: shelves[2].ID, Name: "Zeta", Kind: "manual", BuiltIn: false},
	}
	if len(shelves) != len(want) {
		t.Fatalf("len(shelves) = %d, want %d", len(shelves), len(want))
	}
	for i := range want {
		if shelves[i] != want[i] {
			t.Fatalf("shelves[%d] = %+v, want %+v", i, shelves[i], want[i])
		}
	}
}

func TestCreateShelfManual(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)

	created, err := manager.CreateShelf(CreateShelfInput{
		Name: "  Sci-Fi to read  ",
		Kind: KindManual,
		Rules: []ShelfRule{
			{Field: "title", Operator: "contains", Value: "Dune"},
		},
	})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}
	if created.ID == 0 || created.Name != "Sci-Fi to read" || created.Kind != KindManual || created.BuiltIn {
		t.Fatalf("created = %+v, want trimmed manual shelf with builtIn false", created)
	}

	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if len(shelves) != 1 || shelves[0] != created {
		t.Fatalf("shelves = %+v, want [%+v]", shelves, created)
	}

	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	var ruleCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM shelf_rules WHERE shelf_id = ?`, created.ID).Scan(&ruleCount); err != nil {
		t.Fatalf("count shelf_rules: %v", err)
	}
	if ruleCount != 0 {
		t.Fatalf("manual shelf rule count = %d, want 0", ruleCount)
	}
}

func TestCreateShelfValidation(t *testing.T) {
	_, manager := openTestLibrary(t)

	tests := []struct {
		name  string
		input CreateShelfInput
		want  error
	}{
		{name: "empty name", input: CreateShelfInput{Name: "   ", Kind: KindManual}, want: ErrNameRequired},
		{name: "name too long", input: CreateShelfInput{Name: strings.Repeat("a", 61), Kind: KindManual}, want: ErrNameTooLong},
		{name: "invalid kind", input: CreateShelfInput{Name: "Shelf", Kind: "other"}, want: ErrKindInvalid},
		{name: "smart without rules", input: CreateShelfInput{Name: "Shelf", Kind: KindSmart}, want: ErrRulesRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := manager.CreateShelf(tt.input); !errors.Is(err, tt.want) {
				t.Fatalf("CreateShelf error = %v, want %v", err, tt.want)
			}
		})
	}

	invalidRules := []ShelfRule{
		{Field: "unknown", Operator: "is", Value: "x"},
		{Field: "status", Operator: "contains", Value: "finished"},
		{Field: "status", Operator: "is", Value: "reading"},
		{Field: "author", Operator: "at-least", Value: "Asimov"},
		{Field: "format", Operator: "contains", Value: "EPUB"},
		{Field: "rating", Operator: "at-least", Value: "high"},
		{Field: "rating", Operator: "at-least", Value: "6"},
		{Field: "added", Operator: "within", Value: "0"},
		{Field: "title", Operator: "is", Value: "Dune"},
		{Field: "bookmarked", Operator: "is", Value: "yes"},
		{Field: "title", Operator: "contains", Value: "   "},
	}
	for _, rule := range invalidRules {
		t.Run("invalid rule "+rule.Field+" "+rule.Operator+" "+rule.Value, func(t *testing.T) {
			input := CreateShelfInput{
				Name:  "Smart",
				Kind:  KindSmart,
				Rules: []ShelfRule{rule},
			}
			if _, err := manager.CreateShelf(input); !errors.Is(err, ErrRuleInvalid) {
				t.Fatalf("CreateShelf error = %v, want ErrRuleInvalid", err)
			}
		})
	}
}

func TestCreateShelfDuplicateName(t *testing.T) {
	_, manager := openTestLibrary(t)

	if _, err := manager.CreateShelf(CreateShelfInput{Name: "Könyvek", Kind: KindManual}); err != nil {
		t.Fatalf("CreateShelf first: %v", err)
	}
	if _, err := manager.CreateShelf(CreateShelfInput{Name: "  KÖNYVEK ", Kind: KindManual}); !errors.Is(err, ErrNameDuplicate) {
		t.Fatalf("CreateShelf duplicate error = %v, want ErrNameDuplicate", err)
	}

	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if len(shelves) != 1 {
		t.Fatalf("len(shelves) = %d, want 1", len(shelves))
	}
}

func TestCreateShelfSmartStoresRules(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)

	created, err := manager.CreateShelf(CreateShelfInput{
		Name: "Foundation",
		Kind: KindSmart,
		Rules: []ShelfRule{
			{Field: "series", Operator: "contains", Value: " Foundation "},
			{Field: "rating", Operator: "at-least", Value: "4"},
		},
	})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}
	if created.ID == 0 || created.Name != "Foundation" || created.Kind != KindSmart || created.BuiltIn {
		t.Fatalf("created = %+v, want smart shelf with builtIn false", created)
	}

	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	rows, err := conn.Query(
		`SELECT position, field, operator, value
		 FROM shelf_rules WHERE shelf_id = ? ORDER BY position`, created.ID,
	)
	if err != nil {
		t.Fatalf("query shelf_rules: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var positions []int64
	var rules []ShelfRule
	for rows.Next() {
		var position int64
		var rule ShelfRule
		if err := rows.Scan(&position, &rule.Field, &rule.Operator, &rule.Value); err != nil {
			t.Fatalf("scan shelf_rules: %v", err)
		}
		positions = append(positions, position)
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate shelf_rules: %v", err)
	}

	wantRules := []ShelfRule{
		{Field: "series", Operator: "contains", Value: "Foundation"},
		{Field: "rating", Operator: "at-least", Value: "4"},
	}
	if len(rules) != len(wantRules) {
		t.Fatalf("rules = %+v, want %+v", rules, wantRules)
	}
	for i := range wantRules {
		if rules[i] != wantRules[i] || positions[i] != int64(i) {
			t.Fatalf("rule[%d] = %+v position %d, want %+v position %d", i, rules[i], positions[i], wantRules[i], i)
		}
	}
}

func seedShelfTestBook(t *testing.T, libraryManager *library.Manager) int64 {
	t.Helper()
	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	res, err := conn.Exec(
		`INSERT INTO authors (name, dir_name, dir_key, created_at, updated_at)
		 VALUES ('Frank Herbert', 'Frank Herbert', 'Frank Herbert', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
	)
	if err != nil {
		t.Fatalf("insert author: %v", err)
	}
	authorID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("author id: %v", err)
	}
	res, err = conn.Exec(
		`INSERT INTO books (title, folder_author_id, dir_name, dir_key, created_at, updated_at)
		 VALUES ('Dune', ?, 'Dune', 'Dune', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		authorID,
	)
	if err != nil {
		t.Fatalf("insert book: %v", err)
	}
	bookID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book id: %v", err)
	}
	return bookID
}

func TestListShelvesBookCount(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)
	manual, err := manager.CreateShelf(CreateShelfInput{Name: "Manual", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}
	bookID := seedShelfTestBook(t, libraryManager)

	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if _, err := conn.Exec(
		`INSERT INTO shelf_books (shelf_id, book_id, added_at) VALUES (?, ?, ?)`,
		manual.ID, bookID, "2026-01-01T00:00:00Z",
	); err != nil {
		t.Fatalf("insert shelf_books: %v", err)
	}

	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if len(shelves) != 1 || shelves[0].BookCount != 1 {
		t.Fatalf("shelves = %+v, want one shelf with BookCount 1", shelves)
	}
}

func TestGetShelf(t *testing.T) {
	_, manager := openTestLibrary(t)

	smart, err := manager.CreateShelf(CreateShelfInput{
		Name: "Smart",
		Kind: KindSmart,
		Rules: []ShelfRule{
			{Field: "series", Operator: "contains", Value: "Foundation"},
			{Field: "rating", Operator: "at-least", Value: "4"},
		},
	})
	if err != nil {
		t.Fatalf("CreateShelf smart: %v", err)
	}
	details, err := manager.GetShelf(smart.ID)
	if err != nil {
		t.Fatalf("GetShelf smart: %v", err)
	}
	if details.ID != smart.ID || details.Name != "Smart" || details.Kind != KindSmart || details.BuiltIn {
		t.Fatalf("details = %+v, want smart shelf", details)
	}
	wantRules := []ShelfRule{
		{Field: "series", Operator: "contains", Value: "Foundation"},
		{Field: "rating", Operator: "at-least", Value: "4"},
	}
	if len(details.Rules) != len(wantRules) {
		t.Fatalf("rules = %+v, want %+v", details.Rules, wantRules)
	}
	for i := range wantRules {
		if details.Rules[i] != wantRules[i] {
			t.Fatalf("rule[%d] = %+v, want %+v", i, details.Rules[i], wantRules[i])
		}
	}

	manual, err := manager.CreateShelf(CreateShelfInput{Name: "Manual", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf manual: %v", err)
	}
	manualDetails, err := manager.GetShelf(manual.ID)
	if err != nil {
		t.Fatalf("GetShelf manual: %v", err)
	}
	if manualDetails.Rules == nil || len(manualDetails.Rules) != 0 {
		t.Fatalf("manual rules = %+v, want empty non-nil slice", manualDetails.Rules)
	}

	if _, err := manager.GetShelf(999999); !errors.Is(err, ErrShelfNotFound) {
		t.Fatalf("GetShelf unknown error = %v, want ErrShelfNotFound", err)
	}
}

func TestUpdateShelfManual(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)
	created, err := manager.CreateShelf(CreateShelfInput{Name: "Old", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}
	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if _, err := conn.Exec(
		`UPDATE shelves SET updated_at = ? WHERE id = ?`, "2000-01-01T00:00:00Z", created.ID,
	); err != nil {
		t.Fatalf("seed updated_at: %v", err)
	}

	updated, err := manager.UpdateShelf(UpdateShelfInput{
		ID:   created.ID,
		Name: "  New name  ",
		Rules: []ShelfRule{
			{Field: "title", Operator: "contains", Value: "ignored"},
		},
	})
	if err != nil {
		t.Fatalf("UpdateShelf: %v", err)
	}
	if updated.ID != created.ID || updated.Name != "New name" || updated.Kind != KindManual || updated.BuiltIn {
		t.Fatalf("updated = %+v, want renamed manual shelf", updated)
	}

	details, err := manager.GetShelf(created.ID)
	if err != nil {
		t.Fatalf("GetShelf: %v", err)
	}
	if details.Name != "New name" || len(details.Rules) != 0 {
		t.Fatalf("details = %+v, want renamed manual shelf without rules", details)
	}
	var updatedAt string
	if err := conn.QueryRow(`SELECT updated_at FROM shelves WHERE id = ?`, created.ID).Scan(&updatedAt); err != nil {
		t.Fatalf("read updated_at: %v", err)
	}
	if updatedAt == "2000-01-01T00:00:00Z" {
		t.Fatal("updated_at was not changed")
	}
}

func TestUpdateShelfSmartReplacesRules(t *testing.T) {
	_, manager := openTestLibrary(t)
	created, err := manager.CreateShelf(CreateShelfInput{
		Name: "Smart",
		Kind: KindSmart,
		Rules: []ShelfRule{
			{Field: "series", Operator: "contains", Value: "Foundation"},
			{Field: "rating", Operator: "at-least", Value: "4"},
		},
	})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}

	updated, err := manager.UpdateShelf(UpdateShelfInput{
		ID:   created.ID,
		Name: "Renamed smart",
		Rules: []ShelfRule{
			{Field: "title", Operator: "contains", Value: "Dune"},
		},
	})
	if err != nil {
		t.Fatalf("UpdateShelf: %v", err)
	}
	if updated.Name != "Renamed smart" || updated.Kind != KindSmart {
		t.Fatalf("updated = %+v", updated)
	}

	details, err := manager.GetShelf(created.ID)
	if err != nil {
		t.Fatalf("GetShelf: %v", err)
	}
	wantRules := []ShelfRule{{Field: "title", Operator: "contains", Value: "Dune"}}
	if len(details.Rules) != 1 || details.Rules[0] != wantRules[0] {
		t.Fatalf("rules = %+v, want %+v", details.Rules, wantRules)
	}
}

func TestUpdateShelfValidation(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)
	shelf, err := manager.CreateShelf(CreateShelfInput{Name: "First", Kind: KindSmart, Rules: []ShelfRule{
		{Field: "title", Operator: "contains", Value: "Dune"},
	}})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}
	if _, err := manager.CreateShelf(CreateShelfInput{Name: "Second", Kind: KindManual}); err != nil {
		t.Fatalf("CreateShelf second: %v", err)
	}

	tests := []struct {
		name  string
		input UpdateShelfInput
		want  error
	}{
		{
			name:  "empty name",
			input: UpdateShelfInput{ID: shelf.ID, Name: "  ", Rules: shelfRules(shelf.ID, manager, t)},
			want:  ErrNameRequired,
		},
		{
			name:  "name too long",
			input: UpdateShelfInput{ID: shelf.ID, Name: strings.Repeat("a", 61), Rules: shelfRules(shelf.ID, manager, t)},
			want:  ErrNameTooLong,
		},
		{
			name:  "duplicate other shelf",
			input: UpdateShelfInput{ID: shelf.ID, Name: "second", Rules: shelfRules(shelf.ID, manager, t)},
			want:  ErrNameDuplicate,
		},
		{
			name:  "smart without rules",
			input: UpdateShelfInput{ID: shelf.ID, Name: "Renamed"},
			want:  ErrRulesRequired,
		},
		{
			name:  "invalid rule",
			input: UpdateShelfInput{ID: shelf.ID, Name: "Renamed", Rules: []ShelfRule{{Field: "rating", Operator: "at-least", Value: "9"}}},
			want:  ErrRuleInvalid,
		},
		{
			name:  "unknown shelf",
			input: UpdateShelfInput{ID: 999999, Name: "Missing", Rules: []ShelfRule{{Field: "title", Operator: "contains", Value: "Dune"}}},
			want:  ErrShelfNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := manager.UpdateShelf(tt.input); !errors.Is(err, tt.want) {
				t.Fatalf("UpdateShelf error = %v, want %v", err, tt.want)
			}
		})
	}

	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if _, err := conn.Exec(`UPDATE shelves SET built_in = 1 WHERE id = ?`, shelf.ID); err != nil {
		t.Fatalf("mark built-in: %v", err)
	}
	if _, err := manager.UpdateShelf(UpdateShelfInput{
		ID:    shelf.ID,
		Name:  "Changed",
		Rules: []ShelfRule{{Field: "title", Operator: "contains", Value: "Dune"}},
	}); !errors.Is(err, ErrShelfBuiltIn) {
		t.Fatalf("UpdateShelf built-in error = %v, want ErrShelfBuiltIn", err)
	}
}

func shelfRules(shelfID int64, manager *Manager, t *testing.T) []ShelfRule {
	t.Helper()
	details, err := manager.GetShelf(shelfID)
	if err != nil {
		t.Fatalf("GetShelf: %v", err)
	}
	return details.Rules
}

func TestUpdateShelfDuplicateExcludesSelf(t *testing.T) {
	_, manager := openTestLibrary(t)
	created, err := manager.CreateShelf(CreateShelfInput{Name: "Same", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf: %v", err)
	}
	if _, err := manager.UpdateShelf(UpdateShelfInput{ID: created.ID, Name: "  SAME  "}); err != nil {
		t.Fatalf("UpdateShelf same name: %v", err)
	}
}

func TestDeleteShelves(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)
	manual, err := manager.CreateShelf(CreateShelfInput{Name: "Manual", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf manual: %v", err)
	}
	smart, err := manager.CreateShelf(CreateShelfInput{
		Name: "Smart",
		Kind: KindSmart,
		Rules: []ShelfRule{
			{Field: "title", Operator: "contains", Value: "Dune"},
		},
	})
	if err != nil {
		t.Fatalf("CreateShelf smart: %v", err)
	}
	bookID := seedShelfTestBook(t, libraryManager)

	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if _, err := conn.Exec(
		`INSERT INTO shelf_books (shelf_id, book_id, added_at) VALUES (?, ?, ?)`,
		manual.ID, bookID, "2026-01-01T00:00:00Z",
	); err != nil {
		t.Fatalf("insert shelf_books: %v", err)
	}

	if err := manager.DeleteShelves([]int64{manual.ID, smart.ID, manual.ID}); err != nil {
		t.Fatalf("DeleteShelves: %v", err)
	}

	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if len(shelves) != 0 {
		t.Fatalf("shelves = %+v, want empty", shelves)
	}

	var shelfRuleCount, shelfBookCount, bookCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM shelf_rules`).Scan(&shelfRuleCount); err != nil {
		t.Fatalf("count shelf_rules: %v", err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM shelf_books`).Scan(&shelfBookCount); err != nil {
		t.Fatalf("count shelf_books: %v", err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM books`).Scan(&bookCount); err != nil {
		t.Fatalf("count books: %v", err)
	}
	if shelfRuleCount != 0 || shelfBookCount != 0 {
		t.Fatalf("related rows remain: rules=%d books=%d", shelfRuleCount, shelfBookCount)
	}
	if bookCount != 1 {
		t.Fatalf("books count = %d, want 1", bookCount)
	}
}

func TestDeleteShelvesRejectsBuiltInAndRollsBack(t *testing.T) {
	libraryManager, manager := openTestLibrary(t)
	userShelf, err := manager.CreateShelf(CreateShelfInput{Name: "User", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf user: %v", err)
	}
	builtInShelf, err := manager.CreateShelf(CreateShelfInput{Name: "Built-in", Kind: KindManual})
	if err != nil {
		t.Fatalf("CreateShelf built-in: %v", err)
	}
	conn, _, err := libraryManager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if _, err := conn.Exec(`UPDATE shelves SET built_in = 1 WHERE id = ?`, builtInShelf.ID); err != nil {
		t.Fatalf("mark built-in: %v", err)
	}

	if err := manager.DeleteShelves([]int64{userShelf.ID, builtInShelf.ID}); !errors.Is(err, ErrShelfBuiltIn) {
		t.Fatalf("DeleteShelves built-in error = %v, want ErrShelfBuiltIn", err)
	}
	shelves, err := manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if len(shelves) != 2 {
		t.Fatalf("shelves = %+v, want rollback preserving both shelves", shelves)
	}

	if err := manager.DeleteShelves([]int64{userShelf.ID, 999999}); !errors.Is(err, ErrShelfNotFound) {
		t.Fatalf("DeleteShelves unknown error = %v, want ErrShelfNotFound", err)
	}
	shelves, err = manager.ListShelves()
	if err != nil {
		t.Fatalf("ListShelves: %v", err)
	}
	if len(shelves) != 2 {
		t.Fatalf("shelves = %+v, want rollback after unknown id", shelves)
	}
}
