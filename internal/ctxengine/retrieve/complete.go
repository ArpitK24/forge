package retrieve

import (
	"fmt"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/tokens"
)

// completeSection keeps the normal single-body cap even with spare budget.
func completeSection(path, source string, otherBytes, budget, maxChunk int) string {
	if source == "" || tokens.EstimateBytes(len(source)) > maxChunk {
		return ""
	}
	if !strings.HasSuffix(source, "\n") {
		source += "\n"
	}
	header := fmt.Sprintf("=== %s ===\n-- file L1-%d\n", path, strings.Count(source, "\n"))
	if tokens.EstimateBytes(len(source)) > maxChunk || tokens.EstimateBytes(otherBytes+len(header)+len(source)) > budget {
		return ""
	}
	return header + source
}
