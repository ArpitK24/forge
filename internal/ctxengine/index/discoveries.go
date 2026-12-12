package index

import (
	"context"
	"database/sql"
	"strings"
)

// DiscoveryHits resolves the bounded traversal IDs to lexical chunk metadata
// without splitting repository paths or issuing a separate query per file.
// A concurrent edit invalidates the batch. Ambiguous IDs have no safe body.
func (s *Store) DiscoveryHits(ctx context.Context, t Traversal) ([]Hit, error) {
	if len(t.Related) == 0 {
		return nil, nil
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // read only
	epoch, err := graphEpoch(ctx, tx)
	if err != nil {
		return nil, err
	}
	if epoch != t.Epoch {
		return nil, ErrStaleGeneration
	}
	ids := make([]any, len(t.Related))
	for i, d := range t.Related {
		ids[i] = d.ID
	}
	placeholders := strings.Repeat("?,", len(ids)-1) + "?"
	rows, err := tx.QueryContext(ctx, `WITH unique_ids AS (
 SELECT min(chunk_id) AS id FROM definitions WHERE symbol_id IN (`+placeholders+`)
 GROUP BY symbol_id HAVING count(*)=1)
 SELECT c.id,f.path,c.kind,c.name,c.start_line,c.end_line,c.signature,c.tokens
 FROM unique_ids u JOIN chunks c ON c.id=u.id JOIN files f ON f.id=c.file_id
 ORDER BY f.path,c.name,c.start_line`, ids...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []Hit
	for rows.Next() {
		var h Hit
		if err := rows.Scan(&h.ChunkID, &h.Path, &h.Kind, &h.Name, &h.Start, &h.End, &h.Signature, &h.Tokens); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}
