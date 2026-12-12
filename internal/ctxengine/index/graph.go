package index

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ArpitK24/forge/internal/ctxengine/graph"
)

var (
	ErrStaleGeneration = errors.New("index: generation changed during sync, retry")
	ErrGraphPending    = errors.New("index: graph backfill requires a full sync")
)

// Chunk IDs are private to this generation. Use symbol_id outside SQLite.
// A reference survives removal of its target, so adding a definition can
// repair existing callers without opening their source files.
var graphSchema = []string{
	`CREATE TABLE graph_pending(file_id INTEGER PRIMARY KEY REFERENCES files(id) ON DELETE CASCADE)`,
	`CREATE TABLE definitions(
		chunk_id INTEGER PRIMARY KEY REFERENCES chunks(id) ON DELETE CASCADE,
		symbol_id TEXT NOT NULL, lookup_key TEXT NOT NULL, export_key TEXT)`,
	`CREATE INDEX definitions_export ON definitions(export_key)`,
	`CREATE INDEX definitions_lookup ON definitions(lookup_key)`,
	`CREATE INDEX definitions_symbol ON definitions(symbol_id)`,
	`CREATE TABLE refs(
		id INTEGER PRIMARY KEY,
		source INTEGER NOT NULL REFERENCES definitions(chunk_id) ON DELETE CASCADE,
		lookup_key TEXT NOT NULL, kind TEXT NOT NULL,
		line INTEGER NOT NULL CHECK(line>0), col INTEGER NOT NULL CHECK(col>0),
		confidence REAL NOT NULL CHECK(confidence>0 AND confidence<=1),
		UNIQUE(source,line,col,kind,lookup_key))`,
	`CREATE INDEX refs_lookup ON refs(lookup_key)`,
	`CREATE TABLE edges(
		ref_id INTEGER PRIMARY KEY REFERENCES refs(id) ON DELETE CASCADE,
		source INTEGER NOT NULL REFERENCES definitions(chunk_id) ON DELETE CASCADE,
		target INTEGER NOT NULL REFERENCES definitions(chunk_id) ON DELETE CASCADE)`,
	`CREATE INDEX edges_out ON edges(source,target)`,
	`CREATE INDEX edges_in ON edges(target,source)`,
}

func (w *writer) insertFacts(ctx context.Context, id int64, symbol string, f symbolFacts) error {
	if _, err := w.tx.ExecContext(ctx, "INSERT INTO definitions(chunk_id,symbol_id,lookup_key,export_key) VALUES(?,?,?,NULLIF(?,''))", id, symbol, f.key, f.export); err != nil {
		return err
	}
	for _, r := range f.refs {
		if _, err := w.tx.ExecContext(ctx, `INSERT INTO refs(source,lookup_key,kind,line,col,confidence)
		VALUES(?,?,?,?,?,?)`, id, r.key, r.kind, r.line, r.col, r.confidence); err != nil {
			return err
		}
	}
	return nil
}

// Capture both old and new keys before resolving the whole batch. The
// connection-local work table is emptied in the same transaction.
func (w *writer) markKeys(ctx context.Context, fileID int64) error {
	_, err := w.tx.ExecContext(ctx, `INSERT OR IGNORE INTO affected
		SELECT d.lookup_key FROM chunks c JOIN definitions d ON d.chunk_id=c.id WHERE c.file_id=?
		UNION ALL
		SELECT r.lookup_key FROM chunks c JOIN refs r ON r.source=c.id WHERE c.file_id=? AND r.lookup_key<>'unresolved'
		UNION ALL
		SELECT m.value||d.export_key FROM chunks c JOIN definitions d ON d.chunk_id=c.id
		JOIN meta m ON m.key='go_prefix' WHERE c.file_id=? AND d.export_key IS NOT NULL`, fileID, fileID, fileID)
	return err
}

func (w *writer) resolve(ctx context.Context) error {
	for _, q := range []string{
		`DELETE FROM edges WHERE ref_id IN (SELECT r.id FROM affected a CROSS JOIN refs r ON r.lookup_key=a.key)`,
		// Missing and ambiguous targets remain unresolved. A duplicate
		// definition must invalidate even a previously unambiguous edge.
		`WITH targets AS (
		SELECT a.key,min(d.chunk_id) AS target FROM affected a
		CROSS JOIN definitions d ON d.lookup_key=a.key GROUP BY a.key HAVING count(*)=1)
		INSERT INTO edges(ref_id,source,target)
		SELECT r.id,r.source,t.target FROM targets t CROSS JOIN refs r ON r.lookup_key=t.key
		WHERE r.source<>t.target`,
		// Export keys are repository-relative. Require an exact module prefix
		// before matching an import, even if an external package has the same basename.
		`WITH targets AS (
		SELECT a.key,min(d.chunk_id) AS target FROM meta m CROSS JOIN affected a
		CROSS JOIN definitions d ON d.export_key=substr(a.key,length(m.value)+1)
		WHERE m.key='go_prefix' AND substr(a.key,1,length(m.value))=m.value
		GROUP BY a.key HAVING count(*)=1)
		INSERT INTO edges(ref_id,source,target)
		SELECT r.id,r.source,t.target FROM targets t CROSS JOIN refs r ON r.lookup_key=t.key
		WHERE r.source<>t.target`,
		"DELETE FROM affected",
	} {
		if _, err := w.tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

// LocatedEdge preserves the source position of each resolved reference.
type LocatedEdge struct {
	graph.Edge
	Line, Column int
}

type Snapshot struct {
	Epoch int64
	Edges []LocatedEdge
}

// GraphSnapshot reads one consistent generation. Consumers combining it
// with lexical results must check the epoch across both reads.
func (s *Store) GraphSnapshot(ctx context.Context) (Snapshot, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Snapshot{}, err
	}
	defer tx.Rollback() //nolint:errcheck // read only
	epoch, err := graphEpoch(ctx, tx)
	if err != nil {
		return Snapshot{}, err
	}
	return readSnapshot(ctx, tx, epoch)
}

func graphEpoch(ctx context.Context, tx *sql.Tx) (int64, error) {
	var epoch int64

	var pending bool
	if err := tx.QueryRowContext(ctx, `SELECT value,EXISTS(SELECT 1 FROM graph_pending) FROM meta WHERE key='epoch'`).Scan(&epoch, &pending); err != nil {
		return 0, err
	}
	if pending {
		return 0, ErrGraphPending
	}
	return epoch, nil
}

func readSnapshot(ctx context.Context, tx *sql.Tx, epoch int64) (Snapshot, error) {
	out := Snapshot{Epoch: epoch}
	rows, err := tx.QueryContext(ctx, `SELECT src.symbol_id,dst.symbol_id,r.kind,r.confidence,r.line,r.col
		FROM edges e JOIN definitions src ON src.chunk_id=e.source
		JOIN definitions dst ON dst.chunk_id=e.target JOIN refs r ON r.id=e.ref_id
		ORDER BY 1,2,3,5,6,4`)
	if err != nil {
		return Snapshot{}, fmt.Errorf("index: read edges: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var e LocatedEdge
		if err := rows.Scan(&e.From, &e.To, &e.Kind, &e.Confidence, &e.Line, &e.Column); err != nil {
			return Snapshot{}, err
		}
		out.Edges = append(out.Edges, e)
	}
	if err := rows.Err(); err != nil {
		return Snapshot{}, err
	}
	return out, nil
}

// backfill attaches facts to the existing v1 chunks in insertion order.
// No lexical rows or FTS documents are rewritten for unchanged content.
func (w *writer) backfill(ctx context.Context, r parsed, epoch int64) error {
	id := r.prev.id
	rows, err := w.tx.QueryContext(ctx, "SELECT id FROM chunks WHERE file_id=? ORDER BY id", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var cid int64
		if err := rows.Scan(&cid); err != nil {
			return err
		}
		ids = append(ids, cid)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(ids) != len(r.chunks) {
		return fmt.Errorf("index: v1 chunk count mismatch for %s", r.stat.Path)
	}
	for i, c := range r.chunks {
		if c.IsSymbol() {
			if err := w.insertFacts(ctx, ids[i], c.SymbolID(r.stat.Path), r.facts[i]); err != nil {
				return err
			}
		}
	}
	if _, err := w.tx.ExecContext(ctx, "UPDATE files SET size=?,mtime_ns=?,epoch=? WHERE id=?", r.stat.Size, r.stat.MtimeNS, epoch, id); err != nil {
		return err
	}
	if _, err := w.tx.ExecContext(ctx, "DELETE FROM graph_pending WHERE file_id=?", id); err != nil {
		return err
	}
	return w.markKeys(ctx, id)
}

// Import references retain their full paths. A module rename only needs
// to rematch those references, without reparsing unchanged callers.
func (w *writer) setModule(ctx context.Context, module string) error {
	if _, err := w.tx.ExecContext(ctx, "INSERT OR IGNORE INTO affected SELECT lookup_key FROM refs WHERE lookup_key GLOB 'import:*'"); err != nil {
		return err
	}
	if module == "" {
		_, err := w.tx.ExecContext(ctx, "DELETE FROM meta WHERE key='go_prefix'")
		return err
	}
	_, err := w.tx.ExecContext(ctx, "INSERT OR REPLACE INTO meta VALUES('go_prefix',?)", "import:"+module)
	return err
}

// Resolution counts reference sites, including unresolved and ambiguous sites.
type Resolution struct {
	Language        string
	Kind            graph.Kind
	Total, Resolved int
}

func (s *Store) ResolutionCoverage(ctx context.Context) ([]Resolution, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT f.lang,r.kind,count(*),count(e.ref_id)
		FROM refs r JOIN chunks c ON c.id=r.source JOIN files f ON f.id=c.file_id
		LEFT JOIN edges e ON e.ref_id=r.id GROUP BY f.lang,r.kind ORDER BY f.lang,r.kind`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Resolution
	for rows.Next() {
		var v Resolution
		if err := rows.Scan(&v.Language, &v.Kind, &v.Total, &v.Resolved); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
