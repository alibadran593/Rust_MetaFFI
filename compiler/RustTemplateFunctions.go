package main

import (
	"fmt"
	"strings"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

var rusttemplatesFuncMap = map[string]interface{}{

	"GenerateRustEntryPointSignature": GenerateRustEntryPointSignature,
	"RustType":                        RustType,
	"DecodeParamFromCDT":              DecodeParamFromCDT,
	"EncodeRetToCDT":                  EncodeRetToCDT,
}

func GenerateRustEntryPointSignature(className string, funcName string, params []*IDL.ArgDefinition, retvals []*IDL.ArgDefinition) string {
	name := ""
	if className != "" {
		name += className + "_"
	}

	name += funcName

	// Signature changes depending on whether params exist
	if len(params) > 0 || len(retvals) > 0 {
		return fmt.Sprintf(
			"%v(context: *mut c_void, xcall_params: *mut cdts, out_err: *mut *mut c_char)",
			name,
		)
	}

	return fmt.Sprintf(
		"%v(context: *mut c_void, out_err: *mut *mut c_char)",
		name,
	)
}

func normalizeType(t IDL.MetaFFIType) string {
	return strings.ToLower(string(t))
}

func isArray(arg *IDL.ArgDefinition) bool {
	if arg.Dimensions > 0 {
		return true
	}
	return strings.HasSuffix(normalizeType(arg.Type), "_array")
}

func baseType(arg *IDL.ArgDefinition) string {
	t := normalizeType(arg.Type)
	return strings.TrimSuffix(t, "_array")
}

/*
========================

	Rust Type Mapping

========================
*/
func RustType(arg *IDL.ArgDefinition) string {

	// Arrays (v1 = 1D Vec<T>)
	if isArray(arg) {
		switch baseType(arg) {
		case "float32":
			return "Vec<f32>"
		case "float64":
			return "Vec<f64>"

		case "int8":
			return "Vec<i8>"
		case "int16":
			return "Vec<i16>"
		case "int32":
			return "Vec<i32>"
		case "int64":
			return "Vec<i64>"

		case "uint8":
			return "Vec<u8>"
		case "uint16":
			return "Vec<u16>"
		case "uint32":
			return "Vec<u32>"
		case "uint64":
			return "Vec<u64>"

		case "bool":
			return "Vec<bool>"

		// keep these for later milestones
		case "string8":
			return "Vec<String>"
		case "handle":
			if arg.IsTypeAlias() && arg.TypeAlias != "" {
				return fmt.Sprintf("Vec<%s>", arg.TypeAlias)
			}
			return "Vec<*mut cdt_metaffi_handle>"

		default:
			return "/* TODO(array elem) */"
		}
	}

	// Scalars
	switch baseType(arg) {
	case "float32":
		return "f32"
	case "float64":
		return "f64"

	case "int8":
		return "i8"
	case "int16":
		return "i16"
	case "int32":
		return "i32"
	case "int64":
		return "i64"

	case "uint8":
		return "u8"
	case "uint16":
		return "u16"
	case "uint32":
		return "u32"
	case "uint64":
		return "u64"

	case "bool":
		return "bool"

	case "string8":
		return "String"

	case "size":
		return "u64"

	case "handle":
		if arg.IsTypeAlias() && arg.TypeAlias != "" {
			return arg.TypeAlias
		}
		return "*mut cdt_metaffi_handle"

	default:
		return "/* TODO(unknown) */"
	}
}

/*
========================
 Decode Parameter
========================
*/

func DecodeParamFromCDT(paramsVar string, index int, arg *IDL.ArgDefinition) string {
	if isArray(arg) {
		switch baseType(arg) {
		case "int32":
			return fmt.Sprintf("decode_i32_array(%s, %d)", paramsVar, index)
		case "uint64":
			return fmt.Sprintf("decode_u64_array(%s, %d)", paramsVar, index)
		case "int64":
			return fmt.Sprintf("decode_i64_array(%s, %d)", paramsVar, index)
		case "float64":
			return fmt.Sprintf("decode_f64_array(%s, %d)", paramsVar, index)
		case "bool":
			return fmt.Sprintf("decode_bool_array(%s, %d)", paramsVar, index)
		case "string8":
			return fmt.Sprintf("decode_string8_array(%s, %d)", paramsVar, index) // later // may not implement
		case "handle":
			return fmt.Sprintf("decode_handle_array(%s, %d)", paramsVar, index) // later
		default:
			return fmt.Sprintf(`panic!("TODO: decode array elem type %s")`, baseType(arg))
		}
	}
	switch baseType(arg) {

	case "float32":
		return fmt.Sprintf("decode_f32(%s, %d)", paramsVar, index)

	case "float64":
		return fmt.Sprintf("decode_f64(%s, %d)", paramsVar, index)

	case "int32":
		return fmt.Sprintf("decode_i32(%s, %d)", paramsVar, index)

	case "int64":
		return fmt.Sprintf("decode_i64(%s, %d)", paramsVar, index)

	case "uint32":
		return fmt.Sprintf("decode_u32(%s, %d)", paramsVar, index)

	case "uint64":
		return fmt.Sprintf("decode_u64(%s, %d)", paramsVar, index)

	case "bool":
		return fmt.Sprintf("decode_bool(%s, %d)", paramsVar, index)

	case "string8":
		return fmt.Sprintf("decode_string8(%s, %d)", paramsVar, index)

	case "size":
		return fmt.Sprintf("decode_u64(%s, %d)", paramsVar, index)
	case "handle":
		if arg.IsTypeAlias() && arg.TypeAlias != "" {
			// returns *mut MyClass (pointer to the boxed object)
			return fmt.Sprintf(`
        {
            let h = decode_handle_ptr(%s, %d);
            if h.is_null() || (*h).runtime_id != rust_runtime::RUST_RUNTIME_ID {
                core::ptr::null_mut()
            } else {
                (*h).handle as *mut %s
            }
        }`, paramsVar, index, arg.TypeAlias)
		}
		return fmt.Sprintf("decode_handle_ptr(%s, %d)", paramsVar, index)

	default:
		return fmt.Sprintf(`panic!("TODO: decode type %s")`, baseType(arg))
	}
}

/*
========================
 Encode Return Value
========================
*/

func EncodeRetToCDT(retvalsVar string, index int, expr string, arg *IDL.ArgDefinition) string {
	if isArray(arg) {
		switch baseType(arg) {
		case "int32":
			return fmt.Sprintf("encode_i32_array(%s, %d, &%s);", retvalsVar, index, expr)
		case "int64":
			return fmt.Sprintf("encode_i64_array(%s, %d, &%s);", retvalsVar, index, expr)
		case "uint64":
			return fmt.Sprintf("encode_u64_array(%s, %d, &%s);", retvalsVar, index, expr)
		case "float64":
			return fmt.Sprintf("encode_f64_array(%s, %d, &%s);", retvalsVar, index, expr)
		case "bool":
			return fmt.Sprintf("encode_bool_array(%s, %d, &%s);", retvalsVar, index, expr)
		case "string8":
			return fmt.Sprintf("encode_string8_array(%s, %d, &%s);", retvalsVar, index, expr) // later
		case "handle":
			return fmt.Sprintf("encode_handle_array(%s, %d, &%s);", retvalsVar, index, expr) // later
		default:
			return fmt.Sprintf(`panic!("TODO: encode array elem type %s")`, baseType(arg))
		}
	}

	switch baseType(arg) {

	case "float32":
		return fmt.Sprintf("encode_f32(%s, %d, %s);", retvalsVar, index, expr)

	case "float64":
		return fmt.Sprintf("encode_f64(%s, %d, %s);", retvalsVar, index, expr)

	case "int32":
		return fmt.Sprintf("encode_i32(%s, %d, %s);", retvalsVar, index, expr)

	case "int64":
		return fmt.Sprintf("encode_i64(%s, %d, %s);", retvalsVar, index, expr)

	case "uint32":
		return fmt.Sprintf("encode_u32(%s, %d, %s);", retvalsVar, index, expr)

	case "uint64":
		return fmt.Sprintf("encode_u64(%s, %d, %s);", retvalsVar, index, expr)

	case "bool":
		return fmt.Sprintf("encode_bool(%s, %d, %s);", retvalsVar, index, expr)

	case "string8":
		return fmt.Sprintf("encode_string8(%s, %d, %s.as_str());", retvalsVar, index, expr)

	case "size":
		return fmt.Sprintf("encode_u64(%s, %d, %s);", retvalsVar, index, expr)
	case "handle":
		if arg.IsTypeAlias() && arg.TypeAlias != "" {
			// constructor returns MyClass -> wrap into MetaFFI handle
			return fmt.Sprintf(`
        {
            let h = make_handle_for_%s(%s);
            if h.is_null() {
                (*%s.add(%d)).type_ = metaffi_null_type;
                (*%s.add(%d)).free_required = 0;
            } else {
                (*%s.add(%d)).type_ = metaffi_handle_type;
                (*%s.add(%d)).free_required = 0;
                (*%s.add(%d)).cdt_val.handle_val = h;
            }
        }`, arg.TypeAlias, expr,
				retvalsVar, index,
				retvalsVar, index,
				retvalsVar, index,
				retvalsVar, index,
				retvalsVar, index)
		}
		// generic handle already is *mut cdt_metaffi_handle
		return fmt.Sprintf("encode_handle_ptr(%s, %d, %s);", retvalsVar, index, expr)

	default:
		return fmt.Sprintf(`panic!("TODO: encode type %s")`, baseType(arg))
	}
}
