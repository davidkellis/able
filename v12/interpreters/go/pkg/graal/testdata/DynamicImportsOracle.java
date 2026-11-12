package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;

public final class DynamicImportsOracle {
    private static void check(boolean valid) {
        if (!valid) throw new AssertionError("dynamic import context invariant");
    }
    public static void main(String[] args) throws Throwable {
        DynPackage pkg=Dyn.defPackage("retained.imports");
        Dyn.define(pkg,"import able.kernel.{HashMap::Maps}\nfn value()->i64 {map:Maps String i64:=#<String,i64>{\"a\":17};map.raw_get(\"a\") or {0_i64}}");
        MethodHandle value=Dyn.bootstrap(MethodHandles.publicLookup(),"value",MethodType.methodType(long.class),"retained.imports","value").dynamicInvoker();
        check((long)value.invokeExact()==17);
        Dyn.define(Dyn.defPackage("retained.imports"),"fn value()->i64 {map:Maps String i64:=#<String,i64>{\"a\":19};map.raw_get(\"a\") or {0_i64}}");
        check((long)value.invokeExact()==19);
        try {
            Dyn.define(pkg,"package changed;fn value()->i64 {map:Maps String i64:=#<String,i64>{};map.raw_size() as i64}");
            throw new AssertionError("parent imports leaked to relative child");
        } catch (IllegalStateException expected) {}
        Dyn.define(pkg,"package changed;import able.kernel.{HashMap::Maps};fn value()->i64 {map:Maps String i64:=#<String,i64>{\"a\":23};map.raw_get(\"a\") or {0_i64}}");
        MethodHandle child=Dyn.bootstrap(MethodHandles.publicLookup(),"value",MethodType.methodType(long.class),"retained.imports.changed","value").dynamicInvoker();
        check((long)child.invokeExact()==23);
        check((long)value.invokeExact()==19);
        try {
            Dyn.define(pkg,"import nonexistent.bad.{poison}\nfn value()->i64 {23_i64}");
            throw new AssertionError("bad import accepted");
        } catch (IllegalStateException expected) {}
        check((long)value.invokeExact()==19);
        try {
            Dyn.define(Dyn.defPackage("separate.imports"),"fn value()->i64 {map:Maps String i64:=#<String,i64>{};map.raw_size() as i64}");
            throw new AssertionError("import leaked to another package");
        } catch (IllegalStateException expected) {}
        Dyn.define(pkg,"fn value()->i64 {map:Maps String i64:=#<String,i64>{\"a\":29};map.raw_get(\"a\") or {0_i64}}");
        check((long)value.invokeExact()==29);
        System.out.println("dynamic imports oracle passed aliases, package preambles, isolation and failed definitions");
    }
}
