#include <stdio.h>
#include <stdint.h>

#include "/usr/local/metaffi/include/xllr_capi_loader.h"
#include "/usr/local/metaffi/include/metaffi_primitives.h"
#include "/usr/local/metaffi/include/cdt.h"
#include "/usr/local/metaffi/include/xcall.h"

static void die_if_err(const char* where, char* err)
{
    if(err && err[0] != '\0'){
        fprintf(stderr, "[%s] %s\n", where, err);
        xllr_free_string(err);
        _Exit(1);
    }
}

int main()
{
    // 1) Load MetaFFI core (xllr) + its C API
    const char* e = load_xllr_capi();
    if(e && e[0] != '\0'){ fprintf(stderr, "%s\n", e); return 1; }

    e = load_xllr();
    if(e && e[0] != '\0'){ fprintf(stderr, "%s\n", e); return 1; }

    // 2) Load Rust runtime plugin (this is the key MetaFFI step)
    char* err = NULL;
    xllr_load_runtime_plugin("xllr.rust", &err);
    die_if_err("xllr_load_runtime_plugin(xllr.rust)", err);

    // 3) Signature: sum_and_avg(i32,i32,i32) -> (i32, f32)
    struct metaffi_type_info params[3] = {
        { metaffi_int32_type, 0, 0 },
        { metaffi_int32_type, 0, 0 },
        { metaffi_int32_type, 0, 0 }
    };

    struct metaffi_type_info rets[2] = {
        { metaffi_int32_type, 0, 0 },
        { metaffi_float32_type, 0, 0 }
    };

    struct xcall* fn = xllr_load_entity(
        "xllr.rust",
        "TestRuntime_MetaFFIGuest.so",
        "sum_and_avg",
        params, 3,
        rets, 2,
        &err
    );
    die_if_err("xllr_load_entity(sum_and_avg)", err);

    // 4) Prepare cdts[2] => [0]=params, [1]=retvals
    struct cdts cdts_arr[2];

    cdts_arr[0].arr = xllr_alloc_cdt_array(3);
    cdts_arr[0].length = 3;

    cdts_arr[1].arr = xllr_alloc_cdt_array(2);
    cdts_arr[1].length = 2;

    // Inputs: (3,6,9) like your Python test
    cdts_arr[0].arr[0].type = metaffi_int32_type;
    cdts_arr[0].arr[0].cdt_val.int32_val = 3;

    cdts_arr[0].arr[1].type = metaffi_int32_type;
    cdts_arr[0].arr[1].cdt_val.int32_val = 6;

    cdts_arr[0].arr[2].type = metaffi_int32_type;
    cdts_arr[0].arr[2].cdt_val.int32_val = 9;

    // Return slots (types must be set)
    cdts_arr[1].arr[0].type = metaffi_int32_type;
    cdts_arr[1].arr[1].type = metaffi_float32_type;

    
    xllr_xcall_params_ret(fn, cdts_arr, &err);
    die_if_err("xllr_xcall_params_ret", err);

    int32_t sum = cdts_arr[1].arr[0].cdt_val.int32_val;
    float   avg = cdts_arr[1].arr[1].cdt_val.float32_val;

    printf("sum_and_avg(3,6,9) => sum=%d, avg=%f\n", sum, avg);

    return 0;
}
