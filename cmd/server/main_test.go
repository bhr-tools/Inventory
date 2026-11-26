package main

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bhr-tools/inventory/internal/api"
	"github.com/bhr-tools/inventory/internal/db"
)

func TestHandlerRoutes(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "main.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, err := api.New(store, true)
	if err != nil {
		t.Fatal(err)
	}
	h := newHandler(store, a)

	tests := []struct {
		path, wantBody string
		wantStatus     int
	}{
		{"/", "<title>Inventory</title>", 200},
		{"/js/app.js", "class App", 200},
		{"/css/style.css", "/kit/css/kit.css", 200},
		{"/kit/js/overlay.js", "openModal", 200},
		{"/healthz", "ok", 200},
		{"/api/inventory", `"items":[]`, 200},
		{"/embed.go", "", 404}, // source files are not served
		{"/api/unknown", "Unknown API endpoint", 404},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
		if rec.Code != tt.wantStatus || !strings.Contains(rec.Body.String(), tt.wantBody) {
			t.Errorf("GET %s = %d %q, want %d containing %q", tt.path, rec.Code, rec.Body.String()[:min(80, rec.Body.Len())], tt.wantStatus, tt.wantBody)
		}
	}
}
