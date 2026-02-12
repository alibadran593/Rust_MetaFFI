cat > README.md << 'EOF'
# Rust MetaFFI Integration

## Overview

This project implements full Rust guest-language support for the MetaFFI framework.  
It allows standard Rust functions and structs (without `extern "C"` or `#[no_mangle]`) to be dynamically loaded and invoked from other programming languages such as Python, Java, and C.

The system works by extracting Rust public entities, generating an IDL representation, producing MetaFFI-compatible wrappers, and compiling everything into a dynamically loadable shared library.

---

## Architecture Overview

The implementation consists of three main components:

Rust Source  
→ Rust IDL Compiler  
→ idl.json  
→ Rust Guest Compiler  
→ Generated Wrapper + Runtime  
→ Shared Library (.so)  
→ MetaFFI Runtime  
→ Host Languages (Python / Java / C)

---

## Project Structure

### rust_runtime/

Contains the Rust runtime plugin and CDT infrastructure.

- lib.rs – Entry point integrated with xLLR. Implements load_entity and dispatch logic.
- guest_api.rs – Handles panic interception (catch_unwind) and error conversion.
- cdt.rs – Implements encode/decode logic between Rust types and MetaFFI CDTS.
- metaffi_types.rs – Primitive type mappings.
- metaffi_runtime.rs – Runtime helper file (may be removed if unused).

---

### idl/IDLCompiler/

Implements the Rust IDL compiler (written in Go).  
Responsible for parsing Rust source code and generating idl.json.

Key files include:
- RustIDLCompiler.go
- FunctionsExtractor.go
- ClassesExtractor.go
- GlobalsExtractor.go
- Definedtypesrust.go

---

### compiler/

Implements the Rust Guest Compiler (written in Go).  
Consumes the generated IDL and produces wrapper entry points.

Key files include:
- RustGuestCompiler.go
- RustGuestTemplate.go
- RustTemplateFunctions.go
- PluginMain.go

---

### sanity/

Contains cross-language usage examples:

- call_from_python/
- call_from_java/
- call_from_c/

These demonstrate:
- Primitive type calls
- Struct handles
- Arrays
- Panic handling
- Memory management

---

## Build Instructions

From the project root:

./build_rust_metaffi

To generate a Rust guest module:

cd sanity/call_from_python  
metaffi -c testruntime.rs --g

---

## Running Tests

### Python

cd sanity/call_from_python  
python3 rust_test.py

### Java

cd sanity/call_from_java  
./test_rust.sh

### C

cd sanity/call_from_c  
gcc main.c -I/usr/local/metaffi/include -L/usr/local/metaffi -lxllr -o call_from_c  
./call_from_c
## Notes

Before running any test, make sure that the generated Rust guest shared library
(e.g., TestRuntime_MetaFFIGuest.so) is the latest version.

If you previously compiled the project, an older .so file may still exist in the
test directory. In that case, you may accidentally test an outdated build.

To avoid this:

1. Rebuild the Rust guest module from the project root.
2. Copy the newly generated .so file into the specific test folder
   (call_from_python / call_from_java / call_from_c).
3. Then run the test.

Example:

cp path/to/new/TestRuntime_MetaFFIGuest.so sanity/call_from_python/


## Notes

- Developed and tested on Ubuntu Linux
- Uses Rust, Go, Python, Java, and C
- Compatible with MetaFFI runtime (xLLR)

EOF
