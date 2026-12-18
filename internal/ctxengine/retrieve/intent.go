package retrieve

import (
	"path"
	"strings"
	"unicode"
)

// A bug report often shares vocabulary with a usage example or test
// even when its implementation is in another file. Keep those candidates
// searchable, with full weight when the request or recent work names them.
type intent struct {
	tests, docs bool
	words       map[string]bool
	methods     map[string]bool
}

func queryIntent(prompt string) intent {
	q := intent{words: map[string]bool{}}
	for _, word := range strings.FieldsFunc(strings.ToLower(prompt), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.' && r != '-'
	}) {
		word = strings.Trim(word, ".")
		q.words[word] = true
		// Keep receiver and method together for pkg.Receiver.Method.
		// A qualified reference must not promote every same-named method.
		if end := strings.LastIndexByte(word, '.'); end > 0 {
			start := strings.LastIndexByte(word[:end], '.') + 1
			if start < end {
				if q.methods == nil {
					q.methods = make(map[string]bool)
				}
				q.methods[word[start:]] = true
			}
		}
		switch word {
		case "test", "tests", "testing", "pytest", "unittest", "fixtures", "fixture", "coverage", "spec", "specs":
			q.tests = true
		case "doc", "docs", "documentation", "document", "readme", "markdown", "tutorial", "guide", "example", "examples":
			q.docs = true
		}
		if strings.HasPrefix(word, "test_") || strings.HasSuffix(word, "_test") {
			q.tests = true
		}
	}
	return q
}

// Discount supporting material without removing it. Treat singular test/
// as normal source (some libraries provide a public test package).
func (q intent) weight(p string) float64 {
	base := path.Base(p)
	if q.words[strings.ToLower(base)] {
		return 1
	}
	ext := path.Ext(base)
	test := strings.HasSuffix(base, "_test.go") || ext == ".py" && (strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py") || base == "conftest.py")
	doc := ext == ".md" || ext == ".rst" || ext == ".mdx"
	for dir := range strings.SplitSeq(path.Dir(p), "/") {
		switch dir {
		case "tests", "testdata", "__tests__":
			test = true
		case "docs":
			doc = true
		}
	}
	if q.tests && test || q.docs && doc {
		return 1
	}
	if test || doc {
		return .6
	}
	return 1
}
