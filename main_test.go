package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/config"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

// seedCoverManager opens a temp library with one author and one book,
// optionally with a cover.jpg file, and returns the manager and book ID.
func seedCoverManager(t *testing.T, withCover bool) (*library.Manager, int64) {
	t.Helper()
	t.Setenv(config.DirEnv, t.TempDir())

	libraryPath := filepath.Join(t.TempDir(), "library")
	manager := library.NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	t.Cleanup(func() { _ = manager.Disconnect() })

	conn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	res, err := conn.Exec(
		`INSERT INTO authors (name, dir_name, dir_key, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		"Frank Herbert", "Frank Herbert", "Frank Herbert", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert author: %v", err)
	}
	authorID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("author last insert id: %v", err)
	}
	res, err = conn.Exec(
		`INSERT INTO books (title, folder_author_id, dir_name, dir_key, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		"Dune", authorID, "Dune", "Dune", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z",
	)
	if err != nil {
		t.Fatalf("insert book: %v", err)
	}
	bookID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("book last insert id: %v", err)
	}

	if withCover {
		coverDir := filepath.Join(libraryPath, "Frank Herbert", "Dune")
		if err := os.MkdirAll(coverDir, 0o755); err != nil {
			t.Fatalf("create cover dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(coverDir, "cover.jpg"), []byte("fake-jpeg-cover"), 0o644); err != nil {
			t.Fatalf("write cover.jpg: %v", err)
		}
	}
	return manager, bookID
}

func TestCoverHandlerServesCover(t *testing.T) {
	manager, bookID := seedCoverManager(t, true)
	handler := &coverHandler{
		manager:  manager,
		fallback: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }),
	}

	_, info, err := manager.CoverFile(bookID)
	if err != nil {
		t.Fatalf("CoverFile: %v", err)
	}
	url := fmt.Sprintf("/library-covers/%d?v=%d", bookID, info.ModTime().Unix())

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != "fake-jpeg-cover" {
		t.Fatalf("body = %q, want fake-jpeg-cover", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Fatalf("Content-Type = %q, want image/jpeg", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, max-age=31536000, immutable" {
		t.Fatalf("Cache-Control = %q, want immutable caching for versioned URL", cc)
	}
	if rec.Header().Get("ETag") == "" {
		t.Fatal("ETag header missing")
	}
}

func TestCoverHandlerNotFoundAndMethodNotAllowed(t *testing.T) {
	manager, bookID := seedCoverManager(t, false)
	handler := &coverHandler{
		manager:  manager,
		fallback: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }),
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/library-covers/"+strconv.FormatInt(bookID, 10), nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing cover status = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/library-covers/999999", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown book status = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/library-covers/"+strconv.FormatInt(bookID, 10), nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want 405", rec.Code)
	}
}

func TestCoverHandlerDelegatesOtherPaths(t *testing.T) {
	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fallback"))
	})
	handler := &coverHandler{manager: library.NewManager(), fallback: fallback}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/margaret-logo.svg", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "fallback" {
		t.Fatalf("delegated response = %d %q, want 200 fallback", rec.Code, rec.Body.String())
	}
}
