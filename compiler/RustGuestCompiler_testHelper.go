package main

/*
#cgo !windows LDFLAGS: -ldl
#cgo windows LDFLAGS: -L.

#include <stdlib.h>
#include <string.h>
#include <stdio.h>

#ifndef _WIN32
    #include <dlfcn.h>

    int call_rust_guest_test(const char* lib_path, const char* symbol_name)
    {
        void* lib_handle = dlopen(lib_path, RTLD_NOW);
        if(!lib_handle)
        {
            printf("Failed loading library %s - %s\n", lib_path, dlerror());
            return -1;
        }

        void* res = dlsym(lib_handle, symbol_name);
        if(!res)
        {
            printf("Failed loading symbol %s from %s - %s\n", symbol_name, lib_path, dlerror());
            return -1;
        }

        // For now assume: int fn(void);
        return ((int (*) (void))res)();
    }

#else   // _WIN32

    #include <windows.h>

    int call_rust_guest_test(const char* lib_path, const char* symbol_name)
    {
        HMODULE lib_handle = LoadLibraryA(lib_path);
        if(!lib_handle)
        {
            printf("Failed loading library %s - 0x%x\n", lib_path, GetLastError());
            return -1;
        }

        FARPROC res = GetProcAddress(lib_handle, symbol_name);
        if(!res)
        {
            printf("Failed loading symbol %s from %s - 0x%x\n", symbol_name, lib_path, GetLastError());
            return -1;
        }

        // For now assume: int fn(void);
        return ((int (*) (void))res)();
    }

#endif
*/
import "C"
import "unsafe"

// CallRustGuestMock loads a shared library at libPath and calls symbolName,
// assuming it has signature: extern "C" fn() -> i32 (int).
func CallRustGuestMock(libPath, symbolName string) int {
	cLib := C.CString(libPath)
	cSym := C.CString(symbolName)
	defer C.free(unsafe.Pointer(cLib))
	defer C.free(unsafe.Pointer(cSym))

	return int(C.call_rust_guest_test(cLib, cSym))
}
