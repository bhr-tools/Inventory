// Command server runs Inventory: the JSON API and the embedded web app.
package main

import (
	"flag"
	"log"
	"mime"
	"net/http"
	"time"

	"github.com/bhr-tools/inventory/internal/api"
	"github.com/bhr-tools/inventory/internal/db"
	"github.com/bhr-tools/inventory/web"
	"github.com/bhr-tools/kit/server"
)

func init() {
	// Not in Go's built-in table: without it, the fonts would depend on the
	// host's mime.types (and nosniff makes browsers trust the header).
	_ = mime.AddExtensionType(".woff2", "font/woff2")
}

// Each flag defaults to its environment variable (kit/server), so the binary
// is configured with flags (NixOS module) or environment alike.
func main() {
	cfg := server.Flags(8080, "inventory.db")
	flag.Parse()
	addr := cfg.Addr()

	store, err := db.Open(cfg.DBPath())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer store.Close()
	a, err := api.New(store, cfg.NoAuth)
	if err != nil {
		log.Fatal(err)
	}
	go purgeAttachments(store)
	log.Printf("database %s", cfg.DBPath())
	server.Run("Inventory", addr, newHandler(store, a))
}

// purgeAttachments removes, once a day, the files deleted (or whose item was
// deleted) more than db.AttachmentRetention ago.
func purgeAttachments(store *db.Store) {
	for {
		if n, err := store.PurgeAttachments(time.Now().Add(-db.AttachmentRetention)); err != nil {
			log.Printf("purge attachments: %v", err)
		} else if n > 0 {
			log.Printf("purged %d attachments", n)
		}
		time.Sleep(24 * time.Hour)
	}
}

// newHandler routes the API, the health check, the kit files and the web
// app (kit/server). File transfers extend their own deadlines (kit/files).
func newHandler(store *db.Store, a *api.API) http.Handler {
	return server.Handler(server.Options{API: a.Handler(), Web: web.Files, Ping: store.Ping})
}
