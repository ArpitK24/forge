package retrieve

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
)

func TestIntent(t *testing.T) {
	for _, tc := range []struct {
		prompt, path string
		want         float64
	}{
		{"fix checkout", "api/checkout.go", 1},
		{"fix checkout", "api/checkout_test.go", .6},
		{"fix checkout", "lib/test/api.py", 1},
		{"fix checkout", "lib/tests/api.py", .6},
		{"fix checkout", "testdata/examples.go", .6},
		{"fix checkout", "docs/checkout.rst", .6},
		{"fix checkout", "docstrings.py", 1},
		{"please update tests", "test_api.py", 1},
		{"fix the failing pytest fixture", "tests/conftest.py", 1},
		{"update README", "README.md", 1},
		{"verify docs", "docs/checkout.rst", 1},
		{"fix `API_test.go`", "api/api_test.go", 1},
		{"edit docs/reference.rst:34", "docs/reference.rst", 1},
		{"contest entries", "pkg/tests/demo.go", .6},
	} {
		if got := queryIntent(tc.prompt).weight(tc.path); got != tc.want {
			t.Errorf("%s / %s: got %f", tc.prompt, tc.path, got)
		}
	}
}

func TestIntentRanksAndPacks(t *testing.T) {
	tr := index.Traversal{Hits: []index.Hit{
		{Kind: "func", ChunkID: 1, Path: "app_test.go", Name: "TestCharge", Score: 10, Start: 2, End: 2},
		{Kind: "func", ChunkID: 2, Path: "app.go", Name: "Charge", Score: 9, Start: 2, End: 2},
	}}
	read := func(p string) (string, bool) {
		if p == "app_test.go" {
			return "package app\nfunc TestCharge() {}", true
		}
		return "package app\nfunc Charge() {}", true
	}
	for _, tc := range []struct {
		prompt   string
		activity map[string]float64
		want     string
	}{
		{"fix charge", nil, "app.go"},
		{"fix charge tests", nil, "app_test.go"},
		{"fix charge", map[string]float64{"app_test.go": 1}, "app_test.go"},
	} {
		r := hybrid(tr, nil, tc.activity, 8192, packSource{read: read}, nil, queryIntent(tc.prompt))
		if len(r.Files) != 2 || r.Files[0] != tc.want || !strings.HasPrefix(r.Symbols[0], tc.want+"::") || !reflect.DeepEqual(r.Pack.Files, r.Files) {
			t.Fatalf("%s: %+v", tc.prompt, r)
		}
	}
}
