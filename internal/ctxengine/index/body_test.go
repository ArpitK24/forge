package index

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestBodyLayout(t *testing.T) {
	var s Store
	for p, src := range map[string]string{
		"a.go": "package x\nfunc A() int { return 1 }\n",
		"a.py": "import os\nclass A:\n    def f(self):\n        return 1",
		"a.md": strings.Repeat("line\n", WindowLines+1),
	} {
		for _, input := range []string{src, src, strings.ReplaceAll(src, "1", "2"), src} {
			lookup := s.Bodies(p, input)
			for _, c := range Chunks(p, []byte(input)) {
				h := Hit{Start: c.Start, Name: c.Name, Kind: c.Kind}
				if got, ok := lookup(h); !ok || got != c.Text {
					t.Fatalf("%s: got %q want %q", p, got, c.Text)
				}
			}
			if _, ok := lookup(Hit{Name: "missing"}); ok {
				t.Fatal("unexpected match")
			}
		}
		for _, c := range s.bodies.files[p].spans {
			if c.Text != "" || c.Signature != "" {
				t.Fatal("retained source")
			}
		}
	}
	if _, ok := s.Bodies("a.go", "")(Hit{Start: 1, Kind: KindHeader}); ok {
		t.Fatal("stale body")
	}
	for i := 0; i <= maxBodyFiles; i++ {
		s.Bodies(fmt.Sprint(i), "hello")
	}
	if len(s.bodies.files) > maxBodyFiles {
		t.Fatal("unbounded cache")
	}
}

func TestConcurrentBodyReads(t *testing.T) {
	var s Store
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Go(func() {
			src := fmt.Sprintf("value %d\n", i)
			for range 20 {
				got, ok := s.Bodies("a.txt", src)(Hit{Start: 1, Kind: KindWindow})
				if !ok || got != src {
					t.Errorf("got %q want %q", got, src)
					return
				}
			}
		})
	}
	wg.Wait()
}
