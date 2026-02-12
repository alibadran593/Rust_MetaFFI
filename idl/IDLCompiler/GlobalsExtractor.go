package IDLCompiler

import (
	"regexp"
	"strings"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

// --------------------------------------------------------------------
// ExtractGlobals (Rust)
// Mirrors the Go ExtractGlobals logic, adapted to Rust syntax.
//
// - Constants:  pub const NAME: Type = ...
//   -> Getter only (no setter)
//
// - Variables:  pub static NAME: Type = ...
//               pub static mut NAME: Type = ...
//   -> Getter + Setter
//
// Alias behavior is mirrored best-effort:
// - If "underlying" != "surface type" (after stripping &, mut, etc.) we set alias.
// - Otherwise alias remains empty.
// --------------------------------------------------------------------
func ExtractGlobals(source string, metaffiGuestLib string) []*IDL.GlobalDefinition {

	globalsDefs := make([]*IDL.GlobalDefinition, 0)

	//------------------------------------------------------------------
	// 1) Public constants: pub const NAME: Type = ...
	//------------------------------------------------------------------
	reConst := regexp.MustCompile(`(?m)^\s*pub\s+const\s+([A-Z_][A-Z0-9_]*)\s*:\s*([^=;]+)`)
	for _, m := range reConst.FindAllStringSubmatch(source, -1) {
		name := strings.TrimSpace(m[1])
		typeStr := strings.TrimSpace(m[2])

		under := underlyingLocal(typeStr)
		var alias string
		// mirror Go idea: alias when underlying != surface
		if strings.TrimSpace(under) != strings.TrimSpace(typeStr) {
			alias = normalizeAliasLocal(typeStr)
		}

		global := IDL.NewGlobalDefinitionWithAlias(	
			name,
			rustTypeToMFFI(under),
			alias,
			"Get"+name,
			"", // const -> no setter
		)

		// entity path (getter only)
		global.Getter.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
		global.Getter.SetEntityPath("entrypoint_function", "EntryPoint_"+global.Getter.Name)

		globalsDefs = append(globalsDefs, global)
	}

	//------------------------------------------------------------------
	// 2) Public statics: pub static NAME: Type = ...   (immutable)
	//                     pub static mut NAME: Type = ... (mutable)
	//------------------------------------------------------------------
	reStatic := regexp.MustCompile(`(?m)^\s*pub\s+static(?:\s+mut)?\s+([A-Za-z_][A-Za-z0-9_]*)\s*:\s*([^=;]+)`)
	for _, m := range reStatic.FindAllStringSubmatch(source, -1) {
		name := strings.TrimSpace(m[1])
		typeStr := strings.TrimSpace(m[2])

		under := underlyingLocal(typeStr)
		var alias string
		if strings.TrimSpace(under) != strings.TrimSpace(typeStr) {
			alias = normalizeAliasLocal(typeStr)
		}

		global := IDL.NewGlobalDefinitionWithAlias(
			name,
			rustTypeToMFFI(under),
			alias,			
			"Get"+name,
			"Set"+name, // static -> getter + setter
		)
		globalsDefs = append(globalsDefs, global)

		// entity paths
		global.Getter.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
		global.Getter.SetEntityPath("entrypoint_function", "EntryPoint_"+global.Getter.Name)
		global.Setter.SetEntityPath("metaffi_guest_lib", metaffiGuestLib)
		global.Setter.SetEntityPath("entrypoint_function", "EntryPoint_"+global.Setter.Name)
	}

	return globalsDefs
}

// --------------------------------------------------------------------
// local helpers (kept minimal; same style as used in the Functions file)
// --------------------------------------------------------------------

// remove refs/mut for "underlying" comparison (Rust-style)
func underlyingLocal(t string) string {
	x := strings.TrimSpace(t)
	x = strings.TrimPrefix(x, "&")
	x = strings.TrimPrefix(x, "mut ")
	// drop lifetime marker like &'a -> &
	x = strings.ReplaceAll(x, "&'", "&")
	return x
}

// normalize alias: strip crate/self/super and trim []s/spaces
func normalizeAliasLocal(t string) string {
	x := strings.TrimSpace(t)
	x = strings.TrimPrefix(x, "&")
	x = strings.TrimPrefix(x, "mut ")
	for _, p := range []string{"crate::", "self::", "super::"} {
		if strings.HasPrefix(x, p) {
			x = strings.TrimPrefix(x, p)
			break
		}
	}
	x = strings.ReplaceAll(x, "[]", "")
	return strings.Join(strings.Fields(x), " ")
}
