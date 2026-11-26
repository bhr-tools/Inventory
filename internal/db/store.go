// Package db persists the inventory (items, the slots they sit in, their tags
// and aliases, box layouts) and authentication data in a single SQLite file.
package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"time"

	"github.com/bhr-tools/kit/auth"
	"github.com/bhr-tools/kit/files"
	"github.com/bhr-tools/kit/httpx"
	kitstore "github.com/bhr-tools/kit/store"
)

// ErrNotFound is returned when the requested row does not exist (the kit's,
// so httpx.Fail answers 404).
var ErrNotFound = httpx.ErrNotFound

// ValidationError reports rejected input. Its message is meant for the user.
type ValidationError = httpx.ValidationError

func invalid(format string, args ...any) error {
	return httpx.Invalid(format, args...)
}

// DuplicateError is returned when an item with the same name already exists.
type DuplicateError struct {
	Name       string
	ExistingID string
}

func (e *DuplicateError) Error() string {
	return fmt.Sprintf("An item named %q already exists", e.Name)
}

// Store is safe for concurrent use.
type Store struct {
	db    *sql.DB
	files *files.Store // attachment files, next to the database
}

// querier is implemented by both *sql.DB and *sql.Tx.
type querier interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// Open opens (creating it if needed) the database at path and migrates it.
func Open(path string) (*Store, error) {
	sqlDB, err := kitstore.Open(path, migrations)
	if err != nil {
		return nil, err
	}
	secret := func() ([]byte, error) { return auth.LinkSecret(sqlDB) }
	return &Store{db: sqlDB, files: files.New(filepath.Join(filepath.Dir(path), "attachments"), MaxAttachmentSize, secret)}, nil
}

// DB is the database, shared with the kit's auth.
func (s *Store) DB() *sql.DB { return s.db }

// Files stores and serves the attachment files.
func (s *Store) Files() *files.Store { return s.files }

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// Ping checks that the database answers.
func (s *Store) Ping() error {
	return s.db.Ping()
}

// tx runs fn inside a transaction, committed only if fn returns nil.
func (s *Store) tx(fn func(tx *sql.Tx) error) error { return kitstore.Tx(s.db, fn) }

// migrations are applied in order by the kit (PRAGMA user_version records
// how many ran). The auth tables of the first one are the kit's.
// Never edit a released migration: append a new one instead.
var migrations = []string{
	// 1: base schema.
	`CREATE TABLE items (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		name_key TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		stock TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);

	CREATE TABLE item_slots (
		item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		box TEXT NOT NULL,
		number INTEGER NOT NULL,
		PRIMARY KEY (item_id, box, number)
	);
	CREATE INDEX idx_item_slots_slot ON item_slots(box, number);

	CREATE TABLE item_tags (
		item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		tag TEXT NOT NULL,
		PRIMARY KEY (item_id, tag)
	);
	CREATE INDEX idx_item_tags_tag ON item_tags(tag);

	CREATE TABLE item_aliases (
		item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		alias TEXT NOT NULL,
		position INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (item_id, alias)
	);

	CREATE TABLE boxes (
		id TEXT PRIMARY KEY,
		slots INTEGER NOT NULL DEFAULT 0,
		columns INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE auth_settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
	CREATE TABLE auth_sessions (
		token TEXT PRIMARY KEY,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`,

	// 2: a count replaces the stock level; "out" becomes 0 (shopping list).
	`ALTER TABLE items ADD COLUMN quantity INTEGER; -- NULL: not counted
	UPDATE items SET quantity = 0 WHERE stock = 'out';
	ALTER TABLE items DROP COLUMN stock;`,

	// 3: every item is counted (0 by default), and the shopping list is a flag
	// set when the quantity drops to 0, so items created at 0 stay off it.
	`ALTER TABLE items ADD COLUMN to_buy INTEGER NOT NULL DEFAULT 0;
	UPDATE items SET to_buy = 1 WHERE quantity = 0;
	UPDATE items SET quantity = 0 WHERE quantity IS NULL;`,

	// 4: tools (a register: no slot, no count) and attached files. Attachments
	// have no foreign key: deleting an item keeps them (orphaned_at) so undo
	// brings them back; a purge removes them later.
	`ALTER TABLE items ADD COLUMN kind TEXT NOT NULL DEFAULT 'part';
	ALTER TABLE items ADD COLUMN brand TEXT NOT NULL DEFAULT '';
	ALTER TABLE items ADD COLUMN model TEXT NOT NULL DEFAULT '';
	ALTER TABLE items ADD COLUMN serial TEXT NOT NULL DEFAULT '';
	ALTER TABLE items ADD COLUMN warranty_until TEXT NOT NULL DEFAULT '';
	ALTER TABLE items ADD COLUMN status TEXT NOT NULL DEFAULT '';

	CREATE TABLE attachments (
		id TEXT PRIMARY KEY,
		item_id TEXT NOT NULL,
		filename TEXT NOT NULL,
		content_type TEXT NOT NULL,
		size INTEGER NOT NULL,
		label TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		deleted_at TEXT NOT NULL DEFAULT '',
		orphaned_at TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX idx_attachments_item ON attachments(item_id);`,

	// 5: broken and lost tools become archived, one state for every tool that
	// is gone but kept on record.
	`UPDATE items SET status = 'archived' WHERE status <> '';`,

	// 6: tools become gear, any valuable kept on record (a watch, a 3D
	// printer, a laptop), told apart by a free type; the former tools get the
	// type "tool".
	`ALTER TABLE items ADD COLUMN type TEXT NOT NULL DEFAULT '';
	UPDATE items SET kind = 'gear', type = 'tool' WHERE kind = 'tool';`,

	// 7: an optional purchase price in cents (0: not set), per unit for a part.
	`ALTER TABLE items ADD COLUMN price INTEGER NOT NULL DEFAULT 0;`,
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return hex.EncodeToString(b)
}

// Timestamps are stored as UTC RFC 3339 text, which sorts chronologically.
func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func exists(q querier, query string, args ...any) (bool, error) {
	return kitstore.Exists(q, query, args...)
}
