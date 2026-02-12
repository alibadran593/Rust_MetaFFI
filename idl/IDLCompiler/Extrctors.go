package IDLCompiler

import (
	"strings"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

// --------------------------------------------------------------------
// Rust primitives (parallel to your Go 'primitives' map)
// We keep the same map name and usage pattern.
// --------------------------------------------------------------------
var primitives = map[string]string{
	// signed ints
	"i8": "true", "i16": "true", "i32": "true", "i64": "true", "isize": "true",
	// unsigned ints
	"u8": "true", "u16": "true", "u32": "true", "u64": "true", "usize": "true",
	// floats
	"f32": "true", "f64": "true",
	// bool
	"bool": "true",
	// strings
	"str": "true", "String": "true",
}

// --------------------------------------------------------------------
// same name/signature as your Go version
// strips array/pointer-ish markers then checks against the primitives map
// --------------------------------------------------------------------
func isPrimitiveType(typename string) bool {
	typename = strings.ReplaceAll(typename, "[]", "")
	typename = strings.ReplaceAll(typename, "*", "")
	typename = strings.TrimSpace(typename)

	// rust references / mut qualifiers
	typename = strings.TrimPrefix(typename, "&")
	typename = strings.TrimPrefix(typename, "mut ")

	// peel generic head: Vec<T> -> Vec, Option<T> -> Option, etc.
	if i := strings.Index(typename, "<"); i >= 0 {
		typename = typename[:i]
	}

	_, isPrimitive := primitives[typename]
	return isPrimitive
}

// --------------------------------------------------------------------
// maps **Rust** types to SDK MetaFFI
// NOTE: we also treat Vec<T> as an "array" like []T
func rustTypeToMFFI(typename string) IDL.MetaFFIType {

	// normalize: remove spaces so Vec < i32 > works
	t := strings.ReplaceAll(strings.TrimSpace(typename), " ", "")

	// strip refs and mut
	t = strings.TrimPrefix(t, "&mut")
	t = strings.TrimPrefix(t, "&")
	t = strings.TrimPrefix(t, "mut")
	t = strings.ReplaceAll(t, "*", "")

	// detect array forms
	isArray := false

	// Vec<T> / std::vec::Vec<T> / alloc::vec::Vec<T>
	if strings.Contains(t, "Vec<") || strings.Contains(t, "::Vec<") {
		isArray = true
		lt := strings.Index(t, "<")
		gt := strings.LastIndex(t, ">")
		if lt >= 0 && gt > lt {
			t = t[lt+1 : gt] // <-- element type
		} else {
			// malformed => treat as handle array
			return IDL.HANDLE_ARRAY
		}
	}

	// (optional) treat [] like go-style arrays if you ever use it
	if strings.Contains(t, "[]") {
		isArray = true
		t = strings.ReplaceAll(t, "[]", "")
	}

	// now t is the ELEMENT type (for Vec) or base type (non-array)
	switch t {
	case "String", "str":
		if !isArray {
			return IDL.STRING8
		} else {
			return IDL.STRING8_ARRAY
		}

	case "bool":
		if !isArray {
			return IDL.BOOL
		} else {
			return IDL.BOOL_ARRAY
		}

	case "char":
		if !isArray {
			return IDL.CHAR32
		} else {
			return IDL.CHAR32_ARRAY
		}

	case "i8":
		if !isArray {
			return IDL.INT8
		} else {
			return IDL.INT8_ARRAY
		}
	case "i16":
		if !isArray {
			return IDL.INT16
		} else {
			return IDL.INT16_ARRAY
		}
	case "i32":
		if !isArray {
			return IDL.INT32
		} else {
			return IDL.INT32_ARRAY
		}
	case "i64", "isize":
		if !isArray {
			return IDL.INT64
		} else {
			return IDL.INT64_ARRAY
		}

	case "u8":
		if !isArray {
			return IDL.UINT8
		} else {
			return IDL.UINT8_ARRAY
		}
	case "u16":
		if !isArray {
			return IDL.UINT16
		} else {
			return IDL.UINT16_ARRAY
		}
	case "u32":
		if !isArray {
			return IDL.UINT32
		} else {
			return IDL.UINT32_ARRAY
		}
	case "u64", "usize":
		if !isArray {
			return IDL.UINT64
		} else {
			return IDL.UINT64_ARRAY
		}

	case "f32":
		if !isArray {
			return IDL.FLOAT32
		} else {
			return IDL.FLOAT32_ARRAY
		}
	case "f64":
		if !isArray {
			return IDL.FLOAT64
		} else {
			return IDL.FLOAT64_ARRAY
		}

	default:
		// non-primitive => handle or handle array
		if !isArray {
			return IDL.HANDLE
		} else {
			return IDL.HANDLE_ARRAY
		}
	}
}
