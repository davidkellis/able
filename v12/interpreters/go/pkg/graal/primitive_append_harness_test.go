package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const appendHarnessSetup = `
 static java.lang.reflect.Method copy() throws Exception {
  for(var method:Class.forName("able.prog.Program").getDeclaredMethods()) {
   var params=method.getParameterTypes();
   if(params.length==2 && params[0]==params[1] && params[0].getName().startsWith("able.prog.Array_")) {
    method.setAccessible(true);return method;
   }
  }
  throw new AssertionError("missing copy function");
 }
`

func runAppendHarness(t *testing.T, body string, sources map[string]string, want string) {
	t.Helper()
	runAppendHarnessFor(t, primitiveAppendLoop, appendHarnessSetup+body, sources, want)
}

// runAppendHarnessFor runs Java code against the compiled Able functions.
// Given sources replace the runtime classes of the same name.
func runAppendHarnessFor(t *testing.T, functions, body string, sources map[string]string, want string) {
	t.Helper()
	jar := compileJar(t, "append_harness.able", functions+"\nfn main()->void{}")
	dir := t.TempDir()
	sources["AppendHarness.java"] = "public class AppendHarness {" + body + "}"
	args := []string{"-cp", jar, "-d", dir}
	for name, text := range sources {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	java := graalJava(t)
	if out, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), args...).CombinedOutput(); err != nil {
		t.Fatalf("append oracle compile: %v\n%s", err, out)
	}
	if out, err := exec.Command(java, "-cp", dir+string(os.PathListSeparator)+jar, "AppendHarness").CombinedOutput(); err != nil || string(out) != want {
		t.Fatalf("append oracle: %v\n%s", err, out)
	}
}

func TestPrimitiveAppendOverlappingBacking(t *testing.T) {
	openJars(t)
	// Direct carrier construction exercises an overlap which ordinary aliases
	// usually represent with one Array object. It must retain forward reads.
	runAppendHarness(t, `public static void main(String[] args)throws Exception{
 var method=copy();var type=method.getParameterTypes()[0];var ctor=type.getConstructor(int.class);
 var data=type.getField("data");var size=type.getField("size");
 for(int capacity:new int[]{4,8}){
  var source=ctor.newInstance(capacity);var target=ctor.newInstance(capacity);var backing=(long[])data.get(source);
  for(int i=0;i<4;i++)backing[i]=i+1;
  data.set(target,backing);size.setInt(source,4);size.setInt(target,1);
  method.invoke(null,target,source);
  if(size.getInt(target)!=5 || size.getInt(source)!=4)throw new AssertionError("size");
  var output=(long[])data.get(target);
  if(output.length!=8)throw new AssertionError("growth");
  for(int i=0;i<5;i++)if(output[i]!=1)throw new AssertionError("lost forward overlap at "+i);
 }
 System.out.println("overlap preserved");
}`, map[string]string{}, "overlap preserved\n")
}

func TestPrimitiveAppendPollFailurePrefix(t *testing.T) {
	openJars(t)
	// A compiler oracle substitutes a deterministic polling service. Throwing at
	// the third quantum proves completed stores/capacity precede the exception.
	stub := `package able.prog;
import java.lang.invoke.*;
public final class Futures {
 public static int polls;
 public static final class Stop extends RuntimeException{}
 public static CallSite bootstrapPoll(MethodHandles.Lookup l,String n,MethodType t){return new ConstantCallSite(MethodHandles.constant(boolean.class,true).asType(t));}
 public static void poll(){if(++polls==3)throw new Stop();}
}`
	runAppendHarness(t, `public static void main(String[] args)throws Exception{
 var method=copy();var type=method.getParameterTypes()[0];var ctor=type.getConstructor(int.class);
 var data=type.getField("data");var size=type.getField("size");
 var source=ctor.newInstance(10000);var target=ctor.newInstance(0);var backing=(long[])data.get(source);
 for(int i=0;i<10000;i++)backing[i]=i;size.setInt(source,10000);
 try{method.invoke(null,target,source);throw new AssertionError("missing poll failure");}
 catch(java.lang.reflect.InvocationTargetException failure){if(!(failure.getCause() instanceof able.prog.Futures.Stop))throw failure;}
 if(able.prog.Futures.polls!=3 || size.getInt(target)!=3072)throw new AssertionError("wrong completed prefix");
 var output=(long[])data.get(target);if(output.length!=4096)throw new AssertionError("growth changed");
 for(int i=0;i<3072;i++)if(output[i]!=i)throw new AssertionError("prefix value");
 System.out.println("poll prefix preserved");
}`, map[string]string{"able/prog/Futures.java": stub}, "poll prefix preserved\n")
}
