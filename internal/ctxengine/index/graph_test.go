package index

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestGraphRefresh(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{"caller.go": []byte("package p\nfunc Run(){ Target() }\n")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	const target = "package p\nfunc Target(){}\n"
	steps := []struct{ path, body, want string }{
		{"old.go", target, "old.go::Target"},
		{"old.go", "package p\nfunc Other(){}", ""},
		{"old.go", target, "old.go::Target"},
		{"duplicate.go", target, ""},
		{"old.go", "", "duplicate.go::Target"},
		{"duplicate.go", "", ""},
		{"moved.go", target, "moved.go::Target"},
		{"other/pkg.go", target, "moved.go::Target"},
		{"caller.go", "package p\nfunc Run(){}", ""},
	}
	for _, step := range steps {
		src[step.path] = []byte(step.body)
		if step.body == "" {
			delete(src, step.path)
		}
		// Only the edited file is available to Refresh.
		delta := MapSource{}
		if step.body != "" {
			delta[step.path] = src[step.path]
		}
		if _, err := s.Refresh(ctx, delta, []string{step.path}); err != nil {
			t.Fatal(err)
		}
		got, err := s.GraphSnapshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if step.want == "" && len(got.Edges) != 0 || step.want != "" && (len(got.Edges) != 1 || got.Edges[0].To != step.want || got.Edges[0].From != "caller.go::Run" || got.Edges[0].Line != 2) {
			t.Fatalf("%+v: %+v", step, got)
		}
		fresh := mustOpen(t)
		if _, err := fresh.Sync(ctx, src); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(storedFacts(t, s), storedFacts(t, fresh)) {
			t.Fatalf("%+v: stored facts differ from rebuild", step)
		}
		want, err := fresh.GraphSnapshot(ctx)
		if err != nil || !reflect.DeepEqual(got.Edges, want.Edges) {
			t.Fatalf("%+v: rebuild %+v vs %+v: %v", step, want, got, err)
		}
	}
}

func TestGraphWriteFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{"a.go": []byte("package a\nfunc Caller(){Target()}\nfunc Target(){}")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	before, err := s.GraphSnapshot(ctx)
	if err != nil || len(before.Edges) != 1 {
		t.Fatalf("before: %+v %v", before, err)
	}
	if _, err := s.db.Exec("CREATE TRIGGER fault BEFORE INSERT ON edges BEGIN SELECT RAISE(ABORT,'injected'); END"); err != nil {
		t.Fatal(err)
	}
	src["a.go"] = []byte("package a\nfunc Caller(){Replacement()}\nfunc Replacement(){}")
	if _, err := s.Refresh(ctx, src, []string{"a.go"}); err == nil || !strings.Contains(err.Error(), "injected") {
		t.Fatalf("expected injected failure, got %v", err)
	}
	after, err := s.GraphSnapshot(ctx)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("published failed edit: %+v %v", after, err)
	}
	hits, err := s.Search(ctx, []string{"target", "replacement"}, DefaultSearchOptions)
	if err != nil || len(hits) != 2 {
		t.Fatalf("old FTS missing: %v %v", hits, err)
	}
	for _, h := range hits {
		if h.Name == "Replacement" {
			t.Fatal("rolled-back chunk leaked")
		}
	}
	if _, err := s.db.Exec("DROP TRIGGER fault"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Refresh(ctx, src, []string{"a.go"}); err != nil {
		t.Fatal(err)
	}
	retry, err := s.GraphSnapshot(ctx)
	if err != nil || retry.Epoch != before.Epoch+1 || len(retry.Edges) != 1 || retry.Edges[0].To != "a.go::Replacement" {
		t.Fatalf("retry: %+v %v", retry, err)
	}
}

func TestGraphMigrationRollback(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	if _, err := s.Sync(ctx, MapSource{"a.go": []byte("package p\nfunc Readable(){}")}); err != nil {
		t.Fatal(err)
	}
	// Force a DDL collision partway through the migration.
	if _, err := s.db.Exec(`DROP TABLE edges; DROP TABLE refs; DROP TABLE definitions; DROP TABLE graph_pending;
 UPDATE meta SET value='1' WHERE key='schema_version'; CREATE TABLE refs(conflict TEXT)`); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(ctx); err == nil {
		t.Fatal("migration unexpectedly succeeded")
	}
	var version, partial int
	if err := s.db.QueryRow(`SELECT value,(SELECT count(*) FROM sqlite_master WHERE name IN ('definitions','graph_pending')) FROM meta WHERE key='schema_version'`).Scan(&version, &partial); err != nil || version != 1 || partial != 0 {
		t.Fatalf("migration leaked %d %d %v", version, partial, err)
	}
	if hits, err := s.Search(ctx, []string{"readable"}, DefaultSearchOptions); err != nil || len(hits) != 1 {
		t.Fatalf("lost v1 data: %v %v", hits, err)
	}
	if _, err := s.db.Exec("DROP TABLE refs"); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestStaleBatchCannotOverwriteNewerGeneration(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{"a.go": []byte("package p\nfunc Newer(){}")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	_, err := s.apply(ctx, src, []FileStat{{Path: "a.go"}}, nil, nil, 0, false)
	if !errors.Is(err, ErrStaleGeneration) {
		t.Fatalf("expected stale generation, got %v", err)
	}
}

// Compare logical identities, never row IDs, across rebuilds. Include
// unresolved references because an edge-only comparison can miss lost keys.
func storedFacts(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.db.Query(`SELECT json_array(d.symbol_id,d.lookup_key,c.start_line,c.end_line,
 r.lookup_key,r.kind,r.line,r.col,r.confidence)
 FROM definitions d JOIN chunks c ON d.chunk_id=c.id
 LEFT JOIN refs r ON r.source=d.chunk_id ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var facts []string
	for rows.Next() {
		var fact string
		if err := rows.Scan(&fact); err != nil {
			t.Fatal(err)
		}
		facts = append(facts, fact)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return facts
}

func TestGraphRenameAndShadowing(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{
		"caller.go": []byte("package p\nfunc Run(){ Target(); Unknown() }\nfunc Local(Target func()){ Target() }"),
		"old.go":    []byte("package p\nfunc Target(){}"),
		"x.py":      []byte("def task():\n    pass\n"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	src["renamed.go"] = src["old.go"]
	delete(src, "old.go")
	if _, err := s.Refresh(ctx, MapSource{"renamed.go": src["renamed.go"]}, []string{"renamed.go", "old.go"}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GraphSnapshot(ctx)
	if err != nil || got.Epoch != 2 || len(got.Edges) != 1 || got.Edges[0].To != "renamed.go::Target" || got.Edges[0].Column != 13 {
		t.Fatalf("rename: %+v %v", got, err)
	}
	var defs, refs int
	err = s.db.QueryRow("SELECT (SELECT count(*) FROM definitions),(SELECT count(*) FROM refs)").Scan(&defs, &refs)
	if err != nil || defs != 4 || refs != 2 {
		t.Fatalf("definitions=%d refs=%d err=%v", defs, refs, err)
	}
	fresh := mustOpen(t)
	if _, err := fresh.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(storedFacts(t, s), storedFacts(t, fresh)) {
		t.Fatal("rename diverged from full rebuild")
	}
}
