import gc
import platform
import unittest
import collections
import sys
import os
import ctypes
from contextlib import contextmanager
import metaffi
import metaffi.metaffi_runtime
import metaffi.metaffi_module
from metaffi.metaffi_types import metaffi_type_info, MetaFFITypes


runtime: metaffi.metaffi_runtime.MetaFFIRuntime | None = None
test_runtime_module: metaffi.metaffi_module.MetaFFIModule | None = None
test_map_module: metaffi.metaffi_module.MetaFFIModule | None = None


def init():
    global runtime
    global test_runtime_module
    global test_map_module
#runtime and module managment
    runtime = metaffi.metaffi_runtime.MetaFFIRuntime('rust')
    runtime.load_runtime_plugin()
    if platform.system() == 'Windows':
        test_runtime_module = runtime.load_module('TestRuntime_MetaFFIGuest.dll')
    elif platform.system() == 'Linux':
        test_runtime_module = runtime.load_module('TestRuntime_MetaFFIGuest.so')
    else:
        raise Exception(f'Unsupported system {platform.system()}')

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


def fini():
    global runtime
    assert runtime is not None

    runtime.release_runtime_plugin()



def assert_objects_not_loaded_of_type(tc: unittest.TestCase, type_name: str):
    gc.collect()  # Force a garbage collection to update the object list
    all_objects = gc.get_objects()  # Get a list of all objects tracked by the GC

    # Convert type_name to lowercase for case-insensitive comparison
    type_name_lower = type_name.lower()

    # Find objects whose type name contains the type_name substring, case-insensitively
    specific_type_objects = [obj for obj in all_objects if type_name_lower in type(obj).__name__.lower()]

    if len(specific_type_objects) > 0:
        print(f"Found {len(specific_type_objects)} objects of type(s) containing '{type_name}'")
        for obj in specific_type_objects:
            print(f"Object: {obj}, Type: {type(obj).__name__}")
        tc.fail(f"Found {len(specific_type_objects)} objects of type(s) containing '{type_name}'")


class TestSanity(unittest.TestCase):

    @classmethod
    def setUpClass(cls):
        init()
       

    @classmethod
    def tearDownClass(cls):
        fini()

    # def test_hello_world(self):
    #     global test_runtime_module
    #     assert test_runtime_module is not None
    #     # load hello world
    #     hello_world = test_runtime_module.load_entity('say_hello',None, None)
    #     hello_world()

    #     del hello_world
    #     assert_objects_not_loaded_of_type(self, 'MetaFFIEntity')
    def test_sum_i64_array_param(self):
        global test_runtime_module
        assert test_runtime_module is not None
        params_type = [metaffi_type_info(MetaFFITypes.metaffi_int64_array_type)]
        ret_type = [metaffi_type_info(MetaFFITypes.metaffi_int64_type)]
    
        sum_i64 = test_runtime_module.load_entity("sum_i64", params_type, ret_type)
        values = [1, 2, 3, 4, 5]
        res = sum_i64(values)
        print("[Python] sum_i64 result:", res, "type:", type(res))
        self.assertEqual(res, 15)

        del sum_i64
        assert_objects_not_loaded_of_type(self, "MetaFFIEntity")
    def test_div_nums(self):
        global test_runtime_module
        assert test_runtime_module is not None

        params_type = [metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_int64_type),
                metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_int64_type)]
        ret_type = [metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_float32_type)]
       
        div_integers = test_runtime_module.load_entity('div_nums', params_type, ret_type)

        res = div_integers(3, 2)
        print("PY RES:", res, type(res))
        self.assertEqual(res, 1.5, 'Expected 1, got: ' + str(res))
       

        del div_integers
        assert_objects_not_loaded_of_type(self, 'MetaFFIEntity')
    def test_div_nums_divide_by_zero(self):
        global test_runtime_module, runtime
        assert test_runtime_module is not None

        params_type = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int64_type),
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int64_type)
        ]

        ret_type = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_float32_type)
        ]

        div_integers = test_runtime_module.load_entity(
            'div_nums', params_type, ret_type
        )

        print("Calling div_nums(3, 0) — expecting panic handling")

        try:
            res = div_integers(3, 0)
            print("Returned value:", res)
        except Exception as e:
            print("Python exception raised:", e)

    # Try to fetch MetaFFI last error
        err = None
        if runtime is not None and hasattr(runtime, "get_last_error"):
            err = runtime.get_last_error()

        print("MetaFFI last error:", err)

        del div_integers
        assert_objects_not_loaded_of_type(self, 'MetaFFIEntity')

    def test_greet_string(self):
        global test_runtime_module
        assert test_runtime_module is not None

        params_type = [
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_string8_type),
        ]
        ret_type = [
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_string8_type),
        ]

        greet = test_runtime_module.load_entity('greet', params_type, ret_type)

        res = greet("Ali")
        print("greet =>", res)
        self.assertTrue(isinstance(res, str))
        self.assertEqual(res, "hi Ali")

        del greet
        assert_objects_not_loaded_of_type(self, 'MetaFFIEntity')

    def test_strlen(self):
        global test_runtime_module
        assert test_runtime_module is not None

        params_type = [
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_string8_type),
        ]
        ret_type = [
        metaffi.metaffi_types.metaffi_type_info(metaffi.metaffi_types.MetaFFITypes.metaffi_uint64_type),
        ]

        strlen = test_runtime_module.load_entity('strlen', params_type, ret_type)

        self.assertEqual(strlen("abcd"), 4)

        del strlen
        assert_objects_not_loaded_of_type(self, 'MetaFFIEntity')
    def test_returns_an_error(self):
        global test_runtime_module, runtime
        assert test_runtime_module is not None

        returns_error = test_runtime_module.load_entity("returns_an_error", [], [])

    # Call should NOT crash the process
        returns_error()

    # Try to fetch error (different bindings expose it differently)
        err = None
        if runtime is not None and hasattr(runtime, "get_last_error"):
            err = runtime.get_last_error()
        elif hasattr(metaffi, "get_last_error"):
            err = metaffi.get_last_error()
        elif hasattr(metaffi.metaffi_runtime, "get_last_error"):
            err = metaffi.metaffi_runtime.get_last_error()

        print("MetaFFI last error:", err)

    # If you found an API, assert it contains your message
        if err is not None:
            self.assertIn("ReturnsAnError", str(err))

        del returns_error
        assert_objects_not_loaded_of_type(self, "MetaFFIEntity")
  
        print("MetaFFI last error:", err)

    def test_sum_and_avg(self):
        global test_runtime_module
        assert test_runtime_module is not None

        params_type = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),
        ]

        ret_type = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type),
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_float32_type),
        ]

        sum_and_avg = test_runtime_module.load_entity(
            'sum_and_avg', params_type, ret_type
        )

        res = sum_and_avg(3, 6, 9)
        print("sum_and_avg result:", res, type(res))

        self.assertEqual(res[0], 18)
        self.assertAlmostEqual(res[1], 6.0, places=5)
        del sum_and_avg
        assert_objects_not_loaded_of_type(self, 'MetaFFIEntity')
    def test_point(self):
        global test_runtime_module
        assert test_runtime_module is not None

        const_params = [metaffi_type_info(MetaFFITypes.metaffi_int32_type),metaffi_type_info(MetaFFITypes.metaffi_int32_type),]
        const_ret = [metaffi_type_info(MetaFFITypes.metaffi_handle_type),]

        point_new = test_runtime_module.load_entity("Point_new", const_params, const_ret)
        with suppress_output():
            p1 = point_new(10, 20)

        print("Point_new returned handle:", "type:", type(p1))
        self.assertIsNotNone(p1)

        sum_params = [metaffi_type_info(MetaFFITypes.metaffi_handle_type),]
        sum_ret = [metaffi_type_info(MetaFFITypes.metaffi_int32_type),]
        point_sum = test_runtime_module.load_entity("Point_sum", sum_params, sum_ret)
        res = point_sum(p1)

        print("Point_sum(handle) =>", res)
        self.assertEqual(res, 30)

        rel_params = [metaffi_type_info(MetaFFITypes.metaffi_handle_type),]
        rel_ret = []

        point_release = test_runtime_module.load_entity("Point_ReleasePoint", rel_params, rel_ret)
        point_release(p1)

        print("Point released successfully")

        del point_sum
        del point_release
        del point_new
        del p1

        assert_objects_not_loaded_of_type(self, "MetaFFIEntity")

    def test_make_point_function_returns_handle(self):
        global test_runtime_module
        assert test_runtime_module is not None

        # make_point() -> HANDLE (alias: Point)
        params_type = []
        ret_type = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_handle_type
            ),
        ]

        make_point = test_runtime_module.load_entity("make_point", params_type, ret_type)

        p1 = make_point()
        print("make_point handle:", p1, type(p1))
        self.assertIsNotNone(p1)

        # ---- call Point.sum(handle) -> int32 ----
        sum_params = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_handle_type
            ),
        ]
        sum_ret = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_int32_type
            ),
        ]

        point_sum = test_runtime_module.load_entity("Point_sum", sum_params, sum_ret)

        res = point_sum(p1)
        print("make_point().sum() =>", res, type(res))

        self.assertEqual(res, 15)

        # ---- release handle ----
        rel_params = [
            metaffi.metaffi_types.metaffi_type_info(
                metaffi.metaffi_types.MetaFFITypes.metaffi_handle_type
            ),
        ]
        rel_ret = []

        point_release = test_runtime_module.load_entity("Point_ReleasePoint", rel_params, rel_ret)
        point_release(p1)

        # cleanup
        del point_sum
        del point_release
        del make_point
        del p1

        assert_objects_not_loaded_of_type(self, "MetaFFIEntity")
    

if __name__ == '__main__':
    unittest.main()
import sys, os
sys.stdout.flush()

