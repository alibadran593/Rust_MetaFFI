import time
import ctypes
import platform

N = 1000
WARMUP = 200

# ---- paths you already know ----
if platform.system() == "Windows":
    LIB_NAME = "/code/metaffi4/sanity/call_from_python/plain_ffi/target/release/libplain_ffi.dll"
elif platform.system() == "Linux":
    LIB_NAME = "/code/metaffi4/sanity/call_from_python/plain_ffi/target/release/libplain_ffi.so"
else:
    raise RuntimeError("Unsupported OS")

RUST_FILE = "/code/metaffi4/sanity/call_from_python/plain_ffi/src/lib.rs"
PY_FILE   = __file__  # this script


def count_nonempty_noncomment_lines(text: str) -> int:
    n = 0
    for line in text.splitlines():
        s = line.strip()
        if not s:
            continue
        if s.startswith("//") or s.startswith("#"):
            continue
        n += 1
    return n


def count_lines_in_file(path: str) -> int:
    with open(path, "r", encoding="utf-8") as f:
        return count_nonempty_noncomment_lines(f.read())


def count_rust_ffi_wrapper_lines(path: str) -> int:
    """
    Counts only the FFI-exported wrappers that matter for plain FFI:
    - #[no_mangle]
    - pub extern "C" fn ...
    and their bodies until the matching closing brace.
    """
    with open(path, "r", encoding="utf-8") as f:
        lines = f.readlines()

    in_wrapper = False
    brace_depth = 0
    collected = []

    for line in lines:
        s = line.strip()

        # detect start (either the attribute line or the fn line)
        if not in_wrapper and (s.startswith("#[no_mangle]") or ("pub extern \"C\" fn" in s)):
            in_wrapper = True
            brace_depth = 0

        if in_wrapper:
            collected.append(line)

            # track braces to know when function ends
            brace_depth += line.count("{")
            brace_depth -= line.count("}")

            # end when we've seen at least one '{' and returned to 0
            if brace_depth == 0 and "}" in line:
                in_wrapper = False

    return count_nonempty_noncomment_lines("".join(collected))


def bench_plain_ffi_point(n: int, warmup: int):
    lib = ctypes.CDLL(LIB_NAME)

    # --- prototypes ---
    lib.point_new_c.argtypes = (ctypes.c_int32, ctypes.c_int32)
    lib.point_new_c.restype  = ctypes.c_void_p

    lib.point_sum_c.argtypes = (ctypes.c_void_p,)
    lib.point_sum_c.restype  = ctypes.c_int32

    lib.point_free_c.argtypes = (ctypes.c_void_p,)
    lib.point_free_c.restype  = None

    # ---- single call (proof of correctness) ----
    p = lib.point_new_c(10, 20)
    result_once = int(lib.point_sum_c(p))
    lib.point_free_c(p)

    # --- warmup ---
    for _ in range(warmup):
        p = lib.point_new_c(10, 20)
        _ = lib.point_sum_c(p)
        lib.point_free_c(p)

    # --- timed ---
    t0 = time.perf_counter()
    for _ in range(n):
        p = lib.point_new_c(10, 20)
        _ = lib.point_sum_c(p)
        lib.point_free_c(p)
    t1 = time.perf_counter()

    return (t1 - t0), result_once


if __name__ == "__main__":
    t, result = bench_plain_ffi_point(N, WARMUP)


    py_loc_total = count_lines_in_file(PY_FILE)
    rust_loc_total = count_lines_in_file(RUST_FILE)
    rust_loc_ffi = count_rust_ffi_wrapper_lines(RUST_FILE)

    
    total_loc_minimal = py_loc_total + rust_loc_ffi
    total_loc_wholefile = py_loc_total + rust_loc_total

    print(f"Plain FFI Point result : {result}")
    print(f"Plain FFI Point total time for {N} calls: {t:.6f}s")
    print(f"Python FFI glue-code size (in lines): {py_loc_total}")
    print(f"Rust FFI glue-code size (in lines): {rust_loc_ffi}")
    print(f"TOTAL LOC (Python + Rust FFI wrappers): {total_loc_minimal}")

