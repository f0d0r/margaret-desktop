# Margaret Desktop

Margaret is a simple desktop ebook manager application.

## Development

Requirements: Go (see `go.mod`), Node.js 24 with npm, Wails v3 CLI 3.2.0, and on Linux the GTK4 + WebKitGTK 6.0 development packages (`libgtk-4-dev`, `libwebkitgtk-6.0-dev`).

- `wails3 task dev` starts the app in development mode. Dev config is stored in `<project>/data/config/config.json` and the dev library lives in `<project>/data/library`; both are gitignored.
- `MARGARET_CONFIG_DIR` and `MARGARET_LIBRARY_DIR` override these directories. They can also be set in a local `.env.dev` / `.env.dev.local` file (copy `.env.dev.example`).
- The former `MARGARET_DB_PATH` override was removed; the database is always `<library>/margaret.db`.
- `wails3 task verify` runs the same checks as CI (sqlc diff, tidy check, lint, govulncheck, tests); `wails3 task build` builds a production binary.

## License

Copyright (C) 2026 f0d0r

Margaret Desktop is free software: you can redistribute it and/or modify it under the terms of the GNU Affero General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

It is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the `LICENSE` file for the full text of the GNU Affero General Public License v3.0.
