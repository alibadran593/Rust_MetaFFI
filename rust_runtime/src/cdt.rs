// src/cdt.rs
#![allow(non_camel_case_types)]
#![allow(non_snake_case)]
#![allow(dead_code)]
use core::mem::size_of;
use core::ptr;
use crate::guest_api::*;
use crate::metaffi_types::*;
use core::ffi::{c_char, c_void};
use std::ffi::{CString, CStr};


// Forward decl in C: struct cdt; struct cdts { struct cdt* arr; ... }
#[repr(C)]
pub struct cdts {
    pub arr: *mut cdt,
    pub length: metaffi_size,
    pub fixed_dimensions: metaffi_int64,
    pub allocated_on_cache: metaffi_bool,
}

// union cdt_types from cdt.h
#[repr(C)]
pub union cdt_types {
    pub float32_val: metaffi_float32,
    pub float64_val: metaffi_float64,
    pub int8_val:    metaffi_int8,
    pub uint8_val:   metaffi_uint8,
    pub int16_val:   metaffi_int16,
    pub uint16_val:  metaffi_uint16,
    pub int32_val:   metaffi_int32,
    pub uint32_val:  metaffi_uint32,
    pub int64_val:   metaffi_int64,
    pub uint64_val:  metaffi_uint64,
    pub bool_val:    metaffi_bool,

    pub char8_val:   metaffi_char8,
    pub string8_val: metaffi_string8,
    pub char16_val:  metaffi_char16,
    pub string16_val: metaffi_string16,
    pub char32_val:  metaffi_char32,
    pub string32_val: metaffi_string32,

    pub handle_val:   *mut cdt_metaffi_handle, //for handles
    pub callable_val: *mut cdt_metaffi_callable,// callable 
    pub array_val:    *mut cdts, // array struct

    
}

#[repr(C)]
pub struct cdt {
    pub type_: metaffi_type,     // "type" in C
    pub cdt_val: cdt_types,
    pub free_required: metaffi_bool,
    // NOTE: C struct ends here; Rust may add padding internally, but repr(C) keeps layout compatible.
}



#[inline]
pub unsafe fn get_cdt_element(pdata: *mut cdts, cdts_index: usize) -> *mut cdt {
    (*pdata.add(cdts_index)).arr
}

// ---- decoders ----
#[inline] pub unsafe fn decode_i32(params: *mut cdt, index: usize) -> i32 { (*params.add(index)).cdt_val.int32_val }
#[inline] pub unsafe fn decode_i64(params: *mut cdt, index: usize) -> i64 { (*params.add(index)).cdt_val.int64_val }
#[inline] pub unsafe fn decode_u32(params: *mut cdt, index: usize) -> u32 { (*params.add(index)).cdt_val.uint32_val }
#[inline] pub unsafe fn decode_u64(params: *mut cdt, index: usize) -> u64 { (*params.add(index)).cdt_val.uint64_val }
#[inline] pub unsafe fn decode_f32(params: *mut cdt, index: usize) -> f32 { (*params.add(index)).cdt_val.float32_val }
#[inline] pub unsafe fn decode_f64(params: *mut cdt, index: usize) -> f64 { (*params.add(index)).cdt_val.float64_val }
#[inline] pub unsafe fn decode_bool(params: *mut cdt, index: usize) -> bool { (*params.add(index)).cdt_val.bool_val != 0 }

    

// ---- encoders ----
#[inline]
pub unsafe fn encode_i32(retvals: *mut cdt, index: usize, value: i32) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_int32_type;
    c.free_required = 0;
    c.cdt_val.int32_val = value;
}

#[inline]
pub unsafe fn encode_i64(retvals: *mut cdt, index: usize, value: i64) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_int64_type;
    c.free_required = 0;
    c.cdt_val.int64_val = value;
}

#[inline]
pub unsafe fn encode_f32(retvals: *mut cdt, index: usize, value: f32) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_float32_type;
    c.free_required = 0;
    c.cdt_val.float32_val = value;
}

#[inline]
pub unsafe fn encode_f64(retvals: *mut cdt, index: usize, value: f64) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_float64_type;
    c.free_required = 0;
    c.cdt_val.float64_val = value;
}

#[inline]
pub unsafe fn encode_bool(retvals: *mut cdt, index: usize, value: bool) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_bool_type;
    c.free_required = 0;
    c.cdt_val.bool_val = if value { 1 } else { 0 };
}
#[inline]
pub unsafe fn encode_u32(retvals: *mut cdt, index: usize, value: u32) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_uint32_type;
    c.free_required = 0;
    c.cdt_val.uint32_val = value;
}

#[inline]
pub unsafe fn encode_u64(retvals: *mut cdt, index: usize, value: u64) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_uint64_type;
    c.free_required = 0;
    c.cdt_val.uint64_val = value;
}
#[inline]
pub unsafe fn decode_handle_ptr(params: *mut cdt, index: usize) -> *mut cdt_metaffi_handle {
    (*params.add(index)).cdt_val.handle_val
}

#[inline]
pub unsafe fn encode_handle_ptr(retvals: *mut cdt, index: usize, value: *mut cdt_metaffi_handle) {
    let c = &mut *retvals.add(index);
    c.type_ = metaffi_handle_type;
    c.free_required = 0;
    c.cdt_val.handle_val = value;
}
// arrays 

// import allocators from loader
// extern "C" {
//     pub fn xllr_alloc_memory(size: u64) -> *mut c_void;
//     pub fn xllr_alloc_cdt_array(size: u64) -> *mut cdt;
//     pub fn xllr_alloc_string(ptr: *const c_char, len: u64) -> *mut c_char;
// }

// Small helpers
#[inline(always)]
unsafe fn cdt_slot(base: *mut cdt, index: usize) -> *mut cdt {
    base.add(index)
}

#[inline(always)]
unsafe fn is_array_type(t: metaffi_type) -> bool {
    (t & metaffi_array_type) != 0
}

#[inline(always)]
unsafe fn common_array_type(t: metaffi_type) -> metaffi_type {
    t & (!metaffi_array_type)
}

#[inline(always)]
unsafe fn expect_array_of(outer: *const cdt, expected_common: metaffi_type) {
    let t = (*outer).type_;
    if !is_array_type(t) {
        panic!("Expected array CDT, got type_={}", t);
    }
    let common = common_array_type(t);
    if common != expected_common {
        panic!(
            "Array common type mismatch. got={}, expected={}",
            common, expected_common
        );
    }
}

#[inline(always)]
unsafe fn alloc_cdts_with_len(len: usize, fixed_dims: metaffi_int64) -> *mut cdts {
    // allocate cdts struct
    let p = xllr_alloc_memory(size_of::<cdts>() as u64) as *mut cdts;
    if p.is_null() {
        panic!("alloc_cdts_with_len: xllr_alloc_memory(cdts) failed");
    }

    // allocate inner cdt array
    let arr = if len == 0 {
        ptr::null_mut()
    } else {
        let a = xllr_alloc_cdt_array(len as u64);
        if a.is_null() {
            panic!("alloc_cdts_with_len: xllr_alloc_cdt_array failed");
        }
        a
    };

    (*p).arr = arr;
    (*p).length = len as metaffi_size;
    (*p).fixed_dimensions = fixed_dims;
    (*p).allocated_on_cache = 0;
    p
}

#[inline(always)]
unsafe fn set_outer_array_cdt(outer: *mut cdt, common_type: metaffi_type, pcdts: *mut cdts) {
    (*outer).type_ = metaffi_array_type | common_type;
    (*outer).free_required = 1; // MetaFFI will free the cdts later
    (*outer).cdt_val.array_val = pcdts;
}

// -------------------------
// decode_*_array
// params: pointer to cdt array (NOT cdts)
// -------------------------

pub unsafe fn decode_i32_array(params: *mut cdt, index: usize) -> Vec<i32> {
    let outer = cdt_slot(params, index);
    expect_array_of(outer, metaffi_int32_type);

    let pcdts = (*outer).cdt_val.array_val;
    if pcdts.is_null() { return Vec::new(); }

    let len = (*pcdts).length as usize;
    let arr = (*pcdts).arr;
    if len > 0 && arr.is_null() {
        panic!("decode_i32_array: cdts.arr is null but length={}", len);
    }

    let mut out = Vec::with_capacity(len);
    for i in 0..len {
        let e = arr.add(i);
        if (*e).type_ != metaffi_int32_type {
            panic!("decode_i32_array: element {} type mismatch got={}", i, (*e).type_);
        }
        out.push((*e).cdt_val.int32_val);
    }
    out
}

// -------------------------
// encode_*_array
// retvals: pointer to cdt array (NOT cdts)
// -------------------------

pub unsafe fn encode_i32_array(retvals: *mut cdt, index: usize, v: &Vec<i32>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, val) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_int32_type;
        (*e).free_required = 0;
        (*e).cdt_val.int32_val = *val;
    }

    set_outer_array_cdt(outer, metaffi_int32_type, pcdts);
}

pub unsafe fn encode_u64_array(retvals: *mut cdt, index: usize, v: &Vec<u64>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, val) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_uint64_type;
        (*e).free_required = 0;
        (*e).cdt_val.uint64_val = *val;
    }

    set_outer_array_cdt(outer, metaffi_uint64_type, pcdts);
}

pub unsafe fn encode_f64_array(retvals: *mut cdt, index: usize, v: &Vec<f64>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, val) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_float64_type;
        (*e).free_required = 0;
        (*e).cdt_val.float64_val = *val;
    }

    set_outer_array_cdt(outer, metaffi_float64_type, pcdts);
}

pub unsafe fn encode_bool_array(retvals: *mut cdt, index: usize, v: &Vec<bool>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, val) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_bool_type;
        (*e).free_required = 0;
        (*e).cdt_val.bool_val = if *val { 1 } else { 0 };
    }

    set_outer_array_cdt(outer, metaffi_bool_type, pcdts);
}

pub unsafe fn encode_string8_array(retvals: *mut cdt, index: usize, v: &Vec<String>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, s) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_string8_type;
        (*e).free_required = 1; // each string must be freed by MetaFFI

        let bytes = s.as_bytes();
        let allocated = xllr_alloc_string(bytes.as_ptr() as *const c_char, bytes.len() as u64);
        (*e).cdt_val.string8_val = allocated as metaffi_string8;
    }

    set_outer_array_cdt(outer, metaffi_string8_type, pcdts);
}

pub unsafe fn encode_handle_array(retvals: *mut cdt, index: usize, v: &Vec<*mut cdt_metaffi_handle>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, h) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_handle_type;
        (*e).free_required = 0;
        (*e).cdt_val.handle_val = *h;
    }

    set_outer_array_cdt(outer, metaffi_handle_type, pcdts);
}
pub unsafe fn decode_i64_array(params: *mut cdt, index: usize) -> Vec<i64> {
    let outer = cdt_slot(params, index);
    expect_array_of(outer, metaffi_int64_type);

    let pcdts = (*outer).cdt_val.array_val;
    if pcdts.is_null() { return Vec::new(); }

    let len = (*pcdts).length as usize;
    let arr = (*pcdts).arr;
    if len > 0 && arr.is_null() {
        panic!("decode_i64_array: cdts.arr is null but length={}", len);
    }

    let mut out = Vec::with_capacity(len);
    for i in 0..len {
        let e = arr.add(i);
        if (*e).type_ != metaffi_int64_type {
            panic!("decode_i64_array: element {} type mismatch got={}", i, (*e).type_);
        }
        out.push((*e).cdt_val.int64_val);
    }
    out
}

pub unsafe fn encode_i64_array(retvals: *mut cdt, index: usize, v: &Vec<i64>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, val) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_int64_type;
        (*e).free_required = 0;
        (*e).cdt_val.int64_val = *val;
    }

    set_outer_array_cdt(outer, metaffi_int64_type, pcdts);
}
pub unsafe fn decode_f32_array(params: *mut cdt, index: usize) -> Vec<f32> {
    let outer = cdt_slot(params, index);
    expect_array_of(outer, metaffi_float32_type);

    let pcdts = (*outer).cdt_val.array_val;
    if pcdts.is_null() { return Vec::new(); }

    let len = (*pcdts).length as usize;
    let arr = (*pcdts).arr;

    let mut out = Vec::with_capacity(len);
    for i in 0..len {
        let e = arr.add(i);
        if (*e).type_ != metaffi_float32_type {
            panic!("decode_f32_array: element {} type mismatch got={}", i, (*e).type_);
        }
        out.push((*e).cdt_val.float32_val);
    }
    out
}

pub unsafe fn encode_f32_array(retvals: *mut cdt, index: usize, v: &Vec<f32>) {
    let outer = cdt_slot(retvals, index);
    let pcdts = alloc_cdts_with_len(v.len(), 1);

    for (i, val) in v.iter().enumerate() {
        let e = (*pcdts).arr.add(i);
        (*e).type_ = metaffi_float32_type;
        (*e).free_required = 0;
        (*e).cdt_val.float32_val = *val;
    }

    set_outer_array_cdt(outer, metaffi_float32_type, pcdts);
}
