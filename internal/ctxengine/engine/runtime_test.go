package engine

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ArpitK24/forge/internal/core"
	"github.com/ArpitK24/forge/internal/ctxengine/index"
	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

func session(t *testing.T, mode string) *Engine {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "api.go", "package p\nfunc CheckoutHandler(){ Validate() }")
	writeFile(t, root, "first.go", "package p\nfunc Validate(){ println(\"old-secret\") }")
	writeFile(t, root, "second.go", "package p\nfunc Sanitize(){ println(\"new-secret\") }")
	e, err := ForConfig(&core.Config{ContextEngine: true, ContextRetriever: mode}, root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close() })
	return e
}

func TestRuntimeSelection(t *testing.T) {
	for _, mode := range []string{"", "m1", "m2"} {
		e := session(t, mode)
		block, err := e.Assemble(t.Context(), []core.Message{core.NewUserText("CheckoutHandler")})
		if err != nil || e.diagnostics != nil || !strings.Contains(block, "CheckoutHandler") || strings.Contains(block, "old-secret") != (mode == "m2") {
			t.Fatalf("%q: %v %s", mode, err, block)
		}
	}
}

func TestNextTurnRefreshesRelationship(t *testing.T) {
	for _, tool := range []string{core.ToolEdit, core.ToolWrite, "MultiEdit"} {
		t.Run(tool, func(t *testing.T) {
			e := session(t, "m2")
			var buf bytes.Buffer
			e.diagnostics = &buf
			msgs := []core.Message{core.NewUserText("CheckoutHandler confidentialprompt")}
			turn := func(want, absent string) int64 {
				t.Helper()
				block, err := e.Assemble(t.Context(), msgs)
				if err != nil || !strings.Contains(block, want) || strings.Contains(block, absent) {
					t.Fatalf("%v %s", err, block)
				}
				var d diagnostic
				if err := json.Unmarshal(buf.Bytes(), &d); err != nil || d.Retriever != "m2" || d.Fallback != "" || d.PackTokens != tokens.Estimate(block) || d.GraphCandidates == 0 || d.LexicalCandidates == 0 || !slices.Contains(d.EdgeKinds, "calls") {
					t.Fatalf("diagnostics %s %v", buf.String(), err)
				}
				for _, bad := range []string{"secret", "CheckoutHandler", "confidentialprompt", ".go", e.root} {
					if strings.Contains(buf.String(), bad) {
						t.Fatal("sensitive diagnostics")
					}
				}
				buf.Reset()
				return d.Epoch
			}
			before := turn("old-secret", "new-secret")
			p := filepath.Join(e.root, "api.go")
			info, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, e.root, "api.go", "package p\nfunc CheckoutHandler(){ Sanitize() }")
			if err := os.Chtimes(p, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			call := toolUse("id", tool, map[string]string{"file_path": p})
			e.Observe(t.Context(), *call.ToolUse, "", true)
			if len(e.pending) != 0 {
				t.Fatal("failed tool queued")
			}
			e.Observe(t.Context(), *call.ToolUse, "", false)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if block, err := e.Assemble(ctx, msgs); !errors.Is(err, context.Canceled) || block != "" || len(e.pending) != 1 {
				t.Fatalf("cancel: %s %v", block, err)
			}
			buf.Reset()
			if turn("new-secret", "old-secret") <= before {
				t.Fatal("epoch did not advance")
			}
		})
	}
}

func TestRuntimeGraphFailure(t *testing.T) {
	for _, stmt := range []string{"DROP TABLE edges", "UPDATE refs SET kind='private-corrupt-value'"} {
		t.Run(stmt, func(t *testing.T) {
			e := session(t, "m2")
			if _, err := e.Sync(t.Context()); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", filepath.Join(e.root, index.DefaultPath))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			exec := func(stmt string) {
				t.Helper()
				if _, err := db.Exec(stmt); err != nil {
					t.Fatal(err)
				}
			}
			exec(stmt)
			msgs := []core.Message{core.NewUserText("CheckoutHandler")}
			var buf bytes.Buffer
			e.diagnostics = &buf
			block, err := e.Assemble(t.Context(), msgs)
			if err != nil || !strings.Contains(block, "CheckoutHandler") || strings.Contains(block, "old-secret") || strings.Contains(buf.String(), "private-corrupt-value") || !strings.Contains(buf.String(), "graph_unavailable") {
				t.Fatalf("%s %s %v", block, buf.String(), err)
			}
		})
	}
}

func TestLockedIndexRetriesPendingWrite(t *testing.T) {
	e := session(t, "m2")
	if _, err := e.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(e.root, index.DefaultPath))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, e.root, "api.go", "package p\nfunc NewHandler(){ Sanitize() }")
	call := toolUse("id", core.ToolWrite, map[string]string{"file_path": "api.go"})
	e.Observe(t.Context(), *call.ToolUse, "", false)
	msgs := []core.Message{core.NewUserText("NewHandler")}
	if block, err := e.Assemble(t.Context(), msgs); err == nil || block != "" || len(e.pending) != 1 {
		t.Fatalf("locked refresh: %s %v", block, err)
	}
	if _, err := db.Exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if block, err := e.Assemble(t.Context(), msgs); err != nil || !strings.Contains(block, "new-secret") || len(e.pending) != 0 {
		t.Fatalf("retry: %s %v", block, err)
	}
}
