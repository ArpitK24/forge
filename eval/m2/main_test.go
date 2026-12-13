package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/eval"
	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

func TestThresholds(t *testing.T) {
	for _, c := range []struct {
		key           string
		n             int
		delta, lo, m2 float64
		want          bool
	}{
		{eval.MFileR5, 400, .03, .001, 0, true},
		{eval.MFileR5, 400, .03, 0, 0, false},
		{eval.MFileR5, 400, .029, .01, 0, false},
		{eval.MFuncR10, 0, 0, 0, 0, false},
		{eval.MFuncR10, 390, 0, -.01, 0, true},
		{eval.MGoldInPack, 400, -.001, -.01, 0, false},
		{eval.MPackTokens, 400, 0, 0, 110, true},
		{eval.MPackTokens, 400, 0, 0, 111, false},
	} {
		if passes("verified-heldout", c.key, c.n, c.delta, c.lo, 100, c.m2) != c.want {
			t.Errorf("%+v", c)
		}
	}
}

func TestValidatePins(t *testing.T) {
	r := eval.Report{Dataset: "internal", Scored: 34, Tasks: 34, SchemaVersion: 2, Budget: 8192, Tokenizer: tokens.Name, Bootstrap: eval.BootstrapInfo{Resamples: 2000, Seed: 20261108, Level: .95}}
	f, err := os.Open("../tasks/internal.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tasks, err := eval.DecodeTasks(f)
	if err != nil {
		t.Fatal(err)
	}
	var rows strings.Builder
	for _, task := range tasks {
		fmt.Fprintf(&rows, "%s\t%s\t%s\n", task.ID, task.Repo, task.BaseCommit)
	}
	data := rows.String()
	for _, name := range []string{"m1", "m2", "m2-no-graph"} {
		arm := eval.BaselineReport{Name: name}
		for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
			p := strings.Fields(line)
			row := eval.TaskResult{ID: p[0], Repo: p[1], BaseCommit: p[2], Metrics: map[string]float64{}}
			for _, key := range eval.MetricNames {
				row.Metrics[key] = 0
			}
			arm.Tasks = append(arm.Tasks, row)
		}
		r.Baselines = append(r.Baselines, arm)
	}
	if err := validate(r); err != nil {
		t.Fatal(err)
	}
	r.Scored--
	if validate(r) == nil {
		t.Fatal("accepted missing task")
	}
	r.Scored++
	row := &r.Baselines[1].Tasks[0]
	row.RenderedTokens = 8193
	var report strings.Builder
	if summary(&report, r) {
		t.Fatal("accepted overflow")
	}
	row.BaseCommit = "other"
	if validate(r) == nil {
		t.Fatal("accepted mismatched base commit")
	}
}
