package main

import (
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/eval"
)

func TestSampleExcludesOverlap(t *testing.T) {
	task := func(id, commit, q string) eval.Task {
		return eval.Task{ID: id, Repo: "p/q", BaseCommit: commit, ProblemStatement: q, GoldFiles: []string{"lib.py"}}
	}
	v := []eval.Task{task("1", "a", "issue")}
	pool := []eval.Task{task("1", "b", "new"), task("2", "a", "something"), task("3", "c", " issue "), task("4", "d", "unique"), task("5", "d", "other")}
	got, err := sample(pool, v, 1)
	if err != nil || len(got) != 1 || got[0].ID != "4" {
		t.Fatalf("%v %v", got, err)
	}
	if _, err = sample(pool, v, 2); err == nil {
		t.Fatal("accepted insufficient sample")
	}
}
