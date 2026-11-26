package api

// Files attached to items. The files themselves are stored and served by
// the kit (kit/files); their rows (label, deletion for undo) stay here.

import (
	"net/http"
	"strings"
	"time"

	"github.com/bhr-tools/inventory/internal/db"
	"github.com/bhr-tools/kit/files"
)

// uploadAttachments takes multipart/form-data with one or more "file" parts,
// streamed to disk one at a time; the label comes in the query (?label=).
func (a *API) uploadAttachments(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	label := strings.TrimSpace(r.URL.Query().Get("label"))
	ok := a.store.Files().ReadUploads(w, r, 4, func(u files.Upload) error {
		l := label
		if l == "" {
			l = db.GuessLabel(u.Filename, u.ContentType)
		}
		_, err := a.store.AddAttachment(itemID, db.AttachmentInput{Filename: u.Filename, ContentType: u.ContentType, Label: l}, u.Body)
		return err
	})
	if !ok {
		return
	}
	item, err := a.store.Item(itemID)
	if err != nil {
		fail(w, r, err)
		return
	}
	a.signItem(&item)
	writeJSON(w, http.StatusCreated, item)
}

// getAttachment serves a file to a signed-in browser, or to anyone holding a
// valid signed link.
func (a *API) getAttachment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !a.auth.Authenticated(r) && !a.store.Files().ValidLink(r, id) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Authentication required", "auth_required": true})
		return
	}
	att, err := a.store.GetAttachment(id)
	if err != nil {
		fail(w, r, err)
		return
	}
	created, _ := time.Parse(time.RFC3339, att.CreatedAt)
	a.store.Files().Serve(w, r, att.ID, att.Filename, att.ContentType, created)
}

func (a *API) updateAttachment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Filename *string `json:"filename"`
		Label    *string `json:"label"`
	}
	if !decode(w, r, &req) {
		return
	}
	att, err := a.store.UpdateAttachment(r.PathValue("id"), req.Filename, req.Label)
	if err != nil {
		fail(w, r, err)
		return
	}
	a.answerItem(w, r, att.ItemID)
}

func (a *API) deleteAttachment(w http.ResponseWriter, r *http.Request) {
	att, err := a.store.GetAttachment(r.PathValue("id"))
	if err == nil {
		err = a.store.DeleteAttachment(att.ID)
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	a.answerItem(w, r, att.ItemID)
}

func (a *API) restoreAttachment(w http.ResponseWriter, r *http.Request) {
	att, err := a.store.RestoreAttachment(r.PathValue("id"))
	if err != nil {
		fail(w, r, err)
		return
	}
	a.answerItem(w, r, att.ItemID)
}

// answerItem answers with the item an attachment belongs to.
func (a *API) answerItem(w http.ResponseWriter, r *http.Request, itemID string) {
	item, err := a.store.Item(itemID)
	if err != nil {
		fail(w, r, err)
		return
	}
	a.signItem(&item)
	writeJSON(w, http.StatusOK, item)
}

// signItem gives every attachment of an item its signed link.
func (a *API) signItem(item *db.Item) {
	for i := range item.Attachments {
		item.Attachments[i].URL = a.fileLink(item.Attachments[i].ID)
	}
}

// fileLink is the signed link of an attachment.
func (a *API) fileLink(id string) string {
	return a.store.Files().Link(files.LinkPath("/api/attachments/", id), id)
}
