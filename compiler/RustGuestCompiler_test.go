package main

import (
    "fmt"
	"os"
	"path/filepath"
	"testing"

	idl "idl/IDLCompiler"
	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

// --------------------------------------------------------------------
// Minimal smoke test: does RustGuestCompiler generate a shared library?
// --------------------------------------------------------------------
func TestRustGuestCompiler_BuildsSharedLib(t *testing.T) {
	// Minimal IDL: no modules. Later you can replace with real Rust IDL.
	const idlJSON = `{"idl_source":"TestRust","idl_extension":".rs","modules":[]}`

	idlDef, err := IDL.NewIDLDefinitionFromJSON(idlJSON)
	if err != nil {
		t.Fatalf("Failed to parse IDL JSON: %v", err)
	}

	// Clean / recreate temp output dir
	outDir := "temp_rust_guest"
	_ = os.RemoveAll(outDir)
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatalf("Failed to create output directory: %v", err)
	}
	defer func() { _ = os.RemoveAll(outDir) }()

	// Compile using your Rust GuestCompiler
	gc := NewGuestCompiler()
	if err := gc.Compile(idlDef, outDir, "", nil); err != nil {
		t.Fatalf("RustGuestCompiler.Compile failed: %v", err)
	}

	// Expected output name: <IDLSource>_MetaFFIGuest + platform suffix
	guestLib := filepath.Join(outDir, "TestRust_MetaFFIGuest"+getDynamicLibSuffix())

	if _, err := os.Stat(guestLib); err != nil {
		t.Fatalf("Expected guest library %q was not created: %v", guestLib, err)
	}
}

// --------------------------------------------------------------------
func TestTextTemplateGuest(t *testing.T) {
	idlCompiler := idl.NewRustIDLCompiler()
    fmt.Println("created idlCompiler")
	idlDef, _, err := idlCompiler.ParseIDL("", "test/Rust_Test.rs")
	if err != nil {
		t.Fatal(err)
		return
	}

    // fmt.Printf("idlDef: %v\n", idlDef)
	_ = os.RemoveAll("temp_guest")
	err = os.Mkdir("temp_guest", 0700)
	if err != nil {
		t.Fatal(err)
		return
	}

	defer func() {
		err = os.RemoveAll("temp_guest")
		if err != nil {
			t.Fatal(err)
			return
		}
	}()

	cmp := NewGuestCompiler()
	err = cmp.Compile(idlDef, "temp_guest", "", nil)
	if err != nil {
		t.Fatal(err)
		return
	}
}
