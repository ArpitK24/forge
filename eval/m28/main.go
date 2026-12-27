// Read only public base snapshots and issue text, never patches.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/index"
	"github.com/ArpitK24/forge/internal/ctxengine/retrieve"
)

func main() {
	b, err := os.ReadFile(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	c, err := retrieve.NewCorpus(retrieve.DirSnapshot(os.Args[1]))
	if err != nil {
		log.Fatal(err)
	}
	views := map[string]view{}
	out := map[string]string{"none": ""}
	for _, name := range []string{"m1", "m2"} {
		engine, err := retrieve.New(name)
		if err != nil {
			log.Fatal(err)
		}
		r, err := engine.Retrieve(context.Background(), c, retrieve.Query{ProblemStatement: string(b)}, 8192)
		if err != nil {
			log.Fatal(err)
		}
		out[name] = r.Pack.Text
		if os.Getenv("LINE_EVAL") == "1" {
			views[name] = numbered(c, r.Pack.Text)
			if os.Getenv("PATH_EVAL") == "1" {
				views[name+"Extra"] = missingBodies(c, r.Files, r.Symbols, views[name])
			}
		}
	}
	if len(views) != 0 {
		data, err := json.Marshal(views)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(os.Args[2]+".lines", data, 0600); err != nil {
			log.Fatal(err)
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		log.Fatal(err)
	}
}

type view struct {
	Text    string
	Digests map[string]string
	Spans   map[string][][2]int
}

// Consume whole bodies using the original index. A header-like comment in a
// source body must never create a new editable file or range.
func numbered(c *retrieve.Corpus, pack string) view {
	v := view{Digests: map[string]string{}, Spans: map[string][][2]int{}}
	var b strings.Builder
	var path string
	var chunks []index.Chunk
	for pack != "" {
		head, tail, ok := strings.Cut(pack, "\n")
		if !ok {
			log.Fatal("truncated pack")
		}
		pack = tail
		b.WriteString(head + "\n")
		if strings.HasPrefix(head, "=== ") && strings.HasSuffix(head, " ===") {
			path = strings.TrimSuffix(strings.TrimPrefix(head, "=== "), " ===")
			if !c.Has(path) {
				log.Fatal("missing source")
			}
			src := []byte(c.Content(path))
			v.Digests[path] = fmt.Sprintf("%x", sha256.Sum256(src))
			chunks = index.Chunks(path, src)
			continue
		}
		if strings.HasPrefix(head, "L") && strings.Contains(head, ": ") {
			continue // Signatures remain read-only.
		}
		matched := false
		for _, ch := range chunks {
			label := ch.Name
			if label == "" {
				label = ch.Kind
			}
			if head != fmt.Sprintf("-- %s L%d-%d", label, ch.Start, ch.End) || !strings.HasPrefix(pack, ch.Text) {
				continue
			}
			body := ch.Text
			pack = pack[len(body):]
			start := ch.Start
			for _, gap := range ch.Exclude {
				if start < gap.Start {
					v.Spans[path] = append(v.Spans[path], [2]int{start, gap.Start - 1})
				}
				start = gap.End + 1
			}
			if start <= ch.End {
				v.Spans[path] = append(v.Spans[path], [2]int{start, ch.End})
			}
			gap := 0
			for n := ch.Start; n <= ch.End; n++ {
				line, rest, found := strings.Cut(body, "\n")
				if !found {
					log.Fatal("missing body line")
				}
				body = rest
				if gap < len(ch.Exclude) && n == ch.Exclude[gap].Start {
					b.WriteString(line + "\n")
					n = ch.Exclude[gap].End
					gap++
				} else {
					fmt.Fprintf(&b, "%d|%s\n", n, line)
				}
			}
			if body != "" {
				log.Fatal("extra body lines")
			}
			matched = true
			break
		}
		if !matched {
			log.Fatal("unverified pack section")
		}
	}
	v.Text = b.String()
	return v
}

// Collect bounded alternatives only from files ranked by this retriever.
// Scoring metadata and test patches have not been loaded into the snapshot.
func missingBodies(c *retrieve.Corpus, files, symbols []string, shown view) view {
	rank := make(map[string]int)
	for i, id := range symbols {
		if _, exists := rank[id]; !exists {
			rank[id] = i
		}
	}
	var pack strings.Builder
	seen := make(map[string]bool)
	for _, path := range files[:min(len(files), 20)] {
		if seen[path] || len(shown.Spans[path]) > 0 || !strings.HasPrefix(path, os.Getenv("PROJECT")+"/") ||
			!strings.HasSuffix(path, ".py") || strings.Contains(path, "/tests/") || !c.Has(path) {
			continue
		}
		seen[path] = true
		best := len(symbols)
		var body string
		for _, ch := range index.Chunks(path, []byte(c.Content(path))) {
			i, ok := rank[ch.SymbolID(path)]
			if !ok || i >= best || ch.Name == "" || len(ch.Text) > 4096 || ch.Text == "" {
				continue
			}
			best = i
			body = fmt.Sprintf("=== %s ===\n-- %s L%d-%d\n%s", path, ch.Name, ch.Start, ch.End, ch.Text)
		}
		if pack.Len()+len(body) <= 8192 {
			pack.WriteString(body)
		}
	}
	return numbered(c, pack.String())
}
