// Read only public base snapshots and issue text, never patches.
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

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
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		log.Fatal(err)
	}
}
