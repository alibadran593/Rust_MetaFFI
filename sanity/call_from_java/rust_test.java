import api.MetaFFIRuntime;
import api.MetaFFIModule;
import metaffi.Caller;
import metaffi.MetaFFITypeInfo;

public class rust_test {

    public static void main(String[] args) throws Exception {

       
        MetaFFIRuntime Runtime = new MetaFFIRuntime("rust");
        Runtime.loadRuntimePlugin();
        String module = System.getProperty("os.name").toLowerCase().contains("win")
                ? "TestRuntime_MetaFFIGuest.dll"
                : "TestRuntime_MetaFFIGuest.so";

        MetaFFIModule mod = Runtime.loadModule(module);

        MetaFFITypeInfo[] noParams = new MetaFFITypeInfo[] {};
        MetaFFITypeInfo[] noRets   = new MetaFFITypeInfo[] {};
        Caller returnsError = mod.load("returns_an_error", noParams, noRets);
        try {
            returnsError.call();
        } catch (Exception e) {
            System.out.println("Java caught exception:");
        }
        Runtime.releaseRuntimePlugin();

   
        // ============================================================
        // Demo 1 – Normal Function Call
        // ============================================================
     

        MetaFFITypeInfo[] params = new MetaFFITypeInfo[] {
                new MetaFFITypeInfo(MetaFFITypeInfo.MetaFFITypes.MetaFFIInt64),
                new MetaFFITypeInfo(MetaFFITypeInfo.MetaFFITypes.MetaFFIInt64)
        };

        MetaFFITypeInfo[] rets = new MetaFFITypeInfo[] {
                new MetaFFITypeInfo(MetaFFITypeInfo.MetaFFITypes.MetaFFIFloat32)
        };

        Caller divNums = mod.load("div_nums", params, rets);

        Object[] out = divNums.call(3L, 2L);
        float res = ((Number) out[0]).floatValue();

        System.out.println("JAVA RES: " + res);

        if (Math.abs(res - 1.5f) > 0.0001f) {
            throw new RuntimeException("Expected 1.5 but got: " + res);
        }

        System.out.println("div_nums test passed.\n");
    }
}
