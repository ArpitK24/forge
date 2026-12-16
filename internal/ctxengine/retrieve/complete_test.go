package retrieve

import (
	"strings"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

func TestCompleteSection(t *testing.T) {
	src := "x = 1\n=== b.py ===\nπ = 2"
	want := "=== a.py ===\n-- file L1-3\n" + src + "\n"
	other := 800
	budget := tokens.EstimateBytes(other + len(want))
	capacity := tokens.EstimateBytes(len(src) + 1)
	for _, s := range []string{src, src + "\n"} {
		if got := completeSection("a.py", s, other, budget, capacity); got != want {
			t.Fatalf("source changed: %q", got)
		}
	}
	for _, got := range []string{
		completeSection("a.py", src, other, budget-1, capacity),
		completeSection("a.py", src, other, budget, capacity-1),
		completeSection("a.py", "", other, budget, capacity),
		completeSection("a.py", strings.Repeat("x", 10000), other, budget, capacity),
	} {
		if got != "" {
			t.Fatal("expected original excerpts to be retained")
		}
	}
}
