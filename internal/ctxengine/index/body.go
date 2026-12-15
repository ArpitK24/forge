package index

import (
	"crypto/sha256"
	"strings"
	"sync"
)

// BodyLookup resolves a hit against one current read of a file.
type BodyLookup func(Hit) (string, bool)

type bodyLayout struct {
	digest [sha256.Size]byte
	spans  []Chunk
}

// Keep a small working set per session, independent of graph generations.
// A change to one file need not invalidate every other file's layout.
type bodyCache struct {
	mu    sync.Mutex
	files map[string]bodyLayout
}

const maxBodyFiles = 64
const maxBodySpans = 256

// Bodies checks the exact current bytes even if size, mtime or index epoch
// did not change. The store retains no file text or signatures. Only the
// per-request closure holds source lines. A nil store uses the M1 path.
func (s *Store) Bodies(p, text string) BodyLookup {
	if s == nil || len(text) > 1<<20 {
		return uncached(Chunks(p, []byte(text)))
	}
	digest := sha256.Sum256([]byte(text))
	cache := &s.bodies
	cache.mu.Lock()
	cached, ok := cache.files[p]
	cache.mu.Unlock()
	if ok && cached.digest == digest {
		lines := strings.Split(text, "\n")
		return func(h Hit) (string, bool) {
			for _, c := range cached.spans {
				if matches(c, h) {
					return render(lines, c.Start, c.End, c.Exclude), true
				}
			}
			return "", false
		}
	}
	chunks := Chunks(p, []byte(text))
	if len(chunks) > 0 && len(chunks) <= maxBodySpans {
		spans := make([]Chunk, len(chunks))
		for i, c := range chunks {
			spans[i] = Chunk{Start: c.Start, End: c.End, Kind: c.Kind, Name: strings.Clone(c.Name), Exclude: c.Exclude}
		}
		cache.mu.Lock()
		if cache.files == nil || len(cache.files) >= maxBodyFiles {
			cache.files = make(map[string]bodyLayout)
		}
		cache.files[p] = bodyLayout{digest, spans}
		cache.mu.Unlock()
	}
	return uncached(chunks)
}

func matches(c Chunk, h Hit) bool { return c.Start == h.Start && c.Name == h.Name && c.Kind == h.Kind }

func uncached(chunks []Chunk) BodyLookup {
	return func(h Hit) (string, bool) {
		for _, c := range chunks {
			if matches(c, h) {
				return c.Text, true
			}
		}
		return "", false
	}
}
