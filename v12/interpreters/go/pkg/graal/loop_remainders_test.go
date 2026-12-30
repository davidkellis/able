package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoopRemaindersPreserveValuesAndBudgets(t *testing.T) {
	openJars(t)
	source := `fn fill(n:i64)->Array i64 {data:Array i64:=[];i:=0_i64;while i<n {data.push(i%251_i64+(i%7_i64)*1000_i64);i+=1_i64};data}
 fn followed(n:i64)->i64 {data:Array i64:=[];i:=0_i64;while i<n {data.push(i%251_i64+(i%7_i64)*1000_i64);i+=1_i64};j:=0_i64;while j<13_i64 {j+=1_i64};data.length as i64+j}
 fn fail(n:i64)->Array i64 {data:Array i64:=[];i:=0_i64;while i<n {data.push((i%251_i64)//(1030_i64-i));i+=1_i64};data}
 fn main()->void {}`
	jar := compileJar(t, "private_chunks.able", source)
	dir := t.TempDir()
	stub := `package able.prog;
 import java.lang.invoke.*;
 public final class Futures {
  public static int polls;
  public static CallSite bootstrapPoll(MethodHandles.Lookup lookup,String name,MethodType type){return new ConstantCallSite(MethodHandles.constant(boolean.class,true).asType(type));}
  public static void poll(){polls++;}
 }`
	oracle := `public class ChunkCheck {
 public static void main(String[] args)throws Exception {
  var program=Class.forName("able.prog.Program");var fill=program.getMethod("fill",long.class);var followed=program.getMethod("followed",long.class);
  for(int n:new int[]{0,1,17,1010,1011,1023,1024,1025,2048,2050,131072,131073}){
   able.prog.Futures.polls=0;var value=fill.invoke(null,(long)n);var type=value.getClass();
   if(type.getField("size").getInt(value)!=n)throw new AssertionError("length "+n);
   long[] data=(long[])type.getField("data").get(value);
   for(int i=0;i<n;i++)if(data[i]!=(i%251L)+(i%7L)*1000L)throw new AssertionError("element "+i);
   if(able.prog.Futures.polls!=n/1024)throw new AssertionError("fill budget "+n+" "+able.prog.Futures.polls);
   able.prog.Futures.polls=0;
   if(((Long)followed.invoke(null,(long)n))!=n+13L||able.prog.Futures.polls!=(n+13)/1024)throw new AssertionError("remaining budget "+n+" "+able.prog.Futures.polls);
  }
  able.prog.Futures.polls=0;
  try{program.getMethod("fail",long.class).invoke(null,4000L);throw new AssertionError("missing failure");}
  catch(java.lang.reflect.InvocationTargetException failure){if(!failure.getCause().getClass().getSimpleName().equals("Raised")||able.prog.Futures.polls!=1)throw new AssertionError("failure order",failure);}
  System.out.println("chunk source operations and scheduler budgets preserved");
 }} `
	for name, body := range map[string]string{"able/prog/Futures.java": stub, "ChunkCheck.java": oracle} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, filepath.Join(dir, "able/prog/Futures.java"), filepath.Join(dir, "ChunkCheck.java"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("oracle compile: %v\n%s", err, out)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", dir+string(os.PathListSeparator)+jar, "ChunkCheck")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "chunk source operations and scheduler budgets preserved\n" {
		t.Fatalf("oracle: %v\n%s", err, out)
	}
}

func TestLoopRemaindersReachCanonicalPipe(t *testing.T) {
	openJars(t)
	source, err := os.ReadFile("../../../../graal/benchmarks/concurrency/pipe_stream.able")
	if err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(entry, source, 0600); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "pipe.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	out, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	bodyText := string(out)
	if start := strings.Index(bodyText, "static long run("); start >= 0 {
		bodyText = bodyText[start:]
	} else {
		t.Fatal("missing run body")
	}
	if err != nil || strings.Count(bodyText, "long 251l") < 3 || !strings.Contains(bodyText, "highestOneBit") {
		t.Fatalf("canonical private construction must reach chunk lowering: %v\n%s", err, out)
	}
}

func TestLoopRemaindersKeepOriginalFallbacks(t *testing.T) {
	source := `fn flags(n:i64)->Array bool {a:Array bool:=[];i:=0_i64;while i<n {a.push(i%7_i64==0_i64);i+=1_i64};a}
 fn offset(n:i64)->Array i64 {a:Array i64:=[];i:=-3_i64;while i<n {a.push(i%251_i64);i+=1_i64};a}
 fn stride(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i%7_i64);i+=2_i64};a}
 fn variable(n:i64,d:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i%d);i+=1_i64};a}
 fn large(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i%9223372036854775807_i64);i+=1_i64};a}
 fn main()->void {print(flags(9_i64));print(offset(3_i64));print(stride(21_i64));print(variable(6_i64,-3_i64));print(large(5_i64));do {variable(3_i64,0_i64)} rescue {case e:Error=>print(e.message())}}`
	want := "[true, false, false, false, false, false, false, true, false]\n[248, 249, 250, 0, 1, 2]\n[0, 2, 4, 6, 1, 3, 5, 0, 2, 4, 6]\n[0, 1, 2, 0, 1, 2]\n[0, 1, 2, 3, 4]\ndivision by zero\n"
	if got := runJar(t, graalJava(t), compileJar(t, "remainder_fallbacks.able", source)); got != want {
		t.Fatalf("fallback values: %q", got)
	}
}

func TestLoopRemaindersKeepLiteralDiagnostics(t *testing.T) {
	for _, literal := range []string{"251_i8", "257_u8", "2147483649_i32"} {
		source := "fn fill(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i%" + literal + ");i+=1_i64};a};fn main()->void {}"
		if _, err := compileSource("invalid_remainder.able", []byte(source), false); err == nil {
			t.Fatalf("invalid literal %s was erased", literal)
		}
	}
}
