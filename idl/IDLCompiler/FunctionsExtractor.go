package IDLCompiler

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

func findMatchingBrace(s string, open int) int {
	if open < 0 || open >= len(s) || s[open] != '{' {
		return -1
	}
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func stripImplBlocksBraceAware(src string) string {
	for {
		ix := strings.Index(src, "impl")
		if ix < 0 {
			return src
		}
		openRel := strings.Index(src[ix:], "{")
		if openRel < 0 {
			return src
		}
		open := ix + openRel
		close := findMatchingBrace(src, open)
		if close < 0 {
			return src
		}
		// remove whole impl block
		src = src[:ix] + src[close+1:]
	}
}

// --------------------------------------------------------------------
// ExtractFunctions
// --------------------------------------------------------------------

func ExtractFunctions(source string, metaffiGuestLib string) []*IDL.FunctionDefinition {

	functions := make([]*IDL.FunctionDefinition, 0)
	sourceNoImpl := stripImplBlocksBraceAware(source)
	//------------------------------------------------------------------
	// 1. Match all top-level functions (outside impl blocks)
	//------------------------------------------------------------------
	fnRegex := regexp.MustCompile(`(?m)^\s*pub\s+fn\s+(\w+)\s*\(([^)]*)\)\s*(?:->\s*([^{\n]+))?`)
	fnMatches := fnRegex.FindAllStringSubmatch(sourceNoImpl, -1)

	for _, fn := range fnMatches {

		name := strings.TrimSpace(fn[1])
		params := strings.TrimSpace(fn[2])
		retType := strings.TrimSpace(fn[3])

		if !IsPublic(name) {
			continue
		}

		funcDecl := IDL.NewFunctionDefinition(name)
		funcDecl.Comment = extractDocCommentAbove(source, name)

		//--------------------------------------------------------------
		// 2. Parse parameters
		//--------------------------------------------------------------
		if params != "" {
			paramList := strings.Split(params, ",")
			for i, raw := range paramList {
				raw = strings.TrimSpace(raw)
				if raw == "" {
					continue
				}

				// pattern: name: Type
				parts := strings.Split(raw, ":")
				var pname, ptype string
				if len(parts) == 2 {
					pname = strings.TrimSpace(parts[0])
					ptype = strings.TrimSpace(parts[1])
				} else {
					pname = fmt.Sprintf("p%v", i)
					ptype = "HANDLE"
				}

				// map to MetaFFI
				funcDecl.AddParameter(IDL.NewArgArrayDefinitionWithAlias(
					pname,
					rustTypeToMFFI(ptype),
					countDimensions(ptype),
					normalizeRustAlias(ptype),
				))
			}
		}

		//--------------------------------------------------------------
		// 3. Parse return type
		//--------------------------------------------------------------
		//--------------------------------------------------------------

		if retType != "" {
			retType = strings.TrimSpace(strings.TrimSuffix(retType, "{"))

			// Handle Rust tuple returns: (T1, T2, ...)
			if strings.HasPrefix(retType, "(") && strings.HasSuffix(retType, ")") {
				inner := strings.TrimSpace(retType[1 : len(retType)-1])
				if inner != "" {
					parts := splitTopLevelComma(inner) // IMPORTANT: not strings.Split
					for i, t := range parts {
						t = strings.TrimSpace(t)
						funcDecl.AddReturnValues(IDL.NewArgArrayDefinitionWithAlias(
							fmt.Sprintf("ret%d", i),
							rustTypeToMFFI(t),
							countDimensions(t),
							normalizeRustAlias(t),
						))
					}
				}
			} else {
				// Single return
				funcDecl.AddReturnValues(IDL.NewArgArrayDefinitionWithAlias(
					"ret",
					rustTypeToMFFI(retType),
					countDimensions(retType),
					normalizeRustAlias(retType),
				))
			}
		}

		//--------------------------------------------------------------
		// 4. Set entity paths (always required)
		//--------------------------------------------------------------
		funcDecl.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
		funcDecl.SetEntityPath("entrypoint_function", "EntryPoint_"+funcDecl.Name)

		//--------------------------------------------------------------
		// 5. Detect constructor-like functions

		functions = append(functions, funcDecl)
	}

	return functions
}

// --------------------------------------------------------------------

// --------------------------------------------------------------------
func isConstructorFunctionRust(retType string) *IDL.ClassDefinition {
	if retType == "" {
		return nil
	}

	rType := strings.ReplaceAll(retType, "&", "")
	rType = strings.ReplaceAll(rType, "[", "")
	rType = strings.ReplaceAll(rType, "]", "")
	rType = strings.ReplaceAll(rType, "*", "")
	rType = strings.TrimSpace(rType)

	if cls, found := classes[rType]; found {
		return cls
	}

	return nil
}
func splitTopLevelComma(s string) []string {
	var out []string
	start := 0
	depthParen, depthAngle, depthBracket := 0, 0, 0

	for i, r := range s {
		switch r {
		case '(':
			depthParen++
		case ')':
			if depthParen > 0 {
				depthParen--
			}
		case '<':
			depthAngle++
		case '>':
			if depthAngle > 0 {
				depthAngle--
			}
		case '[':
			depthBracket++
		case ']':
			if depthBracket > 0 {
				depthBracket--
			}
		case ',':
			if depthParen == 0 && depthAngle == 0 && depthBracket == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(s[start:]))
	return out
}
