// Command m2 checks a pair of deterministic reports and writes the quality
// decision. A passing result alone cannot authorize a runtime default change.
package main

import (
	"bytes"
	"crypto/sha256"

	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/eval"
	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

// SHA-256 of sorted, tab-delimited ID, repository and base revision rows.
var manifests = map[string]string{
	"internal":         "8508fa17fabce62cdc153b74b8015952fb45aacaf1d7b851b47deae7a1c01eb2",
	"verified-heldout": "531a1574cdbc02e84b8bea3a0e49f204ca6ebce09fae9426cc1caedf541ff210",
	"fresh-heldout":    "be5d4ba368ecf1ac4ae1c63ca8109f85d85f466ed50d11a181ac7b639988cdb2",
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./eval/m2 first.json repeat.json OR --single report.json")
		os.Exit(2)
	}
	single := os.Args[1] == "--single"
	a, err := os.ReadFile(os.Args[2])
	if err != nil {
		fail(err)
	}
	label := "Single report has"
	if !single {
		label = "Both reports have"
		b, err := os.ReadFile(os.Args[1])
		if err != nil {
			fail(err)
		}
		if !bytes.Equal(a, b) {
			fail(fmt.Errorf("reports differ"))
		}
	}
	var r eval.Report
	if err = json.Unmarshal(a, &r); err != nil {
		fail(err)
	}
	if err = validate(r); err != nil {
		fail(err)
	}
	fmt.Printf("# %s\n\n%d/%d tasks scored. %s SHA-256 `%x`.\n\n", r.Dataset, r.Scored, r.Tasks, label, sha256.Sum256(a))
	if !summary(os.Stdout, r) {
		os.Exit(1)
	}
}

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(2) }

func validate(r eval.Report) error {
	n := map[string]int{"internal": 34, "verified-heldout": 400, "fresh-heldout": 400}[r.Dataset]
	if n == 0 || r.Tasks != n || r.Scored != n || len(r.Skipped) != 0 || len(r.Baselines) != 3 {
		return fmt.Errorf("expected complete paired comparison")
	}
	if r.SchemaVersion != 2 || r.GoldTests || r.Budget != eval.DefaultBudget || r.Tokenizer != tokens.Name || r.Bootstrap != (eval.BootstrapInfo{Seed: eval.DefaultSeed, Resamples: eval.DefaultResamples, Level: .95}) {
		return fmt.Errorf("unexpected protocol")
	}
	for j, name := range []string{"m1", "m2", "m2-no-graph"} {
		arm := r.Baselines[j]
		if arm.Name != name || len(arm.Tasks) != n {
			return fmt.Errorf("expected %s with %d results", name, n)
		}
		var rows strings.Builder
		for i, t := range arm.Tasks {
			fmt.Fprintf(&rows, "%s\t%s\t%s\n", t.ID, t.Repo, t.BaseCommit)
			for _, key := range eval.MetricNames {
				v, ok := t.Metrics[key]
				if key == eval.MFuncR5 || key == eval.MFuncR10 {
					_, defined := r.Baselines[0].Tasks[i].Metrics[eval.MFuncR10]
					if !defined && !ok {
						continue
					}
					if !defined {
						return fmt.Errorf("unpaired functions on %s", t.ID)
					}
				}
				if !ok || v < 0 || (key != eval.MPackTokens && v > 1) || t.RenderedTokens < 0 || float64(t.RenderedTokens) < t.Metrics[eval.MPackTokens] {
					return fmt.Errorf("invalid %s for %s", key, t.ID)
				}
			}
		}
		if fmt.Sprintf("%x", sha256.Sum256([]byte(rows.String()))) != manifests[r.Dataset] {
			return fmt.Errorf("unexpected IDs, repositories or revisions in %s", name)
		}
	}
	return nil
}

func values(b eval.BaselineReport, key, repo string) []float64 {
	var out []float64
	for _, t := range b.Tasks {
		if repo != "" && t.Repo != repo {
			continue
		}
		v, ok := t.Metrics[key]
		if !ok {
			v = math.NaN()
		}
		out = append(out, v)
	}
	return out
}

func summary(w io.Writer, r eval.Report) bool {
	boot := eval.NewBootstrap(r.Scored, r.Bootstrap.Resamples, r.Bootstrap.Seed, r.Bootstrap.Level)
	fmt.Fprintln(w, "Paired changes are M2 minus the named control. Brackets show 95% bootstrap intervals.\n\n| Metric | N | M1 | M2 | Graph off | vs M1 | vs graph off |\n|---|---:|---:|---:|---:|---:|---:|")
	var misses []string
	for _, key := range eval.MetricNames {
		a, b, c := values(r.Baselines[0], key, ""), values(r.Baselines[1], key, ""), values(r.Baselines[2], key, "")
		diff, lo, hi, n := boot.Diff(a, b)
		ab, l, h, _ := boot.Diff(c, b)
		m1, m2, off := boot.Mean(a).Mean, boot.Mean(b).Mean, boot.Mean(c).Mean
		fmt.Fprintf(w, "| %s | %d | %.6f | %.6f | %.6f | %+.6f [%+.6f, %+.6f] | %+.6f [%+.6f, %+.6f] |\n", key, n, m1, m2, off, diff, lo, hi, ab, l, h)
		if !passes(r.Dataset, key, n, diff, lo, m1, m2) {
			misses = append(misses, key)
		}
	}
	var repos []string
	maxTokens := 0
	for _, t := range r.Baselines[1].Tasks {
		repos = append(repos, t.Repo)
		maxTokens = max(maxTokens, t.RenderedTokens)
	}
	if maxTokens > r.Budget {
		misses = append(misses, "rendered cap")
	}
	fmt.Fprintf(w, "\nPeak rendered M2 pack was %d estimated tokens.\n\n", maxTokens)
	slices.Sort(repos)
	fmt.Fprintln(w, "| Repository | Tasks | M1 file R@5 | M2 file R@5 | Change [95% CI] |\n|---|---:|---:|---:|---:|")
	for _, repo := range slices.Compact(repos) {
		a, b := values(r.Baselines[0], eval.MFileR5, repo), values(r.Baselines[1], eval.MFileR5, repo)
		bs := eval.NewBootstrap(len(a), r.Bootstrap.Resamples, r.Bootstrap.Seed, .95)
		d, l, h, n := bs.Diff(a, b)
		fmt.Fprintf(w, "| %s | %d | %.4f | %.4f | %+.4f [%+.4f, %+.4f] |\n", repo, n, bs.Mean(a).Mean, bs.Mean(b).Mean, d, l, h)
	}
	var wins, losses int
	var best, worst float64
	for i, a := range r.Baselines[0].Tasks {
		delta := r.Baselines[1].Tasks[i].Metrics[eval.MFileR5] - a.Metrics[eval.MFileR5]
		if delta > 0 {
			wins++
		}
		if delta < 0 {
			losses++
		}
		best = max(best, delta)
		worst = min(worst, delta)
	}
	fmt.Fprintf(w, "\nFile recall@5 improved on %d tasks, fell on %d and tied on %d. Largest gain %+.4f, largest loss %+.4f.\n", wins, losses, r.Scored-wins-losses, best, worst)
	if len(misses) > 0 {
		fmt.Fprintf(w, "\n**Missed criteria** — %s. Keep M2 experimental.\n", strings.Join(misses, ", "))
		return false
	}
	fmt.Fprintln(w, "\n**Quality criteria passed for this split.** Runtime and CI checks are separate.")
	return true
}

func passes(dataset, key string, n int, delta, lo, m1, m2 float64) bool {
	if dataset == "internal" {
		return key != eval.MFileR5 || delta >= 0
	}
	switch key {
	case eval.MFileR5:
		return delta >= .03 && lo > 0
	case eval.MFuncR10, eval.MGoldInPack:
		return n > 0 && delta >= 0
	case eval.MPackTokens:
		return m2 <= 1.1*m1
	}
	return true
}
