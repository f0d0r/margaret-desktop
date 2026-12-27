# Margaret Desktop

Desktop starter for Margaret, built with [Wails v3](https://v3.wails.io/) (Go + React + TypeScript), SQLite, goose migrations and sqlc. The starter window verifies the whole stack: Wails service bindings, SQLite at `data/margaret.db`, goose migrations and a sqlc query.

## Prerequisites

- Go 1.26+
- Node.js + npm
- Wails v3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`
- Linux: `libgtk-4-dev` and `libwebkitgtk-6.0-dev` (GTK3 + WebKit2GTK 4.1 fallback is auto-detected)

## Tasks

Tasks live in `Taskfile.yml` and are run through the Wails CLI (`wails3 task <name>`); `wails3 dev` and `wails3 build` are shortcuts for the same tasks.

| Task | Description |
| --- | --- |
| `wails3 dev` | Development mode with hot reload |
| `wails3 build` | Production build to `bin/margaret-desktop` |
| `wails3 task run` | Runs the built binary |
| `wails3 task test` | Builds the frontend and runs `go test ./...` |
| `wails3 task vet` | Runs `go vet ./...` |
| `wails3 task tidy` | Runs `go mod tidy` |
| `wails3 task generate` | Generates sqlc code into `internal/db` |
| `wails3 task migrate:status` | Shows applied and pending migrations |
| `wails3 task migrate:up` | Applies pending goose migrations |
| `wails3 task migrate:down` | Rolls back the latest migration |
| `wails3 task migrate:create name=add_books` | Creates a new SQL migration |
| `wails3 task db:reset` | Deletes the SQLite file and re-applies migrations |
| `wails3 task clean` | Removes build artifacts (keeps the database) |

## Database

- SQLite file: `data/margaret.db` (override with `MARGARET_DB_PATH`). Created and migrated automatically when the app starts.
- Migrations: `internal/database/migrations/*.sql` (goose), embedded into the binary.
- Queries: `internal/database/queries/*.sql` (sqlc), generated into `internal/db` (gitignored, run `wails3 task generate` or any build task).
- `sqlc.yaml` reads the schema directly from the goose migration files.

## Layout

- `main.go` – application entry point, database startup and window
- `statusservice.go` – service exposed to the frontend via generated bindings
- `internal/database` – SQLite connection, goose setup, migrations and queries
- `frontend/` – React + TypeScript + Vite frontend, bindings generated into `frontend/bindings`
- `build/` – Wails build assets and platform Taskfiles

## License

Copyright (C) 2026 f0d0r

Margaret Desktop is free software: you can redistribute it and/or modify it under the terms of the GNU Affero General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

It is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the `LICENSE` file for the full text of the GNU Affero General Public License v3.0.
