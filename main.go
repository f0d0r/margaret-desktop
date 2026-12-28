// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/db"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// WebKitGTK can render a blank window with the DMA-BUF renderer on some
	// Intel/Mesa setups; disable it on Linux unless the user chose otherwise.
	if runtime.GOOS == "linux" {
		if _, ok := os.LookupEnv("WEBKIT_DISABLE_DMABUF_RENDERER"); !ok {
			_ = os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
		}
	}
}

func main() {
	dbPath := database.Path()
	conn, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer conn.Close()

	statusService := NewStatusService(conn, db.New(conn), dbPath)
	resizeService := NewWindowResizeService()

	app := application.New(application.Options{
		Name:        "Margaret",
		Description: "Margaret desktop application",
		Services: []application.Service{
			application.NewService(statusService),
			application.NewService(resizeService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Margaret",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		Frameless:        true,
		BackgroundColour: application.NewRGB(18, 16, 26),
		URL:              "/",
	})
	resizeService.attach(window)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
