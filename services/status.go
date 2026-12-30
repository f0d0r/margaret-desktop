// SPDX-License-Identifier: AGPL-3.0-or-later

package services

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/db"
)

// Status is the health summary shown by the starter screen.
type Status struct {
	App           string `json:"app"`
	DBPath        string `json:"dbPath"`
	SchemaVersion int64  `json:"schemaVersion"`
	InitializedAt string `json:"initializedAt"`
}

// StatusService exposes application and database status to the frontend.
type StatusService struct {
	conn    *sql.DB
	queries *db.Queries
	dbPath  string
}

func NewStatusService(conn *sql.DB, queries *db.Queries, dbPath string) *StatusService {
	return &StatusService{conn: conn, queries: queries, dbPath: dbPath}
}

// Status reports the app name, database path, applied migration version and
// the migration-seeded timestamp read through sqlc.
func (s *StatusService) Status() (Status, error) {
	initializedAt, err := s.queries.GetMeta(context.Background(), "initialized_at")
	if err != nil {
		return Status{}, fmt.Errorf("read app metadata: %w", err)
	}
	version, err := database.Version(s.conn)
	if err != nil {
		return Status{}, err
	}
	return Status{
		App:           "Margaret",
		DBPath:        s.dbPath,
		SchemaVersion: version,
		InitializedAt: initializedAt,
	}, nil
}
