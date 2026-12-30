package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestImportedProducerSitesReleaseRetiredCallerLoaders(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "producer_lifetime_runtime.able", "fn main(){}")
	root := t.TempDir()
	source := `package able.prog;
import java.lang.invoke.*;
import java.lang.ref.*;
import java.net.*;
import java.util.function.LongSupplier;
public final class ImportedProducerLifetime {
 static final Dyn.Symbol symbol=new Dyn.Symbol("lifetime.producer.helper");
 public static final class Facade {
  public static LongSupplier project(FieldValue value) {
   DynSpawns.Target target=(DynSpawns.Target)value.value;
   return ()->{try{return (long)target.body().invokeExact();}
    catch(Throwable failure){throw new AssertionError(failure);}};
  }
 }
 record References(WeakReference<ClassLoader> loader,WeakReference<CallSite> site,
                   WeakReference<CallSite> values){}
 static References install() throws Throwable {
  var loader=new URLClassLoader(new URL[0],ImportedProducerLifetime.class.getClassLoader());
  Class<?> caller=java.lang.reflect.Proxy.getProxyClass(loader,Runnable.class);
  symbol.update(MethodHandles.constant(long.class,7L),"()->i64",ImportedProducerLifetime.class);
  CallSite site=symbol.linkOwned(MethodType.methodType(long.class),"$able$call$i64",caller);
  var plan=new DynReferences.ValuePlan(MethodType.methodType(LongSupplier.class),Facade.class,
   caller,"lifetime","()->i64","()J");
  CallSite values=symbol.linkFunctionValue(MethodType.methodType(LongSupplier.class),caller,plan);
  LongSupplier saved=(LongSupplier)values.dynamicInvoker().invokeExact();
  long before=(long)site.dynamicInvoker().invokeExact();
  symbol.update(MethodHandles.constant(long.class,11L),"()->i64",ImportedProducerLifetime.class);
  long after=(long)site.dynamicInvoker().invokeExact();
  if(before!=7L||after!=11L)throw new AssertionError("live site failed to relink");
  LongSupplier fresh=(LongSupplier)values.dynamicInvoker().invokeExact();
  if(saved.getAsLong()!=7L||fresh.getAsLong()!=11L)
   throw new AssertionError("function values did not retain their selected versions");
  symbol.update(MethodHandles.constant(String.class,"changed"),"()->String",ImportedProducerLifetime.class);
  try {LongSupplier invalid=(LongSupplier)values.dynamicInvoker().invokeExact();
   throw new AssertionError("incompatible function value was accepted");}
  catch(KernelFailure expected){}
  if(saved.getAsLong()!=7L)throw new AssertionError("replacement changed a saved value");
  symbol.update(MethodHandles.constant(long.class,13L),"()->i64",ImportedProducerLifetime.class);
  LongSupplier repaired=(LongSupplier)values.dynamicInvoker().invokeExact();
  if(repaired.getAsLong()!=13L)throw new AssertionError("function value site did not repair");
  return new References(new WeakReference<>(loader),new WeakReference<>(site),new WeakReference<>(values));
 }
 public static void main(String[] args) throws Throwable {
  References references=install();
  for(int i=0;i<80&&(references.loader().get()!=null||references.site().get()!=null||references.values().get()!=null);i++) {
   System.gc();Thread.sleep(25);
  }
  if(references.loader().get()!=null||references.site().get()!=null||references.values().get()!=null)
   throw new AssertionError("namespace retained a retired importing loader");
  symbol.update(MethodHandles.constant(long.class,13L),"()->i64",ImportedProducerLifetime.class);
  System.out.println("ok");
 }
}`
	path := filepath.Join(root, "ImportedProducerLifetime.java")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", root, path)
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile lifetime control: %v\n%s", err, output)
	}
	run := exec.CommandContext(ctx, java, "-Xmx64m", "-cp", jar+string(os.PathListSeparator)+root, "able.prog.ImportedProducerLifetime")
	if output, err := run.CombinedOutput(); err != nil || string(output) != "ok\n" {
		t.Fatalf("imported producer lifetime: %v\n%s", err, output)
	}
}
