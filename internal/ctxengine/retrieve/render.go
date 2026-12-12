package retrieve

import (
	"fmt"
	"math"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

// RenderPack is shared with the runtime so changes to the envelope
// cannot silently invalidate the M2 allocator's overhead estimate.
func RenderPack(turn, budget int, p Pack) string {
	if p.Text == "" {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<forge-context turn=%d budget=%d tokens=%d>\n", turn, budget, p.Tokens)
	b.WriteString("Repository context ranked for this task by Forge's context engine. ")
	b.WriteString("Excerpts may be partial (\"...\" marks elided code) and can be stale after edits; Read a file before editing it.\n")
	b.WriteString(p.Text)
	b.WriteString("</forge-context>")
	return b.String()
}

// Reserve enough bytes for any positive turn number and any pack size
// up to budget. The sentinel forces nonempty rendering and is removed.
func contentBudget(budget int) int {
	if budget <= 0 {
		return 0
	}
	overhead := len(RenderPack(math.MaxInt, budget, Pack{Text: "x", Tokens: budget})) - 1
	return max(0, budget-tokens.EstimateBytes(overhead))
}
