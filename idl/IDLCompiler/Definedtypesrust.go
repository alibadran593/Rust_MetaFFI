package IDLCompiler

import (
	"regexp"
	"strings"
	"sync"
)

// i didnt use this file in the idl
var rustDT *rustDefinedTypes

type rustDefinedTypes struct {
	mu    sync.RWMutex
	types map[string]struct{}
}

// Initialize from a Rust source blob (you can pass one file or a concatenation of many files).
func InitRustDefinedTypes(source string) {
	rustDT = newRustDefinedTypes(source)
}

func newRustDefinedTypes(source string) *rustDefinedTypes {
	d := &rustDefinedTypes{types: make(map[string]struct{})}
	d.fillFromRust(source)
	return d
}

// Public helper: is a (normalized) Rust type name defined in this module?
func IsRustDefined(t string) bool {
	if rustDT == nil {
		return false
	}
	name := normalizeForDT(t)
	rustDT.mu.RLock()
	_, ok := rustDT.types[name]
	rustDT.mu.RUnlock()
	return ok
}

// Optionally expose all names (useful for debugging)
func RustDefinedNames() []string {
	if rustDT == nil {
		return nil
	}
	rustDT.mu.RLock()
	defer rustDT.mu.RUnlock()
	out := make([]string, 0, len(rustDT.types))
	for k := range rustDT.types {
		out = append(out, k)
	}
	return out
}

// ---- internals ----

func (d *rustDefinedTypes) fillFromRust(src string) {
	clean := stripRustComments(src)

	// Capture common type definitions (public or private):
	// struct Foo { ... }
	reStruct := regexp.MustCompile(`(?m)^\s*(?:pub\s+)?struct\s+([A-Za-z_]\w*)\b`)
	// enum Bar { ... }
	reEnum := regexp.MustCompile(`(?m)^\s*(?:pub\s+)?enum\s+([A-Za-z_]\w*)\b`)
	// type Alias = ...
	reType := regexp.MustCompile(`(?m)^\s*(?:pub\s+)?type\s+([A-Za-z_]\w*)\s*=`)
	// union Baz { ... }   (rare but valid)
	reUnion := regexp.MustCompile(`(?m)^\s*(?:pub\s+)?union\s+([A-Za-z_]\w*)\b`)
	// trait Qux { ... }   (include if you want trait names to count as "defined types")
	reTrait := regexp.MustCompile(`(?m)^\s*(?:pub\s+)?trait\s+([A-Za-z_]\w*)\b`)

	addMatches := func(re *regexp.Regexp) {
		for _, m := range re.FindAllStringSubmatch(clean, -1) {
			if len(m) > 1 {
				d.add(m[1])
			}
		}
	}

	addMatches(reStruct)
	addMatches(reEnum)
	addMatches(reType)
	addMatches(reUnion)
	addMatches(reTrait) // drop this if you don’t want traits considered “types”
}

func (d *rustDefinedTypes) add(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	d.mu.Lock()
	d.types[name] = struct{}{}
	d.mu.Unlock()
}

// Remove // line comments and /* */ block comments so regex doesn’t match inside comments.
func stripRustComments(s string) string {
	// (?s) -> dot matches newline, (?m) -> ^/$ are per-line
	re := regexp.MustCompile(`(?s)//.*?$|/\*.*?\*/`)
	return re.ReplaceAllString(s, "")
}

func normalizeForDT(t string) string {
	x := strings.TrimSpace(t)
	x = strings.TrimPrefix(x, "&")
	x = strings.TrimPrefix(x, "mut ")
	x = strings.TrimPrefix(x, "&mut ")

	if i := strings.IndexRune(x, '<'); i >= 0 {
		x = x[:i]
	}

	// Handle slices & arrays like &[T], [T; N], Vec<T> stripped above:
	x = strings.TrimSuffix(x, "[]")
	// If path-qualified, keep the last segment
	if strings.Contains(x, "::") {
		parts := strings.Split(x, "::")
		x = parts[len(parts)-1]
	}

	// Finally, collapse whitespace
	return strings.Join(strings.Fields(x), " ")
}
