// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/db"
	"github.com/f0d0r/margaret-desktop/services"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dbPath := database.Path()
	conn, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() { _ = conn.Close() }()

	statusService := services.NewStatusService(conn, db.New(conn), dbPath)

	app := application.New(application.Options{
		Name:        "Margaret",
		Description: "Margaret desktop application",
		Services: []application.Service{
			application.NewService(statusService),
			application.NewService(services.NewConfigService()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Margaret",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(18, 16, 26),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
