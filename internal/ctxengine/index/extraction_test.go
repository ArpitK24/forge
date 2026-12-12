package index

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
)

func checkEdges(t *testing.T, s *Store, want ...string) {
	t.Helper()
	snap, err := s.GraphSnapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range snap.Edges {
		if e.Line < 1 || e.Column < 1 || e.Confidence <= 0 || e.Confidence > 1 {
			t.Fatalf("invalid location/weight: %+v", e)
		}
		got = append(got, fmt.Sprintf("%s %s %s", e.From, e.Kind, e.To))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
func TestGoRelationships(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{
		"go.mod":       []byte("module example.org/app\n"),
		"api/a.go":     []byte("package api\nimport svc \"example.org/app/service\"\nfunc Run(){svc.Save()}\n"),
		"service/a.go": []byte("package storage\nfunc Save(){}"),
		"local.go":     []byte("package app\ntype A struct{}\ntype B struct{}\nfunc(a *A) Save(){}\nfunc(b B) Save(){}\nfunc(a *A) Run(){a.Save()}\nfunc Run(b B){b.Save()}"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	local := []string{"local.go::A.Run calls local.go::A.Save", "local.go::Run calls local.go::B.Save"}
	want := append(slices.Clone(local), "api/a.go::Run calls service/a.go::Save", "api/a.go::Run imports service/a.go::Save")
	checkEdges(t, s, want...)
	for _, mod := range []string{"other", "example.org/app"} {
		src["go.mod"] = []byte("module " + mod)
		if _, err := s.Refresh(ctx, src, []string{"go.mod"}); err != nil {
			t.Fatal(err)
		}
		if mod == "other" {
			checkEdges(t, s, local...)
		} else {
			checkEdges(t, s, want...)
		}
	}
}
func TestPythonRelationships(t *testing.T) {
	ctx := context.Background()
	s := mustOpen(t)
	src := MapSource{
		"pkg/views/api.py": []byte("from ..services import save as persist\nimport pkg.services as svc\nfrom .. import services as lib\ndef run():\n    persist()\n    svc.load()\n    return lib.load()\n"),
		"pkg/services.py":  []byte("def save():\n    pass\ndef load():\n    save()\n"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s, "pkg/services.py::load calls pkg/services.py::save",
		"pkg/views/api.py::run calls pkg/services.py::save", "pkg/views/api.py::run imports pkg/services.py::save",
		"pkg/views/api.py::run calls pkg/services.py::load", "pkg/views/api.py::run imports pkg/services.py::load",
		"pkg/views/api.py::run calls pkg/services.py::load", "pkg/views/api.py::run imports pkg/services.py::load")
	if _, err := s.Refresh(ctx, MapSource{}, []string{"pkg/services.py"}); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s)
}
func TestUnresolvedRelationships(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	src := MapSource{
		"go.mod":      []byte("module local.test/app"),
		"a.go":        []byte("package a\nimport x \"other.test/app/svc\"\ntype I interface { Save() }\nfunc Run(i I){i.Save(); x.Save(); Missing()}\nfunc Dup(){}\nfunc Test(){Dup()}"),
		"b.go":        []byte("package a\nfunc Dup(){}"),
		"svc/save.go": []byte("package svc\nfunc Save(){}"),
		"bad.go":      []byte("package a\nfunc Bad(){Missing()"),
		"mod.py":      []byte("def save(): pass\n"),
		"bad.py":      []byte("from mod import save\ndef broken(:\n    save()"),
		"use.py":      []byte("from mod import save\ndef run(save, obj):\n    save()\n    obj.save()\n    getattr(obj, 'save')()\n    # save()\n    text = \"save()\"\n"),
		"raw.xyz":     []byte("lexicalfallback"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s)
	for _, term := range []string{"lexicalfallback", "bad"} {
		hits, err := s.Search(ctx, []string{term}, DefaultSearchOptions)
		if err != nil || len(hits) == 0 {
			t.Fatalf("lexical %s: %v %v", term, hits, err)
		}
	}
}

func TestCoverageAndChainedCalls(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	src := MapSource{
		"a.go":       []byte("package a\nfunc Run(v any){ v.a.b.c(); Missing()()() }"),
		"pkg/ops.py": []byte("def fetch(): pass"),
		"main.py":    []byte("import pkg.ops\nfrom pkg.ops import fetch\ndef run():\n    pkg.ops.fetch()\n    obj.fetch()\n    return fetch"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s, "main.py::run calls pkg/ops.py::fetch", "main.py::run imports pkg/ops.py::fetch", "main.py::run references pkg/ops.py::fetch", "main.py::run imports pkg/ops.py::fetch")
	got, err := s.ResolutionCoverage(ctx)
	want := []Resolution{{"go", "calls", 4, 0}, {"go", "references", 2, 0}, {"python", "calls", 2, 1}, {"python", "imports", 2, 2}, {"python", "references", 1, 1}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("coverage: %v %v", got, err)
	}
}

func TestV2FactsAreInvalidated(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	src := MapSource{"a.py": []byte("def run(): save()\ndef save(): pass")}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	before, err := s.Search(ctx, []string{"save"}, DefaultSearchOptions)
	if err != nil || len(before) == 0 {
		t.Fatalf("before: %v %v", before, err)
	}
	if _, err := s.db.Exec(`DELETE FROM refs; DROP INDEX definitions_export; ALTER TABLE definitions DROP COLUMN export_key; UPDATE meta SET value='2' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GraphSnapshot(ctx); !errors.Is(err, ErrGraphPending) {
		t.Fatalf("stale snapshot: %v", err)
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s, "a.py::run calls a.py::save")
	after, err := s.Search(ctx, []string{"save"}, DefaultSearchOptions)
	if err != nil || !slices.Equal(before, after) {
		t.Fatalf("backfill changed lexical hits: %v %v", after, err)
	}
}

func TestAmbiguousPythonAndMaskedText(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	src := MapSource{
		"a.py":   []byte("from b import work as do\nfrom c import work as do\nfrom b import work\ndef run():\n    do()\n    # work()\n    s = \"\"\"doc\n    work()\n    \"\"\"\n    work()"),
		"b.py":   []byte("def work(): pass"),
		"c.py":   []byte("def work(): pass"),
		"d.py":   []byte("from b import work\ndef run():\n    work = callback\n    return work()"),
		"bad.py": []byte("from b import work\ndef run():\n    work()\n    x = 'unclosed"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s, "a.py::run calls b.py::work", "a.py::run imports b.py::work")
	src["b.pyi"] = src["b.py"]
	if _, err := s.Refresh(ctx, src, []string{"b.pyi"}); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s)
}

func TestCrossPackageRefresh(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	src := MapSource{
		"go.mod":     []byte("module my.app"),
		"api/run.go": []byte("package api\nimport \"my.app/svc\"\nfunc Run(c *svc.Client){c.Send()}\nfunc Callback(){_ = svc.Save}"),
		"svc/a.go":   []byte("package svc\ntype Client struct{}\nfunc(c Client) Send(){}\nfunc Save(){}"),
	}
	if _, err := s.Sync(ctx, src); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s, "api/run.go::Run calls svc/a.go::Client.Send", "api/run.go::Run imports svc/a.go::Client.Send",
		"api/run.go::Run references svc/a.go::Client", "api/run.go::Run imports svc/a.go::Client",
		"api/run.go::Callback references svc/a.go::Save", "api/run.go::Callback imports svc/a.go::Save")
	if _, err := s.Refresh(ctx, MapSource{}, []string{"svc/a.go"}); err != nil {
		t.Fatal(err)
	}
	checkEdges(t, s)
	if _, err := s.Refresh(ctx, src, []string{"svc/a.go"}); err != nil {
		t.Fatal(err)
	}
	snap, err := s.GraphSnapshot(ctx)
	if err != nil || len(snap.Edges) != 6 {
		t.Fatalf("lost caller: %v %v", snap, err)
	}
}
