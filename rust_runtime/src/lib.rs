
use std::ffi::{c_char, c_void, CStr, CString};
use std::ptr;
use libloading::{Library, Symbol};
pub mod metaffi_types;
pub mod cdt;
pub mod guest_api;
pub use metaffi_types::*;
pub use cdt::*;
pub use guest_api::*;
type EP_NoParamsNoRet = extern "C" fn(*mut c_void, *mut *mut c_char);
type EP_WithCDTS      = extern "C" fn(*mut c_void, *mut cdts, *mut *mut c_char);
pub const RUST_RUNTIME_ID: u64 = 0x52555354; // 'RUST' 

#[repr(C)]
pub struct XCall {

    pub pxcall_and_context: [*mut c_void; 2],
}
#[no_mangle]
pub extern "C" fn load_runtime(_err: *mut *mut c_char) -> *mut c_void {
    ptr::null_mut()
}

#[no_mangle]
pub extern "C" fn free_runtime(_runtime_context: *mut c_void) {
    
}

#[no_mangle]
pub extern "C" fn load_entity(
    _module_path: *const c_char,
    entity_name: *const c_char,
    _params_types: *mut c_void,
    _params_count: i8,
    _retvals_types: *mut c_void,
    _retvals_count: i8,
    _err: *mut *mut c_char,
) -> *mut XCall {
    eprintln!("calling load entity function");

    let mut func_name = unsafe {
        if entity_name.is_null() {
            eprintln!("entity_name is NULL");
            return ptr::null_mut();
        }
        match CStr::from_ptr(entity_name).to_str() {
            Ok(s) => {
                eprintln!("Requested entity_name: {}", s);
                s.to_owned()
            }
            Err(e) => { 
                return ptr::null_mut();
            }
        }
    }; 
    func_name.insert_str(0, "EntryPoint_");
    let path_str = unsafe {
        if _module_path.is_null() {
            return ptr::null_mut();
        }
        match CStr::from_ptr(_module_path).to_str() {
            Ok(s) => {
                
                s.to_owned()
            }
            Err(e) => {
                
                return ptr::null_mut();
            }
        }
    };

    eprintln!("loading library: {}", path_str);

    let abs_path = std::fs::canonicalize(&path_str).unwrap();

    let lib = match unsafe { Library::new(&abs_path) } {
        Ok(lib) => {
            Box::leak(Box::new(lib))
        }
        Err(e) => {
            eprintln!("ERROR loading library: {}", e);
            return ptr::null_mut();
        }
    };

    

    unsafe {
    let symbol: Symbol<*mut c_void> = match lib.get(func_name.as_bytes()) {
        Ok(s) => s,
        Err(e) => {
            eprintln!("ERROR loading symbol: {}", e);
            return ptr::null_mut();
        }
    };

    let f_ptr: *mut c_void = *symbol;
        let xcall = XCall {
          pxcall_and_context: [f_ptr, ptr::null_mut()],
        };
        let xcall_ptr = Box::into_raw(Box::new(xcall));
        xcall_ptr
    }
}


// free_xcall ---
#[no_mangle]
pub extern "C" fn free_xcall(p: *mut XCall, _err: *mut *mut c_char) {
    if !p.is_null() {
        unsafe { drop(Box::from_raw(p)); }
    }
}

//  xcall_functions

#[no_mangle]
pub extern "C" fn xcall_no_params_no_ret(px: *mut XCall, out_err: *mut *mut c_char) {
    eprintln!("[xllr.rust] xcall_no_params_no_ret called out_err={:p}", out_err);
    unsafe {
        let ep = px.as_ref().unwrap().pxcall_and_context[0];
        let ctx = px.as_ref().unwrap().pxcall_and_context[1];
        let f: EP_NoParamsNoRet = std::mem::transmute(ep);
        f(ctx, out_err);
        eprintln!("[xllr.rust] after call, *out_err={:p}", if out_err.is_null() { ptr::null_mut() } else { *out_err });
    }
}

#[no_mangle]
pub extern "C" fn xcall_params_ret(px: *mut XCall, params_ret: *mut cdts, out_err: *mut *mut c_char) {
    unsafe {
        let ep = px.as_ref().unwrap().pxcall_and_context[0];
        let ctx = px.as_ref().unwrap().pxcall_and_context[1];
        let f: EP_WithCDTS = std::mem::transmute(ep);
        f(ctx, params_ret, out_err);
    }
}

#[no_mangle]
pub extern "C" fn xcall_no_params_ret(px: *mut XCall, return_values: *mut cdts, out_err: *mut *mut c_char) {
    unsafe {
        let ep = px.as_ref().unwrap().pxcall_and_context[0];
        let ctx = px.as_ref().unwrap().pxcall_and_context[1];
        let f: EP_WithCDTS = std::mem::transmute(ep);
        f(ctx, return_values, out_err);
    }
}

#[no_mangle]
pub extern "C" fn xcall_params_no_ret(px: *mut XCall, parameters: *mut cdts, out_err: *mut *mut c_char) {
    unsafe {
        let ep = px.as_ref().unwrap().pxcall_and_context[0];
        let ctx = px.as_ref().unwrap().pxcall_and_context[1];
        let f: EP_WithCDTS = std::mem::transmute(ep);
        f(ctx, parameters, out_err);
    }
}

#[no_mangle]
pub extern "C" fn make_callable(
    _make_callable_context: *mut c_void,
    
    _params_types: *mut c_void,
    _params_count: i8,
    _retvals_types: *mut c_void,

    _retval_count: i8,
    err: *mut *mut c_char,
) -> *mut XCall {
    
    unsafe {
        if !err.is_null() {
            let msg = CString::new("make_callable not implemented").unwrap();
            *err = msg.into_raw(); // MetaFFI will free it later
        }
    }
    ptr::null_mut()
}
