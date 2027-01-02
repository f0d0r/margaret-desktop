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
