package services

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

// LibraryService exposes library lifecycle operations to the frontend.
type LibraryService struct {
	manager *library.Manager
}

// NewLibraryService creates a LibraryService backed by manager.
func NewLibraryService(manager *library.Manager) *LibraryService {
	return &LibraryService{manager: manager}
}

// OpenLibrary validates and opens (or creates) the library at path.
func (s *LibraryService) OpenLibrary(path string) error {
	return s.manager.OpenLibrary(path)
}

// PickLibraryFolder opens the native OS directory picker.
func (s *LibraryService) PickLibraryFolder() (string, error) {
	return application.Get().Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		SetTitle("Select library folder").
		PromptForSingleSelection()
}

// ListBooks returns a paginated list of books in the library.
func (s *LibraryService) ListBooks(params library.LibraryPageParams) (database.Page[library.BookListItem], error) {
	return s.manager.ListBooks(params)
}

// GetBookDetails returns the full details of one book for the inspector.
func (s *LibraryService) GetBookDetails(bookID int64) (library.BookDetails, error) {
	return s.manager.GetBookDetails(bookID)
}
