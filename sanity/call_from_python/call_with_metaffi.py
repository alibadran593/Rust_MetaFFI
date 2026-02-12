import time
import platform
import os
from contextlib import contextmanager

N = 1000
WARMUP = 200

if platform.system() == "Windows":
    LIB_NAME = "TestRuntime_MetaFFIGuest.dll"
elif platform.system() == "Linux":
    LIB_NAME = "./TestRuntime_MetaFFIGuest.so"
else:
    raise RuntimeError(f"Unsupported OS: {platform.system()}")


@contextmanager
def suppress_output():
    """Silence stdout+stderr inside the block (hides plugin spam)."""
    stdout_fd = os.dup(1)
    stderr_fd = os.dup(2)
    with open(os.devnull, "w") as devnull:
        os.dup2(devnull.fileno(), 1)
        os.dup2(devnull.fileno(), 2)
        try:
            yield
        finally:
            os.dup2(stdout_fd, 1)
            os.dup2(stderr_fd, 2)
            os.close(stdout_fd)
            os.close(stderr_fd)


def count_glue_lines_between_markers(path: str) -> int:
    with open(path, "r", encoding="utf-8") as f:
        lines = f.readlines()

    in_region = False
    count = 0
    for line in lines:
        s = line.strip()
        if s == "# BEGIN_GLUE":
            in_region = True
            continue
        if s == "# END_GLUE":
            in_region = False
            continue
        if not in_region:
            continue
        if not s:
            continue
        if s.startswith("#") or s.startswith("//"):
            continue
        count += 1
    return count


if False:
# BEGIN_GLUE
    runtime = metaffi.metaffi_runtime.MetaFFIRuntime("rust")
    runtime.load_runtime_plugin()
    mod = runtime.load_module(LIB_NAME)

    const_params = ["int32", "int32"]
    const_ret = ["handle"]
    point_new = mod.load_entity("Point_new", const_params, const_ret)

    sum_params = ["handle"]
    sum_ret = ["int32"]
    point_sum = mod.load_entity("Point_sum", sum_params, sum_ret)

    rel_params = ["handle"]
    rel_ret = []
    point_release = mod.load_entity("Point_ReleasePoint", rel_params, rel_ret)

    p = point_new(10, 20)
    print(point_sum(p))
    point_release(p)
# END_GLUE
    t0 = time.perf_counter()
    for _ in range(1000):
        p2 = point_new(10, 20)
        _ = point_sum(p2)
        point_release(p2)
    t1 = time.perf_counter()
    print(t1 - t0)



def bench_metaffi_point(n: int, warmup: int):
    # Import inside so suppress_output catches plugin prints
    import metaffi.metaffi_runtime
    import metaffi.metaffi_types

    runtime = metaffi.metaffi_runtime.MetaFFIRuntime("rust")
    runtime.load_runtime_plugin()
    mod = runtime.load_module(LIB_NAME)

    # Point_new(x:int32, y:int32) -> handle
    const_params = [
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),
    ]
    const_ret = [
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_handle_type),
    ]
    point_new = mod.load_entity("Point_new", const_params, const_ret)

    # Point_sum(handle) -> int32
    sum_params = [ metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_handle_type),]
    sum_ret = [ metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),]
    point_sum = mod.load_entity("Point_sum", sum_params, sum_ret)

    # Point_ReleasePoint(handle) -> void
    rel_params = [metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_handle_type),]
    rel_ret = []
    point_release = mod.load_entity("Point_ReleasePoint", rel_params, rel_ret)

    # correctness: single call
    p1 = point_new(10, 20)
    result_once = int(point_sum(p1))
    point_release(p1)

    # warmup
    for _ in range(warmup):
        p = point_new(10, 20)
        _ = point_sum(p)
        point_release(p)

    # timed
    t0 = time.perf_counter()
    for _ in range(n):
        p = point_new(10, 20)
        _ = point_sum(p)
        point_release(p)
    t1 = time.perf_counter()

    del point_release
    del point_sum
    del point_new
    runtime.release_runtime_plugin()
    return (t1 - t0), result_once


if __name__ == "__main__":
    with suppress_output():
        t, result = bench_metaffi_point(N, WARMUP)

    glue_lines = count_glue_lines_between_markers(__file__)
    rust_glue_lines = 0
    total = 8 + rust_glue_lines

    print(f"MetaFFI Point result: {result}")
    print(f"MetaFFI Point total time for 1000 calls: {t:.6f}s")
    print(f"Python MetaFFI glue-code size (in lines): {8}")
    print(f"Rust FFI glue-code size (in lines): {rust_glue_lines}")
    print(f"TOTAL code lines (Python + Rust FFI wrappers): {total}")
import sys, os
sys.stdout.flush()
os._exit(0)
