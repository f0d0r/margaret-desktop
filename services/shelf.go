package services

import "github.com/f0d0r/margaret-desktop/internal/shelf"

// ShelfService exposes shelf operations to the frontend.
type ShelfService struct {
	manager *shelf.Manager
}

// NewShelfService creates a ShelfService backed by manager.
func NewShelfService(manager *shelf.Manager) *ShelfService {
	return &ShelfService{manager: manager}
}

// ListShelves returns all shelves in the open library.
func (s *ShelfService) ListShelves() ([]shelf.Shelf, error) {
	return s.manager.ListShelves()
}

// CreateShelf creates a manual or smart shelf.
func (s *ShelfService) CreateShelf(input shelf.CreateShelfInput) (shelf.Shelf, error) {
	return s.manager.CreateShelf(input)
}
