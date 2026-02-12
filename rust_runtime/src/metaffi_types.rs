// src/metaffi_types.rs
#![allow(non_camel_case_types)]
#![allow(non_snake_case)]
#![allow(dead_code)]

use core::ffi::c_void;

// ===== typedefs from metaffi_primitives.h =====

pub type metaffi_float64 = f64;
pub type metaffi_float32 = f32;

pub type metaffi_int8  = i8;
pub type metaffi_int16 = i16;
pub type metaffi_int32 = i32;
pub type metaffi_int64 = i64;

pub type metaffi_uint8  = u8;
pub type metaffi_uint16 = u16;
pub type metaffi_uint32 = u32;
pub type metaffi_uint64 = u64;

pub type metaffi_bool = u8;

// char8_t in C is uint8_t when C23 isn't available; in your header it becomes uint8_t.
// We represent it as u8.
pub type char8_t = u8;

// strings
pub type metaffi_string8  = *mut char8_t;
pub type metaffi_string16 = *mut u16;     // char16_t
pub type metaffi_string32 = *mut u32;     // char32_t

pub type metaffi_size   = u64;
pub type metaffi_handle = *mut c_void;

// metaffi_type = metaffi_size
pub type metaffi_type = metaffi_size;

pub type metaffi_callable = *mut c_void;

pub type metaffi_types_ptr = *mut u64;
pub type metaffi_type_t    = u64;

// ===== structs from metaffi_primitives.h =====

#[repr(C)]
#[derive(Copy, Clone)]
pub struct metaffi_char8 {
    pub c: [char8_t; 4],
}

#[repr(C)]
#[derive(Copy, Clone)]
pub struct metaffi_char16 {
    pub c: [u16; 2], // char16_t[2]
}

#[repr(C)]
#[derive(Copy, Clone)]
pub struct metaffi_char32 {
    pub c: u32, // char32_t
}

#[repr(C)]
pub struct metaffi_type_info {
    pub type_: metaffi_type,          
    pub alias: *mut i8,              
    pub is_free_alias: metaffi_bool,
    pub fixed_dimensions: metaffi_int64,
}


pub const MIXED_OR_UNKNOWN_DIMENSIONS: metaffi_int64 = -1;

// Handle wrapper
#[repr(C)]
pub struct cdt_metaffi_handle {
    pub handle: metaffi_handle,
    pub runtime_id: u64,
    pub release: Option<unsafe extern "C" fn(*mut cdt_metaffi_handle)>,
}

// Callable wrapper
#[repr(C)]
pub struct cdt_metaffi_callable {
    pub val: metaffi_callable,
    pub parameters_types: *mut metaffi_type,
    pub params_types_length: metaffi_int8,
    pub retval_types: *mut metaffi_type,
    pub retval_types_length: metaffi_int8,
}

// need metaffi_int8 for callable lengths


// ===== enum metaffi_types =====
// also can do bindgen later  , 

pub const metaffi_float64_type: metaffi_type = 1;
pub const metaffi_float32_type: metaffi_type = 2;
pub const metaffi_int8_type:    metaffi_type = 4;
pub const metaffi_int16_type:   metaffi_type = 8;
pub const metaffi_int32_type:   metaffi_type = 16;
pub const metaffi_int64_type:   metaffi_type = 32;
pub const metaffi_uint8_type:   metaffi_type = 64;
pub const metaffi_uint16_type:  metaffi_type = 128;
pub const metaffi_uint32_type:  metaffi_type = 256;
pub const metaffi_uint64_type:  metaffi_type = 512;
pub const metaffi_bool_type:    metaffi_type = 1024;

pub const metaffi_string8_type:  metaffi_type = 4096;
pub const metaffi_string16_type: metaffi_type = 8192;
pub const metaffi_string32_type: metaffi_type = 16384;

pub const metaffi_handle_type: metaffi_type = 32768;
pub const metaffi_array_type:  metaffi_type = 65536;

pub const metaffi_size_type: metaffi_type = 262144;

pub const metaffi_char8_type:  metaffi_type = 524288;
pub const metaffi_char16_type: metaffi_type = 1048576;
pub const metaffi_char32_type: metaffi_type = 2097152;

pub const metaffi_any_type:  metaffi_type = 4194304;
pub const metaffi_null_type: metaffi_type = 8388608;

pub const metaffi_callable_type: metaffi_type = 16777216;

// array type combos 
pub const metaffi_float64_array_type: metaffi_type = metaffi_float64_type | metaffi_array_type;
pub const metaffi_float32_array_type: metaffi_type = metaffi_float32_type | metaffi_array_type;
pub const metaffi_int32_array_type:   metaffi_type = metaffi_int32_type   | metaffi_array_type;
pub const metaffi_int64_array_type:   metaffi_type = metaffi_int64_type   | metaffi_array_type;
pub const metaffi_bool_array_type:    metaffi_type = metaffi_bool_type    | metaffi_array_type;

pub const metaffi_string8_array_type:  metaffi_type = metaffi_string8_type  | metaffi_array_type;
pub const metaffi_string16_array_type: metaffi_type = metaffi_string16_type | metaffi_array_type;
pub const metaffi_string32_array_type: metaffi_type = metaffi_string32_type | metaffi_array_type;

pub const metaffi_handle_array_type: metaffi_type = metaffi_handle_type | metaffi_array_type;
pub const metaffi_size_array_type:   metaffi_type = metaffi_size_type   | metaffi_array_type;
