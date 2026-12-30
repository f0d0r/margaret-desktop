package services

import (
	"github.com/wailsapp/wails/v3/pkg/application"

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
