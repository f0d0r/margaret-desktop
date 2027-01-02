package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/f0d0r/margaret-desktop/internal/library"
	"github.com/f0d0r/margaret-desktop/internal/shelf"
	"github.com/f0d0r/margaret-desktop/services"
)

//go:embed all:frontend/dist
var assets embed.FS

// coverHandler serves book covers from the open library under
// /library-covers/{bookId} and delegates everything else to the embedded
// frontend assets.
type coverHandler struct {
	manager  *library.Manager
	fallback http.Handler
}

func (h *coverHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/library-covers/") {
		h.fallback.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idText := strings.TrimPrefix(r.URL.Path, "/library-covers/")
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	path, info, err := h.manager.CoverFile(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = file.Close() }()

	w.Header().Set("ETag", fmt.Sprintf(`"%d-%d"`, info.Size(), info.ModTime().UnixNano()))
	if r.URL.Query().Get("v") == strconv.FormatInt(info.ModTime().Unix(), 10) {
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	http.ServeContent(w, r, "cover.jpg", info.ModTime(), file)
}

func main() {
	manager := library.NewManager()
	shelfManager := shelf.NewManager(manager)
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
			application.NewService(services.NewShelfService(shelfManager)),
		},
		Assets: application.AssetOptions{
			Handler: &coverHandler{
				manager:  manager,
				fallback: application.AssetFileServerFS(assets),
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Margaret",
		Width:            1280,
		Height:           800,
		MinWidth:         1200,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(18, 16, 26),
		URL:              startURL,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
