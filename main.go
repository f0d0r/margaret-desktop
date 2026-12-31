package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/f0d0r/margaret-desktop/internal/library"
	"github.com/f0d0r/margaret-desktop/services"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	manager := library.NewManager()
	defer func() { _ = manager.Disconnect() }()

	open, bootstrapCode := manager.Bootstrap()
	startURL := "/?state=welcome"
	switch {
	case open:
		startURL = "/?state=ready"
	case bootstrapCode != "":
		log.Printf("library bootstrap failed: %s", bootstrapCode)
		startURL = "/?state=error&code=" + bootstrapCode
	}

	app := application.New(application.Options{
		Name:        "Margaret",
		Description: "Margaret desktop application",
		Services: []application.Service{
			application.NewService(services.NewConfigService()),
			application.NewService(services.NewDialogService()),
			application.NewService(services.NewLibraryService(manager)),
			application.NewService(services.NewStatusService(manager)),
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
		MinWidth:         800,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(18, 16, 26),
		URL:              startURL,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
