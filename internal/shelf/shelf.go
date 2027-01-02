package shelf

import (
	"context"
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
			ID:      row.ID,
			Name:    row.Name,
			Kind:    row.Kind,
			BuiltIn: row.BuiltIn != 0,
		})
	}
	return shelves, nil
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

	existing, err := txQueries.ListShelves(ctx)
	if err != nil {
		return Shelf{}, fmt.Errorf("check shelf name: %w", err)
	}
	for _, existingShelf := range existing {
		if strings.EqualFold(strings.TrimSpace(existingShelf.Name), input.Name) {
			return Shelf{}, ErrNameDuplicate
		}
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
		ID:      created.ID,
		Name:    created.Name,
		Kind:    created.Kind,
		BuiltIn: created.BuiltIn != 0,
	}, nil
}

func normalizeCreateInput(input CreateShelfInput) (CreateShelfInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return CreateShelfInput{}, ErrNameRequired
	}
	if utf8.RuneCountInString(input.Name) > maxShelfNameLength {
		return CreateShelfInput{}, ErrNameTooLong
	}

	switch input.Kind {
	case KindManual:
		input.Rules = nil
		return input, nil
	case KindSmart:
		if len(input.Rules) == 0 {
			return CreateShelfInput{}, ErrRulesRequired
		}
		rules := make([]ShelfRule, len(input.Rules))
		for i, rule := range input.Rules {
			normalized, ok := normalizeRule(rule)
			if !ok {
				return CreateShelfInput{}, ErrRuleInvalid
			}
			rules[i] = normalized
		}
		input.Rules = rules
		return input, nil
	default:
		return CreateShelfInput{}, ErrKindInvalid
	}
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
