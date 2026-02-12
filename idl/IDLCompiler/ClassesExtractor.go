package IDLCompiler

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

// Keep everything public for now (same behavior as before)
func IsPublic(string) bool { return true }

// Forwarders used by other files
func normalizeRustAlias(t string) string { return normalizeAliasLocal(t) }
func countDimensions(t string) int       { return countDimsLocal(t) }

/* -------------------- SMALL HELPERS -------------------- */

// Count array "dimensions" based on Vec<> and [] usage.
func countDimsLocal(t string) int {
	return strings.Count(t, "Vec<") + strings.Count(t, "[]")
}

// Split on a delimiter while ignoring delimiters that are inside
// angle brackets <> or parentheses ()
func splitTopLevelLocal(s string, delim rune) []string {
	var parts []string
	levelA, levelP := 0, 0
	last := 0
	for i, r := range s {
		switch r {
		case '<':
			levelA++
		case '>':
			if levelA > 0 {
				levelA--
			}
		case '(':
			levelP++
		case ')':
			if levelP > 0 {
				levelP--
			}
		default:
			if r == delim && levelA == 0 && levelP == 0 {
				parts = append(parts, s[last:i])
				last = i + 1
			}
		}
	}
	parts = append(parts, s[last:])
	return parts
}

// Normalize Rust type (trim, remove trailing "{", etc.)
func cleanRustType(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "{")
	s = strings.TrimSpace(s)
	return s
}

// Detect Rust receiver param forms (self, &self, mut self, &mut self)
func isReceiverParam(p string) bool {
	p = strings.TrimSpace(p)
	if p == "self" || p == "&self" || p == "mut self" || p == "&mut self" {
		return true
	}
	// handle weird spacing
	p = strings.ReplaceAll(p, " ", "")
	return p == "self" || p == "&self" || p == "mutself" || p == "&mutself"
}

// Parse `name: Type` param (returns ok=false for receiver/invalid)
func parseRustNamedParam(raw string) (name string, typ string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", false
	}
	if isReceiverParam(raw) {
		return "", "", false
	}

	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}

	name = strings.TrimSpace(parts[0])
	typ = strings.TrimSpace(parts[1])
	if name == "" || typ == "" {
		return "", "", false
	}

	return name, typ, true
}

// Parse return type, including tuples: (A, B, C)
func addRustReturnValues(funcDecl *IDL.FunctionDefinition, rustRet string) {
	rustRet = cleanRustType(rustRet)
	if rustRet == "" {
		return
	}

	// tuple return?
	if strings.HasPrefix(rustRet, "(") && strings.HasSuffix(rustRet, ")") {
		inner := strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(rustRet, ")"), "("))
		if inner == "" {
			return
		}
		parts := splitTopLevelLocal(inner, ',')
		for i, p := range parts {
			t := strings.TrimSpace(p)
			if t == "" {
				continue
			}
			funcDecl.AddReturnValues(IDL.NewArgArrayDefinitionWithAlias(
				fmt.Sprintf("ret%d", i),
				rustTypeToMFFI(t),
				countDimensions(t),
				normalizeRustAlias(t),
			))
		}
		return
	}

	// single return
	funcDecl.AddReturnValues(IDL.NewArgArrayDefinitionWithAlias(
		"ret",
		rustTypeToMFFI(rustRet),
		countDimensions(rustRet),
		normalizeRustAlias(rustRet),
	))
}

// --------------------------------------------------------------------
// Classes map (same role as in GoIDLCompiler)
// --------------------------------------------------------------------

var classes map[string]*IDL.ClassDefinition

func init() {
	classes = make(map[string]*IDL.ClassDefinition)
}

// --------------------------------------------------------------------
// LoadClasses: parses Rust source using regex, extracts structs + impls
// --------------------------------------------------------------------

func LoadClasses(source string, metaffiGuestLib string) {

	//------------------------------------------------------------------
	// 1. Extract struct declarations (Rust "struct Name { ... }")
	//------------------------------------------------------------------
	structRegex := regexp.MustCompile(`(?m)^\s*pub\s*struct\s+(\w+)|(?m)^\s*struct\s+(\w+)`)
	structMatches := structRegex.FindAllStringSubmatch(source, -1)

	for _, match := range structMatches {
		className := match[1]
		if className == "" {
			className = match[2]
		}
		if className == "" {
			continue
		}

		// Don't overwrite if already exists (important when ParseIDL calls LoadClasses multiple times)
		if _, exists := classes[className]; exists {
			continue
		}

		cls := IDL.NewClassDefinition(className)
		cls.Comment = extractDocCommentAbove(source, className)
		classes[className] = cls
	}

	//------------------------------------------------------------------
	// 2. Extract struct fields
	//------------------------------------------------------------------
	for className, cls := range classes {
		fieldBlock := extractStructBody(source, className)
		if fieldBlock == "" {
			continue
		}

		fieldRegex := regexp.MustCompile(`(?m)^\s*(pub\s+)?(\w+)\s*:\s*([^,\n]+)`)
		fieldMatches := fieldRegex.FindAllStringSubmatch(fieldBlock, -1)

		for _, fmatch := range fieldMatches {
			fieldName := fmatch[2]
			fieldType := strings.TrimSpace(fmatch[3])

			if !IsPublic(fieldName) {
				continue
			}

			ffiType := rustTypeToMFFI(fieldType)

			fdecl := IDL.NewFieldDefinition(
				cls,
				fieldName,
				ffiType,
				"Get"+strings.Title(fieldName),
				"Set"+strings.Title(fieldName),
				true,
			)

			fdecl.TypeAlias = normalizeRustAlias(fieldType)
			fdecl.Dimensions = countDimensions(fieldType)

			// getter / setter entity paths
			fdecl.Getter.SetTag("receiver_pointer", "true")
			fdecl.Getter.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
			fdecl.Getter.SetEntityPath("entrypoint_function",
				fmt.Sprintf("EntryPoint_%s_%s", cls.Name, fdecl.Getter.Name))

			fdecl.Setter.SetTag("receiver_pointer", "true")
			fdecl.Setter.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
			fdecl.Setter.SetEntityPath("entrypoint_function",
				fmt.Sprintf("EntryPoint_%s_%s", cls.Name, fdecl.Setter.Name))

			cls.AddField(fdecl)
		}
	}

	//------------------------------------------------------------------
	// 3. Extract methods + constructors from impl blocks (brace-aware)
	//------------------------------------------------------------------

	// We only look for: impl TypeName { ... }
	// (for v1 we ignore generic impls like impl<T> Type<T> etc.)
	implStartRegex := regexp.MustCompile(`(?m)impl\s+([A-Za-z_][A-Za-z0-9_]*)[^{]*\{`)
	implMatches := implStartRegex.FindAllStringSubmatchIndex(source, -1)

	for _, m := range implMatches {
		if len(m) < 4 {
			continue
		}
		// indices for whole "impl TypeName {" match
		matchStart := m[0]
		matchEnd := m[1]
		// indices for captured class name
		classNameStart := m[2]
		classNameEnd := m[3]

		className := source[classNameStart:classNameEnd]

		cls, found := classes[className]
		if !found {
			continue
		}

		// find the '{' that starts the impl body within this match
		segment := source[matchStart:matchEnd]
		braceRel := strings.Index(segment, "{")
		if braceRel < 0 {
			continue
		}
		openBraceIdx := matchStart + braceRel

		// use shared helper from functions_extractor.go
		closeBraceIdx := findMatchingBrace(source, openBraceIdx)
		if closeBraceIdx < 0 {
			continue
		}

		body := source[openBraceIdx+1 : closeBraceIdx]

		// Method pattern (allows attributes & pub ...)
		methodRegex := regexp.MustCompile(
			`(?m)(?:#\[[^\]]*\]\s*)*(?:pub(?:\([^)]*\))?\s+)?fn\s+(\w+)\s*\(([^)]*)\)\s*(?:->\s*([^{\n]+))?`,
		)
		methodMatches := methodRegex.FindAllStringSubmatch(body, -1)

		for _, mm := range methodMatches {
			if len(mm) < 4 {
				continue
			}
			methodName := mm[1]
			paramsRaw := strings.TrimSpace(mm[2])
			retTypeRaw := strings.TrimSpace(mm[3])

			if !IsPublic(methodName) && methodName != "new" {
				continue
			}

			// Clean return type
			retType := cleanRustType(retTypeRaw)
			if retType == "Self" {
				retType = className
			}

			//------------------------------------------------------
			// Constructor detection: fn new(...) -> Self / ClassName
			//------------------------------------------------------
			if methodName == "new" && (retType == className || retType == "") {
				ctor := IDL.NewConstructorDefinition(methodName)
				ctor.Comment = extractDocCommentAbove(body, methodName)

				// parse params (skip self forms)
				if paramsRaw != "" {
					paramList := splitTopLevelLocal(paramsRaw, ',')
					for _, raw := range paramList {
						raw = strings.TrimSpace(raw)
						if raw == "" || isReceiverParam(raw) {
							continue
						}

						pname, ptype, ok := parseRustNamedParam(raw)
						if !ok {
							continue
						}

						ctor.AddParameter(IDL.NewArgArrayDefinitionWithAlias(
							pname,
							rustTypeToMFFI(ptype),
							countDimensions(ptype),
							normalizeRustAlias(ptype),
						))
					}
				}

				ctor.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
				ctor.SetEntityPath("entrypoint_function",
					fmt.Sprintf("EntryPoint_%s_%s", cls.Name, ctor.Name))

				cls.AddConstructor(ctor)
				continue
			}

			//------------------------------------------------------
			// Normal method (e.g. sum(&self) -> i32)
			//------------------------------------------------------
			funcDecl := IDL.NewFunctionDefinition(methodName)
			funcDecl.Comment = extractDocCommentAbove(body, methodName)

			// parse params (skip self forms)
			if paramsRaw != "" {
				paramList := splitTopLevelLocal(paramsRaw, ',')
				for _, raw := range paramList {
					raw = strings.TrimSpace(raw)
					if raw == "" || isReceiverParam(raw) {
						continue
					}

					pname, ptype, ok := parseRustNamedParam(raw)
					if !ok {
						continue
					}

					funcDecl.AddParameter(IDL.NewArgArrayDefinitionWithAlias(
						pname,
						rustTypeToMFFI(ptype),
						countDimensions(ptype),
						normalizeRustAlias(ptype),
					))
				}
			}

			// return type(s)
			if retTypeRaw != "" {
				addRustReturnValues(funcDecl, retTypeRaw)
			}

			methDecl := IDL.NewMethodDefinitionWithFunction(cls, funcDecl, true)
			methDecl.SetTag("receiver_pointer", "true")
			methDecl.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
			methDecl.SetEntityPath("entrypoint_function",
				fmt.Sprintf("EntryPoint_%s_%s", cls.Name, methDecl.Name))

			cls.AddMethod(methDecl)
		}
	}

	//------------------------------------------------------------------
	// 4. Finalize releasers (like Go version)
	//------------------------------------------------------------------
	for _, c := range classes {
		c.Releaser.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
		c.Releaser.SetEntityPath("entrypoint_function",
			fmt.Sprintf("EntryPoint_%s_%s", c.Name, c.Releaser.Name))
	}
}

// --------------------------------------------------------------------
// ExtractClasses: returns slice of all parsed ClassDefinitions
// --------------------------------------------------------------------

func ExtractClasses() []*IDL.ClassDefinition {
	res := make([]*IDL.ClassDefinition, 0, len(classes))
	for _, c := range classes {
		res = append(res, c)
	}
	return res
}

// --------------------------------------------------------------------
// Helper: Extract comment above a given symbol (simple regex scan)
// --------------------------------------------------------------------

func extractDocCommentAbove(src, symbol string) string {
	pattern := fmt.Sprintf(`(?m)//[^\n]*\n\s*(pub\s+)?(struct|fn)\s+%s`, regexp.QuoteMeta(symbol))
	re := regexp.MustCompile(pattern)
	match := re.FindStringSubmatch(src)
	if len(match) > 0 {
		lines := strings.Split(match[0], "\n")
		comments := make([]string, 0)
		for _, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), "//") {
				comments = append(comments, strings.TrimPrefix(strings.TrimSpace(l), "//"))
			}
		}
		return strings.Join(comments, "\n")
	}
	return ""
}

// --------------------------------------------------------------------
// Helper: extract struct body content
// --------------------------------------------------------------------

func extractStructBody(src, structName string) string {
	re := regexp.MustCompile(fmt.Sprintf(`(?s)struct\s+%s\s*\{(.*?)\}`, regexp.QuoteMeta(structName)))
	match := re.FindStringSubmatch(src)
	if len(match) > 1 {
		return match[1]
	}
	return ""
}
