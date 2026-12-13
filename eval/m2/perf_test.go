package main

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
	"github.com/ArpitK24/forge/internal/ctxengine/retrieve"
)

// Run each ranker in its own test process. This file also works unmodified
// against M1, using the exact same source fixture for both builds.
func TestRuntimeCost(t *testing.T) {
	root := os.Getenv("FORGE_PERF_ROOT")
	if root == "" {
		t.Skip("set FORGE_PERF_ROOT to a clean, pinned Forge checkout")
	}
	mode := os.Getenv("FORGE_PERF_RANKER")
	r, err := retrieve.New(mode)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(err)
	ranker, ok := r.(interface {
		RetrieveIndex(context.Context, *index.Store, retrieve.Query, int, func(string) (string, bool)) (retrieve.Result, error)
	})
	if !ok {
		t.Fatal("need indexed ranker")
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "index.db")
	s, err := index.Open(path)
	check(err)
	src := index.NewDirSource(root, retrieve.Indexable)
	start := time.Now()
	_, err = s.Sync(ctx, src)
	cold := time.Since(start)
	check(err)
	paths, err := s.Paths(ctx)
	check(err)
	var size int64
	for _, suffix := range []string{"", "-wal", "-shm"} {
		st, err := os.Stat(path + suffix)
		if os.IsNotExist(err) && suffix != "" {
			continue
		}
		check(err)
		size += st.Size()
	}
	t.Logf("mode=%s files=%d cold=%s index_bytes=%d", mode, len(paths), cold, size)
	// WAL auto-checkpointing can double the live footprint at larger sizes.
	// Measure the closed database separately before warming the read path.
	check(s.Close())
	db, err := os.Stat(path)
	check(err)
	t.Logf("closed_bytes=%d", db.Size())
	s, err = index.Open(path)
	check(err)
	defer s.Close()
	read := func(p string) (string, bool) { b, e := src.Read(p); return string(b), e == nil }
	queries := []string{"QueryFromMessages", "RunQueryLoop", "ParseActivity", "ContextProvider", "Refresh", "NewDirSource", "SearchGraph", "ToolResult", "BuildSystemPrompt", "ApplySettings"}
	var warm []time.Duration
	for i := 0; i < 21; i++ {
		for _, q := range queries {
			start := time.Now()
			res, err := ranker.RetrieveIndex(ctx, s, retrieve.Query{ProblemStatement: q}, 8192, read)
			elapsed := time.Since(start)
			check(err)
			if len(res.Files) == 0 {
				t.Fatalf("no candidates for %s", q)
			}
			if i > 0 {
				warm = append(warm, elapsed)
			}
		}
	}
	report := func(label string, ds []time.Duration) {
		slices.Sort(ds)
		t.Logf("%s n=%d p50=%s p95=%s", label, len(ds), ds[len(ds)/2], ds[(len(ds)*95+99)/100-1])
	}
	report("warm", warm)
	var files []string
	sizes := map[string]int64{}
	for _, p := range paths {
		if !strings.HasSuffix(p, ".go") {
			continue
		}
		st, err := os.Stat(filepath.Join(root, p))
		check(err)
		files = append(files, p)
		sizes[p] = st.Size()
	}
	slices.SortStableFunc(files, func(a, b string) int { return cmp.Compare(sizes[b], sizes[a]) })
	if len(files) < 40 {
		t.Fatal("incomplete fixture")
	}
	files = files[:40]
	tmp := t.TempDir()
	mem := index.MapSource{}
	for _, p := range files {
		mem[p], err = src.Read(p)
		check(err)
		check(os.MkdirAll(filepath.Dir(filepath.Join(tmp, p)), 0755))
	}
	for _, label := range []string{"memory", "disk"} {
		var edits []time.Duration
		var source index.Source = mem
		if label == "disk" {
			source = index.NewDirSource(tmp, retrieve.Indexable)
		}
		for i := range 5 {
			for _, p := range files {
				mem[p] = append(mem[p], fmt.Sprintf("\n// edit %d\n", i)...)
				if label == "disk" {
					check(os.WriteFile(filepath.Join(tmp, p), mem[p], 0600))
				}
				start := time.Now()
				st, err := s.Refresh(ctx, source, []string{p})
				edits = append(edits, time.Since(start))
				check(err)
				if st.Updated != 1 {
					t.Fatalf("refresh %s: %+v", p, st)
				}
			}
		}
		report(label, edits)
	}
	if data, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "VmHWM:") {
				t.Log(line)
			}
		}
	}
}
