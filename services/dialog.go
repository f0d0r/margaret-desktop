package services

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// PathFilter describes a file type filter for the native open dialog.
type PathFilter struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
}

// PickPathsOptions configures the native file or folder selection dialog.
type PickPathsOptions struct {
	Mode     string       `json:"mode"`
	Multiple bool         `json:"multiple"`
	Title    string       `json:"title,omitempty"`
	Filters  []PathFilter `json:"filters,omitempty"`
}

// DialogService exposes native OS dialogs to the frontend.
type DialogService struct{}

// NewDialogService creates a DialogService.
func NewDialogService() *DialogService {
	return &DialogService{}
}

// PickPaths opens the native OS dialog and returns the selected paths. An
// empty slice means the dialog was cancelled.
func (s *DialogService) PickPaths(options PickPathsOptions) ([]string, error) {
	dialog := application.Get().Dialog.OpenFile()

	switch options.Mode {
	case "file":
		dialog.CanChooseFiles(true).CanChooseDirectories(false)
	case "folder":
		dialog.CanChooseDirectories(true).CanChooseFiles(false).CanCreateDirectories(true)
	default:
		return nil, fmt.Errorf("unsupported picker mode %q", options.Mode)
	}

	if options.Title != "" {
		dialog.SetTitle(options.Title)
	}

	if options.Mode == "file" {
		for _, filter := range options.Filters {
			pattern := extensionPattern(filter.Extensions)
			if pattern == "" {
				continue
			}
			name := strings.TrimSpace(filter.Name)
			if name == "" {
				name = pattern
			}
			dialog.AddFilter(name, pattern)
		}
	}

	if options.Multiple {
		paths, err := dialog.PromptForMultipleSelection()
		if err != nil {
			return nil, err
		}
		if paths == nil {
			return []string{}, nil
		}
		return paths, nil
	}

	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	if path == "" {
		return []string{}, nil
	}
	return []string{path}, nil
}

func extensionPattern(extensions []string) string {
	patterns := make([]string, 0, len(extensions))
	for _, extension := range extensions {
		ext := strings.TrimSpace(extension)
		ext = strings.TrimPrefix(ext, "*.")
		ext = strings.TrimPrefix(ext, ".")
		if ext == "" {
			continue
		}
		patterns = append(patterns, "*."+ext)
	}
	return strings.Join(patterns, ";")
}
