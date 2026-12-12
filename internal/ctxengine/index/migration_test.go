package index_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
	"github.com/ArpitK24/forge/internal/ctxengine/retrieve"
)

func TestV1PreservesM1DuringBackfill(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "index.db")
	open := func() *index.Store {
		s, err := index.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	src := index.MapSource{
		"a.go":     []byte("package p\nfunc Entry(){Target()}\n"),
		"b.go":     []byte("package p\nfunc Target(){}\n"),
		"extra.py": []byte("def other():\n    pass\n"),
	}
	read := func(p string) (string, bool) { b, ok := src[p]; return string(b), ok }
	rank := func(s *index.Store) retrieve.Result {
		r, err := retrieve.NewM1().RetrieveIndex(ctx, s, retrieve.Query{ProblemStatement: "Entry Target"}, 8192, read)
		if err != nil || len(r.Files) != 2 || r.Pack.Text == "" {
			t.Fatalf("M1: %+v %v", r, err)
		}
		return r
	}
	s := open()
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	want := rank(s)
	hits, err := s.Search(ctx, []string{"target"}, index.DefaultSearchOptions)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	// v2 adds only graph tables. Remove them to leave a populated v1 file
	// with real contentless FTS5 documents, file hashes and chunk IDs.
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TABLE edges; DROP TABLE refs; DROP TABLE definitions; DROP TABLE graph_pending;
 UPDATE meta SET value='1' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	s = open()
	if got := rank(s); !reflect.DeepEqual(got, want) {
		t.Fatalf("migration changed M1: %+v", got)
	}
	if _, err := s.Refresh(ctx, src, []string{"a.go"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GraphSnapshot(ctx); !errors.Is(err, index.ErrGraphPending) {
		t.Fatalf("partial graph exposed: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open()
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.GraphSnapshot(ctx)
	if err != nil || len(snapshot.Edges) != 1 || snapshot.Edges[0].To != "b.go::Target" {
		t.Fatalf("backfill: %+v %v", snapshot, err)
	}
	if got := rank(s); !reflect.DeepEqual(got, want) {
		t.Fatalf("backfill changed M1: %+v", got)
	}
	if got, err := s.Search(ctx, []string{"target"}, index.DefaultSearchOptions); err != nil || !reflect.DeepEqual(got, hits) {
		t.Fatalf("FTS changed: %v %v", got, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open()
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GraphSnapshot(ctx); err != nil || !reflect.DeepEqual(got, snapshot) {
		t.Fatalf("reopen/no-op changed graph: %+v %v", got, err)
	}
}
