
pub use crate::metaffi_types::*;
pub use crate::cdt::*;
use std::panic::{catch_unwind, AssertUnwindSafe};
use core::ffi::{c_char, c_void};
use std::ffi::{CStr, CString};
use crate::RUST_RUNTIME_ID;
// Provided by MetaFFI loader (compiled from xllr_capi_loader.c via build.rs)
extern "C" {
    pub fn xllr_alloc_string(ptr: *const c_char, len: u64) -> *mut c_char;
     pub fn xllr_alloc_memory(size: u64) -> *mut c_void;
    pub fn xllr_free_memory(ptr: *mut c_void);
       pub fn xllr_alloc_cdt_array(size: u64) -> *mut cdt;

}


pub unsafe fn err_to_out_error(out_err: *mut *mut c_char, msg: &str) {
    if out_err.is_null() {
        return;
    }

    
    let cstring = CString::new(msg).unwrap_or_else(|_| CString::new("error").unwrap());
    let raw = cstring.as_ptr();
    let len = msg.len() as u64;

    let allocated = xllr_alloc_string(raw, len);
     
    *out_err = allocated;
    
}
fn panic_payload_to_string(p: Box<dyn core::any::Any + Send>) -> String {
    if let Some(s) = p.downcast_ref::<&str>() {
        format!("Panic in Rust function: {s}")
    } else if let Some(s) = p.downcast_ref::<String>() {
        format!("Panic in Rust function: {s}")
    } else {
        "Panic in Rust function: <non-string payload>".to_string()
    }
}
pub fn catch_unwind_msg<F: FnOnce() -> ()>(f: F) -> Result<(), String> {
    match catch_unwind(AssertUnwindSafe(f)) {
        Ok(_) => Ok(()),
        Err(p) => Err(panic_payload_to_string(p)),
    }
}
// =========================
// String8 helpers
// =========================

/// Return the raw string8 pointer from a CDT slot (or null).
/// Note: This assumes your `cdt` matches `cdt.h` where string8_val is `metaffi_string8`.
pub unsafe fn decode_string8_ptr(params: *mut cdt, index: usize) -> metaffi_string8 {
    if params.is_null() {
        return core::ptr::null_mut();
    }

    let c = &*params.add(index);

    // Optional: you can enforce type check if you want strictness:
    // if c.type_ != metaffi_string8_type { return core::ptr::null_mut(); }

    c.cdt_val.string8_val
}

/// Convert CDT string8 to owned Rust String
pub unsafe fn decode_string8(params: *mut cdt, index: usize) -> String {
    let p = decode_string8_ptr(params, index);
    if p.is_null() {
        return String::new();
    }

    // metaffi_string8 is char8_t* (u8*). CStr expects i8*.
    let cstr = CStr::from_ptr(p as *const c_char);
    cstr.to_string_lossy().into_owned()
}

/// Encode Rust &str into CDT string8 (allocated via MetaFFI)
pub unsafe fn encode_string8(retvals: *mut cdt, index: usize, s: &str) {
    if retvals.is_null() {
        return;
    }

    let c = &mut *retvals.add(index);
    c.type_ = metaffi_string8_type;
    c.free_required = 1; // MetaFFI will free

    let bytes = s.as_bytes();
    let allocated = xllr_alloc_string(bytes.as_ptr() as *const c_char, bytes.len() as u64);

    // Store as metaffi_string8
    c.cdt_val.string8_val = allocated as metaffi_string8;
}

//xllr release 
#[no_mangle]
pub unsafe extern "C" fn xllr_release_handle(h: *mut cdt_metaffi_handle) {
    if h.is_null() {
        return;
    }

    // Optional safety check: only release handles created by Rust runtime
    if (*h).runtime_id != RUST_RUNTIME_ID {
        return;
    }

    // Call the per-object releaser
    if let Some(releaser) = (*h).release {
        releaser(h);
    } else {
        // If no releaser, at least free the handle struct to avoid leak
        xllr_free_memory(h as *mut core::ffi::c_void);
    }
}
