// Command fresh prepares an independent confirmation set from SWE-bench
// test after excluding Verified tasks and their base revisions.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/eval"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dir := eval.DefaultCacheDir()
	full := eval.SWEBenchDataset{Name: "full", HFName: "princeton-nlp/SWE-bench", Source: "swe-bench", Rows: 2294}
	p := full.CachePath(dir)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		if _, err = eval.FetchSWEBench(context.Background(), full, dir, nil, os.Stderr); err != nil {
			return err
		}
	}
	rows, err := eval.LoadSWEBench(p, full, nil)
	if err != nil {
		return err
	}
	d := eval.SWEBenchVerified
	verified, err := eval.LoadSWEBench(d.CachePath(dir), d, nil)
	if err != nil {
		return err
	}
	if len(rows) != full.Rows || len(verified) != d.Rows {
		return fmt.Errorf("unexpected dataset sizes")
	}
	tasks, err := sample(rows, verified, 400)
	if err != nil {
		return err
	}
	return eval.EncodeTasks(os.Stdout, tasks)
}

func sample(rows, verified []eval.Task, n int) ([]eval.Task, error) {
	ids, commits, queries := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, t := range verified {
		ids[t.ID] = true
		commits[t.BaseCommit] = true
		queries[strings.TrimSpace(t.ProblemStatement)] = true
	}
	var pool []eval.Task
	for _, t := range rows {
		q := strings.TrimSpace(t.ProblemStatement)
		if ids[t.ID] || commits[t.BaseCommit] || queries[q] || q == "" || len(t.GoldFiles) == 0 {
			continue
		}
		pool = append(pool, t)
		ids[t.ID] = true
		commits[t.BaseCommit] = true
		queries[q] = true
	}
	if len(pool) < n {
		return nil, fmt.Errorf("insufficient independent tasks")
	}
	want := map[string]bool{}
	for _, id := range eval.DevSplit(pool, n, 20261213) {
		want[id] = true
	}
	var out []eval.Task
	for _, t := range pool {
		if want[t.ID] {
			out = append(out, t)
		}
	}
	return out, nil
}
