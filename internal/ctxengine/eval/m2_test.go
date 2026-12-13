package eval

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/retrieve"
)

func TestVerifiedHeldout(t *testing.T) {
	dev := map[string]bool{}
	var rows []Task
	for i := range 500 {
		id := fmt.Sprint(i)
		rows = append(rows, Task{ID: id, Repo: "x/y", BaseCommit: "base", ProblemStatement: "bug"})
		if i%5 == 0 {
			dev[id] = true
		}
	}
	out, err := heldout(rows, dev)
	if err != nil || len(out) != 400 {
		t.Fatalf("heldout: %v %d", err, len(out))
	}
	for _, row := range out {
		if dev[row.ID] {
			t.Fatal("dev task leaked")
		}
	}
	if _, err = heldout(rows[1:], dev); err == nil {
		t.Fatal("accepted incomplete cache")
	}
	rows[0].ID = "unknown"
	if _, err = heldout(rows, dev); err == nil {
		t.Fatal("accepted missing dev ID")
	}
	rows[0].ID = rows[1].ID
	if _, err = heldout(rows, dev); err == nil {
		t.Fatal("accepted duplicate task")
	}
}

func TestM2PairedIndex(t *testing.T) {
	tasks, src := syntheticTasks()
	tasks = tasks[:4]
	src["o/r@base"] = retrieve.MapSnapshot{
		"internal/x/x.go": goBase, "pkg/mod.py": pyBase,
		"handler.go": "package p\nfunc CheckoutHandler(){ Validate() }",
		"svc.go":     "package p\nfunc Validate(){println(123)}",
	}
	tasks = append(tasks, Task{ID: "graph", Repo: "o/r", BaseCommit: "base", ProblemStatement: "CheckoutHandler", GoldFiles: []string{"svc.go"}})
	cfg := RunConfig{Baselines: []string{"m1", "m2", "m2-no-graph"}, Budget: 8192, Jobs: 3, Resamples: 20}
	run := func() *Report {
		t.Helper()
		report, err := Run(t.Context(), tasks, src, cfg)
		if err != nil || report.Scored != len(tasks) {
			t.Fatalf("run: %v %+v", err, report)
		}
		return report
	}
	first := run()
	if first.SchemaVersion != 2 || first.Baselines[2].Name != "m2-no-graph" {
		t.Fatal("missing comparison")
	}
	for i, want := range []float64{0, 1, 0} {
		row := first.Baselines[i].Tasks[0]
		if row.ID != "graph" || row.Metrics[MGoldInPack] != want || row.RenderedTokens <= 0 || row.RenderedTokens > 8192 || row.BaseCommit != "base" {
			t.Fatalf("arm %d: %+v", i, row)
		}
	}
	cfg.Jobs = 1
	a, err := MarshalReport(first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := MarshalReport(run())
	if err != nil || !bytes.Equal(a, b) {
		t.Fatalf("not repeatable: %v", err)
	}
	cfg.Baselines = cfg.Baselines[:2]
	original := run()
	for i, arm := range original.Baselines {
		if !reflect.DeepEqual(first.Baselines[i].Aggregate, arm.Aggregate) {
			t.Fatalf("shared index changed %s", arm.Name)
		}
	}
}
