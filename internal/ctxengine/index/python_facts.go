package index

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ArpitK24/forge/internal/ctxengine/graph"
	"github.com/ArpitK24/forge/internal/ctxengine/symbols"
)

const pyID = `[a-zA-Z_][a-zA-Z_0-9]*`

var (
	pyImport  = regexp.MustCompile(`^(?:from\s+([.\w]+)\s+)?import\s+(.+)$`)
	pyAlias   = regexp.MustCompile(`^(` + pyID + `(?:\.` + pyID + `)*)(?:\s+as\s+(` + pyID + `))?$`)
	pyHeader  = regexp.MustCompile(`^(?:async\s+)?def\s+(` + pyID + `)\s*\(([^()]*)\)\s*(?:->[^:]+)?:(.*)$`)
	pyClass   = regexp.MustCompile(`^class\s+(` + pyID + `)\s*(?:\([^)]*\))?\s*:`)
	pyToken   = regexp.MustCompile(pyID + `(?:\.` + pyID + `)*`)
	pyBinding = regexp.MustCompile(`(?:^|\b(?:for|as|def|class|import)\s+)(` + pyID + `)\s*(?:[:=]|\bin\b|$)`)
)

func pyModule(filename string) string {
	s := strings.TrimSuffix(filename, path.Ext(filename))
	return strings.ReplaceAll(strings.TrimSuffix(s, "/__init__"), "/", ".")
}

// A relative level of one means the current package. Never walk above
// the repository's top-level package.
func pyOrigin(filename, origin string) string {
	if !strings.HasPrefix(origin, ".") {
		return origin
	}
	suffix := strings.TrimLeft(origin, ".")
	level := len(origin) - len(suffix)
	if path.Dir(filename) == "." {
		return ""
	}
	parts := strings.Split(path.Dir(filename), "/")
	if level > len(parts) {
		return ""
	}
	return strings.TrimSuffix(strings.Join(parts[:len(parts)-level+1], ".")+"."+suffix, ".")
}

type pyName struct {
	target    string
	module    bool
	qualified string
}

func pythonFacts(filename string, src []byte, chunks []Chunk, facts []symbolFacts) {
	lines, ok := symbols.PythonCode(src)
	if !ok {
		return
	}
	mod := pyModule(filename)
	env := map[string]pyName{}
	blocked := map[string]bool{}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" || line != strings.TrimLeft(line, " \t") {
			continue
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "def ") || strings.HasPrefix(line, "async def ") {
			if !pyHeader.MatchString(line) {
				return
			}
			continue
		}
		if strings.HasPrefix(line, "class ") {
			if !pyClass.MatchString(line) {
				return
			}
			continue
		}
		m := pyImport.FindStringSubmatch(line)
		if m == nil {
			if v := pyBinding.FindStringSubmatch(line); v != nil {
				blocked[v[1]] = true
			}
			continue
		}
		origin := pyOrigin(filename, m[1])
		if m[1] != "" && origin == "" {
			return
		}
		for part := range strings.SplitSeq(m[2], ",") {
			a := pyAlias.FindStringSubmatch(strings.TrimSpace(part))
			if a == nil {
				return
			}
			name, target := a[2], a[1]
			qualified := ""
			if name == "" {
				name, _, _ = strings.Cut(target, ".")
				if origin == "" {
					qualified = target
				}
			}
			if origin != "" {
				target = origin + "." + target
			}
			if _, dup := env[name]; dup {
				blocked[name] = true
			}
			env[name] = pyName{target, origin == "", qualified}
		}
	}
	for i, c := range chunks {
		if !c.IsSymbol() {
			continue
		}
		if _, collision := env[c.Name]; collision {
			blocked[c.Name] = true
		}
		if !blocked[c.Name] {
			facts[i].key = "py:" + mod + "." + c.Name
		}
	}
	for i, c := range chunks {
		if c.Kind != string(symbols.KindFunc) && c.Kind != string(symbols.KindMethod) {
			continue
		}
		pythonBody(lines, c, mod, env, blocked, &facts[i])
	}
}

func pythonBody(lines []string, c Chunk, mod string, env map[string]pyName, blocked map[string]bool, out *symbolFacts) {
	start := c.Start - 1
	for start < c.End && strings.HasPrefix(strings.TrimSpace(lines[start]), "@") {
		start++
	}
	if start >= c.End {
		return
	}
	header := pyHeader.FindStringSubmatch(strings.TrimSpace(lines[start]))
	if header == nil {
		return
	}
	local := map[string]bool{}
	for param := range strings.SplitSeq(header[2], ",") {
		if id := pyToken.FindString(strings.TrimLeft(param, " *\t")); id != "" {
			local[id] = true
		}
	}
	body := slices.Clone(lines[start:c.End])
	body[0] = strings.Repeat(" ", strings.LastIndex(lines[start], header[3])) + header[3]
	for _, raw := range body {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "def ") || strings.HasPrefix(line, "class ") || strings.HasPrefix(line, "from ") || strings.HasPrefix(line, "import ") {
			return
		}
		for _, m := range pyBinding.FindAllStringSubmatch(line, -1) {
			local[m[1]] = true
		}
	}
	for offset, line := range body {
		for _, span := range pyToken.FindAllStringIndex(line, -1) {
			token := line[span[0]:span[1]]
			root, rest, dotted := strings.Cut(token, ".")
			binding, imported := env[root]
			tail := strings.TrimLeft(line[span[1]:], " \t")
			kind := graph.Calls
			if !strings.HasPrefix(tail, "(") {
				if !imported || strings.TrimSpace(line[:span[0]]) != "return" || strings.TrimSpace(tail) != "" {
					continue
				}
				kind = graph.References
			}
			if strings.HasSuffix(strings.TrimRight(line[:span[0]], " \t"), ".") {
				continue
			}
			key := ""
			if !local[root] && !blocked[root] {
				switch {
				case imported && binding.qualified != "":
					if member, ok := strings.CutPrefix(token, binding.qualified+"."); ok && !strings.Contains(member, ".") {
						key = "py:" + token
					}
				case imported && dotted && !strings.Contains(rest, "."):
					key = "py:" + binding.target + "." + rest
				case imported && !dotted && !binding.module:
					key = "py:" + binding.target
				case !imported && !dotted:
					key = "py:" + mod + "." + root
				}
			}
			out.use(key, kind, start+offset+1, span[0]+1, imported && key != "")
		}
	}
}
