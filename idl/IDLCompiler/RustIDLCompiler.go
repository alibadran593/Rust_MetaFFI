package IDLCompiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

// --------------------------------------------------------------------
// Keep a placeholder Imports map (mirrors the Go compiler structure).
// Not used by the regex-based Rust extractor right now, but harmless.
// --------------------------------------------------------------------
var Imports map[string]bool

// --------------------------------------------------------------------
type RustIDLCompiler struct{}

// --------------------------------------------------------------------
func NewRustIDLCompiler() *RustIDLCompiler {
	Imports = make(map[string]bool)
	return &RustIDLCompiler{}
}

// --------------------------------------------------------------------
// parseSource: parse a single Rust source string into the provided module
// Mirrors the Go flow: extract globals, load classes+methods, extract functions,
// then add everything to the module.
// --------------------------------------------------------------------
func (r *RustIDLCompiler) parseSource(source string, filePath string, metaFFIGuestLib string, mod *IDL.ModuleDefinition) (bool, error) {
	if source == "" {
		return true, fmt.Errorf("empty source provided to parseSource for %s", filePath)
	}

	// If later you want DefinedTypesRust, initialize it here:
	// InitDefinedTypesRust(source)

	// 1) globals (getters/setters + entrypoint paths are set inside)
	globals := ExtractGlobals(source, metaFFIGuestLib)

	// 2) classes + methods
	//    - LoadClasses populates the global `classes` map and attaches methods
	LoadClasses(source, metaFFIGuestLib)
	cls := ExtractClasses()

	// 3) free functions (constructor detection handled inside)
	funcs := ExtractFunctions(source, metaFFIGuestLib)

	// 4) wire into module
	mod.AddGlobals(globals)
	mod.AddFunctions(funcs)
	for _, c := range cls {
		// avoid duplicate adds if parseSource is called multiple times on same code
		if !mod.IsContainsClass(c.Name) {
			mod.AddClass(c)
		}
	}

	// Optional: set entity path metadata for module scope (no strict schema for Rust)
	// You can put something meaningful, similar to how Go sets "package"/"module":
	mod.SetEntityPath("module", filepath.ToSlash(filepath.Dir(filePath)))
	mod.SetEntityPath("package", filepath.Base(filepath.Dir(filePath)))

	return true, nil
}

// --------------------------------------------------------------------
// parseFile: reads a single .rs file and delegates to parseSource
// --------------------------------------------------------------------
func (r *RustIDLCompiler) parseFile(filePath string, mod *IDL.ModuleDefinition, metaFFIGuestLib string) (bool, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return true, fmt.Errorf("failed to read file %s: %v", filePath, err)
	}
	return r.parseSource(string(data), filePath, metaFFIGuestLib, mod)
}

// --------------------------------------------------------------------
// parseDir: walks a directory, collects classes/methods across all .rs files,
// and adds functions/globals per-file. Classes are added once at the end,
// mirroring the Go compiler’s two-phase behavior (classes then methods).
// --------------------------------------------------------------------
func (r *RustIDLCompiler) parseDir(dir string, mod *IDL.ModuleDefinition, metaFFIGuestLib string) (bool, error) {

	// first pass for classes/methods: we’ll call LoadClasses on every file
	// second pass for per-file functions/globals
	rsFiles := make([]string, 0, 64)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// skip directories
		if info.IsDir() {
			return nil
		}
		// accept only .rs files; skip test files (best effort)
		if strings.ToLower(filepath.Ext(info.Name())) != ".rs" {
			return nil
		}
		if strings.HasSuffix(strings.ToLower(info.Name()), "_test.rs") {
			return nil
		}
		// also skip common cargo build script name
		if strings.EqualFold(info.Name(), "build.rs") {
			return nil
		}
		rsFiles = append(rsFiles, path)
		return nil
	})
	if err != nil {
		return true, err
	}

	// phase A: gather classes & methods globally
	for _, f := range rsFiles {
		data, err := os.ReadFile(f)
		if err != nil {
			return true, fmt.Errorf("failed to read file %s: %v", f, err)
		}
		LoadClasses(string(data), metaFFIGuestLib)
	}

	// after loading all classes/methods, add classes once to module
	for _, c := range ExtractClasses() {
		if !mod.IsContainsClass(c.Name) {
			mod.AddClass(c)
		}
	}

	// phase B: functions + globals per file
	for _, f := range rsFiles {
		data, err := os.ReadFile(f)
		if err != nil {
			return true, fmt.Errorf("failed to read file %s: %v", f, err)
		}
		src := string(data)

		globals := ExtractGlobals(src, metaFFIGuestLib)
		funcs := ExtractFunctions(src, metaFFIGuestLib)

		mod.AddGlobals(globals)
		mod.AddFunctions(funcs)
	}

	// Optional module-level entity path hints (best-effort)
	mod.SetEntityPath("module", filepath.ToSlash(dir))
	mod.SetEntityPath("package", filepath.Base(dir))

	return true, nil
}

// --------------------------------------------------------------------
// ParseIDL: public entry point (mirror of GoIDLCompiler.ParseIDL)
// - If sourceCode is provided: parse that single source into a "rust" module.
// - Else: filePath can point to a single .rs file or a directory to walk.
// --------------------------------------------------------------------
func (r *RustIDLCompiler) ParseIDL(sourceCode string, filePath string) (*IDL.IDLDefinition, bool, error) {

	idl := IDL.NewIDLDefinition(filePath, "rust")

	if sourceCode != "" {
		// single-source mode
		module := IDL.NewModuleDefinition("rust")
		if _, err := r.parseSource(sourceCode, filePath, idl.MetaFFIGuestLib, module); err != nil {
			return nil, true, err
		}
		idl.AddModule(module)
	} else {
		// path mode (file or directory)
		if filePath == "" {
			return nil, true, fmt.Errorf("no given source code or path")
		}

		fi, err := os.Stat(filePath)
		if err != nil {
			return nil, true, err
		}

		if !fi.IsDir() {
			// single file
			module := IDL.NewModuleDefinition(strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)))
			if _, err := r.parseFile(filePath, module, idl.MetaFFIGuestLib); err != nil {
				return nil, true, err
			}
			idl.AddModule(module)
		} else {
			// directory
			module := IDL.NewModuleDefinition(filepath.Base(filePath))
			if _, err := r.parseDir(filePath, module, idl.MetaFFIGuestLib); err != nil {
				return nil, true, err
			}
			idl.AddModule(module)
		}
	}

	// finalize like the Go compiler
	idl.FinalizeConstruction()

	return idl, true, nil
}
