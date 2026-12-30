package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestImportedProducerFutureFunctionValueChecksPayloadOwner(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "producer_future_owner.able", "fn main(){}")
	root := t.TempDir()
	source := `package able.prog;
import java.lang.invoke.*;
import java.util.Base64;
import java.util.concurrent.FutureTask;
public final class ProducerFutureOwner {
 public static final class Payload {}
 static int projected;
 public static final class Facade {
  public static Runnable project(FieldValue value) {projected++;return ()->{};}
 }
 static Class<?> isolated() throws Exception {
  String name=Payload.class.getName();
  byte[] bytes;
  try(var input=Payload.class.getResourceAsStream("/"+name.replace('.','/')+".class")) {
   bytes=input.readAllBytes();
  }
  var loader=new ClassLoader(ProducerFutureOwner.class.getClassLoader()) {
   protected Class<?> loadClass(String requested,boolean resolve) throws ClassNotFoundException {
    if(!requested.equals(name))return super.loadClass(requested,resolve);
    synchronized(getClassLoadingLock(requested)) {
     Class<?> result=findLoadedClass(requested);
     if(result==null)result=defineClass(requested,bytes,0,bytes.length);
     if(resolve)resolveClass(result);
     return result;
    }
   }
  };
  return Class.forName(name,false,loader);
 }
 public static void main(String[] args) throws Throwable {
  Class<?> caller=isolated(),other=isolated();
  String classes=Base64.getUrlEncoder().withoutPadding().encodeToString(Payload.class.getName().getBytes(java.nio.charset.StandardCharsets.UTF_8));
  String tag="future:"+"0".repeat(64)+":"+classes+":unsupported";
  String shape="()->"+tag;
  MethodType site=MethodType.methodType(Runnable.class);
  var plan=new DynReferences.ValuePlan(site,Facade.class,caller,"test",shape,"()Ljava/util/concurrent/FutureTask;");
  MethodHandle body=MethodHandles.constant(FutureTask.class,new FutureTask<Object>(()->null));
  Runnable good=(Runnable)plan.getter("keep",body,shape,caller).invokeExact();
  try {
   Runnable bad=(Runnable)plan.getter("keep",body,shape,other).invokeExact();
   throw new AssertionError("same named payload from another loader was accepted");
  } catch(KernelFailure expected) {
   if(!expected.getMessage().contains("payload owner"))throw expected;
  }
  if(projected!=1)throw new AssertionError("invalid payload reached facade projection");
  Runnable repaired=(Runnable)plan.getter("keep",body,shape,caller).invokeExact();
  if(projected!=2)throw new AssertionError("compatible owner did not repair");
  System.out.println("ok");
 }
}`
	path := filepath.Join(root, "ProducerFutureOwner.java")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", root, path)
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile payload owner control: %v\n%s", err, output)
	}
	run := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+root, "able.prog.ProducerFutureOwner")
	if output, err := run.CombinedOutput(); err != nil || string(output) != "ok\n" {
		t.Fatalf("producer payload owner: %v\n%s", err, output)
	}
}
