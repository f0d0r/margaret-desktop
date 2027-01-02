package shelf

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/f0d0r/margaret-desktop/internal/db"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

const (
	KindManual = "manual"
	KindSmart  = "smart"

	maxShelfNameLength = 60
)

var (
	ErrNameRequired  = errors.New("shelf name is required")
	ErrNameTooLong   = errors.New("shelf name is too long")
	ErrNameDuplicate = errors.New("shelf name already exists")
	ErrKindInvalid   = errors.New("unsupported shelf kind")
	ErrRulesRequired = errors.New("smart shelf requires at least one rule")
	ErrRuleInvalid   = errors.New("invalid shelf rule")
	ErrShelfNotFound = errors.New("shelf not found")
	ErrShelfBuiltIn  = errors.New("built-in shelf cannot be modified")
)

// Manager loads shelves from the active library database.
type Manager struct {
	library *library.Manager
}

// NewManager creates a shelf Manager backed by the given library manager.
func NewManager(libraryManager *library.Manager) *Manager {
	return &Manager{library: libraryManager}
}

// ListShelves returns shelves in the open library ordered by name.
func (m *Manager) ListShelves() ([]Shelf, error) {
	_, queries, err := m.library.Session()
	if err != nil {
		return nil, err
	}

	rows, err := queries.ListShelves(context.Background())
	if err != nil {
		return nil, fmt.Errorf("list shelves: %w", err)
	}

	shelves := make([]Shelf, 0, len(rows))
	for _, row := range rows {
		shelves = append(shelves, Shelf{
			ID:        row.ID,
			Name:      row.Name,
			Kind:      row.Kind,
			BuiltIn:   row.BuiltIn != 0,
			BookCount: row.BookCount,
		})
	}
	return shelves, nil
}

// GetShelf returns one shelf together with its rules.
func (m *Manager) GetShelf(id int64) (ShelfDetails, error) {
	_, queries, err := m.library.Session()
	if err != nil {
		return ShelfDetails{}, err
	}

	ctx := context.Background()
	row, err := queries.GetShelfByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ShelfDetails{}, ErrShelfNotFound
	}
	if err != nil {
		return ShelfDetails{}, fmt.Errorf("get shelf: %w", err)
	}

	ruleRows, err := queries.ListShelfRules(ctx, id)
	if err != nil {
		return ShelfDetails{}, fmt.Errorf("list shelf rules: %w", err)
	}

	rules := make([]ShelfRule, 0, len(ruleRows))
	for _, ruleRow := range ruleRows {
		rules = append(rules, ShelfRule{
			Field:    ruleRow.Field,
			Operator: ruleRow.Operator,
			Value:    ruleRow.Value,
		})
	}

	return ShelfDetails{
		ID:        row.ID,
		Name:      row.Name,
		Kind:      row.Kind,
		BuiltIn:   row.BuiltIn != 0,
		BookCount: row.BookCount,
		Rules:     rules,
	}, nil
}

// CreateShelf creates a manual or smart shelf together with its rules.
func (m *Manager) CreateShelf(input CreateShelfInput) (Shelf, error) {
	conn, queries, err := m.library.Session()
	if err != nil {
		return Shelf{}, err
	}

	input, err = normalizeCreateInput(input)
	if err != nil {
		return Shelf{}, err
	}

	ctx := context.Background()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return Shelf{}, fmt.Errorf("begin shelf transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txQueries := queries.WithTx(tx)

	if err := ensureUniqueShelfName(ctx, txQueries, input.Name, 0); err != nil {
		return Shelf{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	created, err := txQueries.CreateShelf(ctx, db.CreateShelfParams{
		Name:      input.Name,
		Kind:      input.Kind,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return Shelf{}, fmt.Errorf("create shelf: %w", err)
	}

	for position, rule := range input.Rules {
		if err := txQueries.AddShelfRule(ctx, db.AddShelfRuleParams{
			ShelfID:  created.ID,
			Position: int64(position),
			Field:    rule.Field,
			Operator: rule.Operator,
			Value:    rule.Value,
		}); err != nil {
			return Shelf{}, fmt.Errorf("add shelf rule: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Shelf{}, fmt.Errorf("commit shelf: %w", err)
	}

	return Shelf{
		ID:        created.ID,
		Name:      created.Name,
		Kind:      created.Kind,
		BuiltIn:   created.BuiltIn != 0,
		BookCount: 0,
	}, nil
}

// UpdateShelf updates a shelf's name and replaces its rules.
func (m *Manager) UpdateShelf(input UpdateShelfInput) (Shelf, error) {
	conn, queries, err := m.library.Session()
	if err != nil {
		return Shelf{}, err
	}

	name, err := normalizeName(input.Name)
	if err != nil {
		return Shelf{}, err
	}

	ctx := context.Background()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return Shelf{}, fmt.Errorf("begin shelf transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txQueries := queries.WithTx(tx)

	existing, err := txQueries.GetShelfByID(ctx, input.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return Shelf{}, ErrShelfNotFound
	}
	if err != nil {
		return Shelf{}, fmt.Errorf("get shelf for update: %w", err)
	}
	if existing.BuiltIn != 0 {
		return Shelf{}, ErrShelfBuiltIn
	}

	rules, err := normalizeRules(existing.Kind, input.Rules)
	if err != nil {
		return Shelf{}, err
	}

	if err := ensureUniqueShelfName(ctx, txQueries, name, input.ID); err != nil {
		return Shelf{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if err := txQueries.UpdateShelf(ctx, db.UpdateShelfParams{
		Name:      name,
		UpdatedAt: now,
		ID:        input.ID,
	}); err != nil {
		return Shelf{}, fmt.Errorf("update shelf: %w", err)
	}

	if err := txQueries.DeleteShelfRules(ctx, input.ID); err != nil {
		return Shelf{}, fmt.Errorf("delete shelf rules: %w", err)
	}
	for position, rule := range rules {
		if err := txQueries.AddShelfRule(ctx, db.AddShelfRuleParams{
			ShelfID:  input.ID,
			Position: int64(position),
			Field:    rule.Field,
			Operator: rule.Operator,
			Value:    rule.Value,
		}); err != nil {
			return Shelf{}, fmt.Errorf("add shelf rule: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Shelf{}, fmt.Errorf("commit shelf update: %w", err)
	}

	return Shelf{
		ID:        existing.ID,
		Name:      name,
		Kind:      existing.Kind,
		BuiltIn:   false,
		BookCount: existing.BookCount,
	}, nil
}

// DeleteShelves deletes the selected user shelves in one transaction.
func (m *Manager) DeleteShelves(ids []int64) error {
	conn, queries, err := m.library.Session()
	if err != nil {
		return err
	}

	unique := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return nil
	}

	ctx := context.Background()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin shelf transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txQueries := queries.WithTx(tx)

	for _, id := range unique {
		row, err := txQueries.GetShelfByID(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrShelfNotFound
		}
		if err != nil {
			return fmt.Errorf("get shelf for delete: %w", err)
		}
		if row.BuiltIn != 0 {
			return ErrShelfBuiltIn
		}
		if err := txQueries.DeleteShelf(ctx, id); err != nil {
			return fmt.Errorf("delete shelf: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit shelf delete: %w", err)
	}
	return nil
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ErrNameRequired
	}
	if utf8.RuneCountInString(name) > maxShelfNameLength {
		return "", ErrNameTooLong
	}
	return name, nil
}

func normalizeRules(kind string, rules []ShelfRule) ([]ShelfRule, error) {
	switch kind {
	case KindManual:
		return nil, nil
	case KindSmart:
		if len(rules) == 0 {
			return nil, ErrRulesRequired
		}
		normalized := make([]ShelfRule, len(rules))
		for i, rule := range rules {
			next, ok := normalizeRule(rule)
			if !ok {
				return nil, ErrRuleInvalid
			}
			normalized[i] = next
		}
		return normalized, nil
	default:
		return nil, ErrKindInvalid
	}
}

func normalizeCreateInput(input CreateShelfInput) (CreateShelfInput, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return CreateShelfInput{}, err
	}
	if input.Kind != KindManual && input.Kind != KindSmart {
		return CreateShelfInput{}, ErrKindInvalid
	}
	rules, err := normalizeRules(input.Kind, input.Rules)
	if err != nil {
		return CreateShelfInput{}, err
	}
	input.Name = name
	input.Rules = rules
	return input, nil
}

func ensureUniqueShelfName(ctx context.Context, queries *db.Queries, name string, excludeID int64) error {
	existing, err := queries.ListShelves(ctx)
	if err != nil {
		return fmt.Errorf("check shelf name: %w", err)
	}
	for _, existingShelf := range existing {
		if existingShelf.ID == excludeID {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(existingShelf.Name), name) {
			return ErrNameDuplicate
		}
	}
	return nil
}

func normalizeRule(rule ShelfRule) (ShelfRule, bool) {
	field := strings.TrimSpace(rule.Field)
	operator := strings.TrimSpace(rule.Operator)
	value := strings.TrimSpace(rule.Value)
	if value == "" {
		return ShelfRule{}, false
	}

	switch field {
	case "status":
		if operator != "is" && operator != "is-not" {
			return ShelfRule{}, false
		}
		if value != "not-started" && value != "in-progress" && value != "finished" {
			return ShelfRule{}, false
		}
	case "author", "series":
		if operator != "is" && operator != "is-not" && operator != "contains" {
			return ShelfRule{}, false
		}
	case "format", "language":
		if operator != "is" && operator != "is-not" {
			return ShelfRule{}, false
		}
	case "rating":
		if operator != "at-least" {
			return ShelfRule{}, false
		}
		rating, err := strconv.ParseFloat(value, 64)
		if err != nil || rating < 0 || rating > 5 {
			return ShelfRule{}, false
		}
	case "added":
		if operator != "within" && operator != "over" {
			return ShelfRule{}, false
		}
		days, err := strconv.Atoi(value)
		if err != nil || days <= 0 {
			return ShelfRule{}, false
		}
	case "title":
		if operator != "contains" {
			return ShelfRule{}, false
		}
	case "bookmarked":
		if operator != "is" && operator != "is-not" {
			return ShelfRule{}, false
		}
		if value != "true" && value != "false" {
			return ShelfRule{}, false
		}
	default:
		return ShelfRule{}, false
	}

	return ShelfRule{Field: field, Operator: operator, Value: value}, true
}
