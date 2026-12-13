// Package index is the context engine's persistent code index
// (design doc §5): a SQLite database, opened through the pure-Go
// modernc.org/sqlite driver so Forge still builds with CGO_ENABLED=0,
// holding one row per file, one row per chunk (a symbol, a file's
// top-level code, or a window of a file without symbols) and an FTS5
// table over the chunks' code-aware terms.
//
// The index is incremental: Sync compares each file's mtime and size
// with the stored row, hashes only the files that differ, and reparses
// only the files whose hash changed, replacing their rows in one
// transaction. Refresh does the same for an explicit list of paths and
// is what the engine calls after the agent edits a file, so the next
// turn always sees the agent's own edits.
//
// Schema v3 keeps lexical and relationship data in one generation.
package index

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	_ "modernc.org/sqlite" // pure-Go SQLite with FTS5
)

// SchemaVersion is bumped whenever the schema or the chunking changes.
// Versions 1 and 2 keep its lexical data during the upgrade.
const SchemaVersion = 3

// DefaultPath is where the engine keeps a project's index, relative to
// the project root.
const DefaultPath = ".forge/index/index.db"

var schema = []string{
	`CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS files(
		id INTEGER PRIMARY KEY,
		path TEXT NOT NULL UNIQUE,
		lang TEXT NOT NULL,
		size INTEGER NOT NULL,
		mtime_ns INTEGER NOT NULL,
		hash TEXT NOT NULL,
		skipped INTEGER NOT NULL DEFAULT 0,
		epoch INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS chunks(
		id INTEGER PRIMARY KEY,
		file_id INTEGER NOT NULL,
		kind TEXT NOT NULL,
		name TEXT NOT NULL,
		start_line INTEGER NOT NULL,
		end_line INTEGER NOT NULL,
		signature TEXT NOT NULL,
		tokens INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS chunks_file ON chunks(file_id)`,
	// Contentless FTS5: the terms are only needed for matching and
	// bm25(); chunk text is read back from the file itself.
	`CREATE VIRTUAL TABLE IF NOT EXISTS chunks_fts USING fts5(
		path, name, body,
		content='', contentless_delete=1,
		tokenize='unicode61 remove_diacritics 0')`,
}

// Store is an open index database. It is safe for concurrent use; all
// access goes through one connection, so writers never see SQLITE_BUSY
// from themselves.
type Store struct {
	bodies    bodyCache
	db        *sql.DB
	mu        sync.Mutex // serializes write transactions
	traversal atomic.Pointer[traversalCache]
}

// Open opens (creating if needed) the index database at path. A stale
// schema is upgraded transactionally.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("index: %w", err)
	}
	dsn := "file:" + filepath.ToSlash(path) +
		"?_pragma=foreign_keys(ON)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)"
	return open(dsn)
}

// OpenMemory opens a private in-memory index (eval and tests).
func OpenMemory() (*Store, error) {
	return open("file::memory:?_pragma=foreign_keys(ON)")
}

func open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("index: %w", err)
	}
	// One connection: an in-memory database exists per connection, and
	// a single writer keeps WAL semantics simple.
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("index: begin migration: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit
	var v string
	err = tx.QueryRowContext(ctx, "SELECT value FROM meta WHERE key='schema_version'").Scan(&v)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !isNoTable(err) {
		return fmt.Errorf("index: version: %w", err)
	}
	if v == strconv.Itoa(SchemaVersion) {
		return nil
	}
	if v == "2" {
		// Discard only derived facts. Unchanged lexical rows retain their IDs.
		for _, name := range []string{"edges", "refs", "definitions", "graph_pending"} {
			if _, err := tx.ExecContext(ctx, "DROP TABLE "+name); err != nil {
				return err
			}
		}
	} else if v != "1" {
		if v != "" && v != "0" {
			return fmt.Errorf("index: unsupported schema version %q", v)
		}
		for _, name := range []string{"edges", "refs", "definitions", "graph_pending", "chunks_fts", "chunks", "files", "meta"} {
			if _, err := tx.ExecContext(ctx, "DROP TABLE IF EXISTS "+name); err != nil {
				return fmt.Errorf("index: drop %s: %w", name, err)
			}
		}
		for _, q := range schema {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("index: create schema: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO meta VALUES('epoch','0')"); err != nil {
			return err
		}
	}
	for _, q := range graphSchema {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("index: graph migration: %w", err)
		}
	}
	// Only Sync has source bytes. Keep lexical reads available, but never
	// serve a partial graph while old files are waiting for a backfill.
	if v == "1" || v == "2" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO graph_pending SELECT id FROM files WHERE skipped=0"); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR REPLACE INTO meta VALUES('schema_version',?)", strconv.Itoa(SchemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

func isNoTable(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "no such table")
}

// Epoch returns the index's write epoch; every write batch bumps it.
func (s *Store) Epoch(ctx context.Context) (int64, error) {
	var v string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='epoch'`).Scan(&v); err != nil {
		return 0, fmt.Errorf("index: epoch: %w", err)
	}
	return strconv.ParseInt(v, 10, 64)
}

// Stats counts the index's rows.
type Stats struct {
	Files  int
	Chunks int
}

// Stats returns row counts (indexed files exclude skipped binaries).
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	err := s.db.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM files WHERE skipped=0),
		(SELECT count(*) FROM chunks)`).Scan(&st.Files, &st.Chunks)
	if err != nil {
		return st, fmt.Errorf("index: stats: %w", err)
	}
	return st, nil
}
