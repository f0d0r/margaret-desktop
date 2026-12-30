package services

import (
	"context"
	"fmt"

	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

// Status is the health summary shown by the starter screen.
type Status struct {
	App           string `json:"app"`
	SchemaVersion int64  `json:"schemaVersion"`
	InitializedAt string `json:"initializedAt"`
}

// StatusService exposes application and database status to the frontend.
type StatusService struct {
	manager *library.Manager
}

// NewStatusService creates a StatusService backed by manager.
func NewStatusService(manager *library.Manager) *StatusService {
	return &StatusService{manager: manager}
}

// Status reports the app name, applied migration version and the
// migration-seeded timestamp read through sqlc.
func (s *StatusService) Status() (Status, error) {
	conn, queries, err := s.manager.Session()
	if err != nil {
		return Status{}, err
	}
	initializedAt, err := queries.GetMeta(context.Background(), "initialized_at")
	if err != nil {
		return Status{}, fmt.Errorf("read app metadata: %w", err)
	}
	version, err := database.Version(conn)
	if err != nil {
		return Status{}, err
	}
	return Status{
		App:           "Margaret",
		SchemaVersion: version,
		InitializedAt: initializedAt,
	}, nil
}
