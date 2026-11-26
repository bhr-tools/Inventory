// Package api exposes the store over a JSON HTTP API. Authentication and
// the JSON helpers come from the kit.
package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/bhr-tools/inventory/internal/db"
	"github.com/bhr-tools/kit/auth"
	"github.com/bhr-tools/kit/httpx"
)

const (
	maxJSONBody   = 1 << 20  // 1 MiB
	maxUploadBody = 10 << 20 // 10 MiB
	// sessionCookie keeps its first name: renaming it would sign everybody out.
	sessionCookie = "inventory_session"
)

// API holds the HTTP handlers.
type API struct {
	store *db.Store
	auth  *auth.Auth
}

// New returns the API. With noAuth, every request is accepted without login.
func New(store *db.Store, noAuth bool) (*API, error) {
	a := &API{store: store}
	var err error
	if a.auth, err = auth.New(store.DB(), sessionCookie, noAuth); err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	return a, nil
}

// Handler returns the API routes, wrapped in their middlewares.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	open := func(pattern string, h http.HandlerFunc) { mux.HandleFunc(pattern, h) }
	auth := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, a.auth.Require(h)) }

	a.auth.Routes(mux)

	auth("GET /api/inventory", a.inventory)
	auth("POST /api/items", a.createItem)
	auth("GET /api/items/{id}", a.getItem)
	auth("PUT /api/items/{id}", a.updateItem)
	auth("POST /api/items/{id}/quantity", a.changeQuantity)
	auth("POST /api/items/{id}/attachments", a.uploadAttachments)
	open("GET /api/attachments/{id}", a.getAttachment) // session or signed link
	auth("PATCH /api/attachments/{id}", a.updateAttachment)
	auth("DELETE /api/attachments/{id}", a.deleteAttachment)
	auth("POST /api/attachments/{id}/restore", a.restoreAttachment)
	auth("POST /api/items/delete", a.deleteItems)
	auth("POST /api/items/restore", a.restoreItems)
	auth("POST /api/items/move", a.moveItems)
	auth("POST /api/items/tag", a.tagItems)
	auth("POST /api/slots/swap", a.swapSlots)
	auth("POST /api/tags/rename", a.renameTag)
	auth("POST /api/tags/delete", a.deleteTag)
	auth("PUT /api/boxes/{id}", a.setBox)
	auth("DELETE /api/boxes/{id}", a.deleteBox)
	auth("GET /api/export", a.exportCSV)
	auth("POST /api/import", a.importCSV)

	open("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Unknown API endpoint")
	})
	return httpx.RejectCrossSite(mux)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// Helpers of the kit, under the names the handlers use.
var (
	writeJSON  = httpx.WriteJSON
	writeError = httpx.WriteError
	decode     = httpx.Decode
)

// fail answers like httpx.Fail (404, 400, 500), plus 409 for a duplicate
// name, with the id of the existing item.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var duplicate *db.DuplicateError
	if errors.As(err, &duplicate) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": duplicate.Error(), "existing_id": duplicate.ExistingID})
		return
	}
	httpx.Fail(w, r, err)
}
