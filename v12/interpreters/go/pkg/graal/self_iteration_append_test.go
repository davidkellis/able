package graal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDerivedSelfIterationInStrictSource(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "14_01_derived_self_iteration", "main.able")
	jar := filepath.Join(t.TempDir(), "self.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("derived implementing Self rejected: %d", code)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n1\n11\n1\n" {
		t.Fatalf("recursive iteration Self: %q", got)
	}
}

const nativeAppendChunkSource = `fn fill(data:Array i64,start:i64,n:i64)->i64 {
 i:=start
 while i<n {data.push(i);i+=1_i64}
 i
}
fn main()->void {}`

func TestNativeAppendLoopPreservesPollPrefix(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "append_chunk_poll.able", nativeAppendChunkSource)
	dir := t.TempDir()
	sources := map[string]string{
		"able/prog/Futures.java": `package able.prog;
import java.lang.invoke.*;
public final class Futures {
 public static int polls;
 public static final class Stop extends RuntimeException {}
 public static CallSite bootstrapPoll(MethodHandles.Lookup l,String n,MethodType t){return new ConstantCallSite(MethodHandles.constant(boolean.class,true).asType(t));}
 public static void poll(){if(++polls==3)throw new Stop();}
}`,
		"ChunkHarness.java": `public class ChunkHarness {
 public static void main(String[] args)throws Exception {
  var program=Class.forName("able.prog.Program");java.lang.reflect.Method fill=null;
  for(var method:program.getMethods())if(method.getName().equals("fill"))fill=method;
  if(fill==null)throw new AssertionError("fill");
  var type=fill.getParameterTypes()[0];var value=type.getConstructor(int.class).newInstance(0);
  try{fill.invoke(null,value,0L,10000L);throw new AssertionError("missing poll");}
  catch(java.lang.reflect.InvocationTargetException e){if(!(e.getCause() instanceof able.prog.Futures.Stop))throw e;}
  if(able.prog.Futures.polls!=3||type.getField("size").getInt(value)!=3072)throw new AssertionError("prefix length");
  long[] data=(long[])type.getField("data").get(value);
  if(data.length!=4096)throw new AssertionError("growth");
  for(int i=0;i<3072;i++)if(data[i]!=i)throw new AssertionError("prefix value");
  System.out.println("prefix preserved");
 }
}`,
	}
	args := []string{"-cp", jar, "-d", dir}
	for name, source := range sources {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	java := graalJava(t)
	if out, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), args...).CombinedOutput(); err != nil {
		t.Fatalf("oracle compile: %v\n%s", err, out)
	}
	if out, err := exec.Command(java, "-cp", dir+string(os.PathListSeparator)+jar, "ChunkHarness").CombinedOutput(); err != nil || string(out) != "prefix preserved\n" {
		t.Fatalf("prefix oracle: %v\n%s", err, out)
	}
}

func TestNativeAppendLoopRetainsCastAndGrowth(t *testing.T) {
	source := `fn fill(data:Array u8,start:i64,n:i64)->i64 {
 i:=start
 while i<n {data.push((i%251_i64) as u8);i+=1_i64}
 i
}
fn main()->void {
 started:Channel i32:=Channel.new(1);gate:Channel i32:=Channel.new(0)
 held:=spawn{started.send(1);gate.receive();void};started.receive()
`
	var want strings.Builder
	for _, row := range [][2]int64{{0, 0}, {3, 2}, {-3, 4}, {0, 1023}, {0, 1024}, {0, 1025}, {7, 2052}} {
		source += fmt.Sprintf("do{a:Array u8:=[];print(fill(a,%d_i64,%d_i64));print(a.size());total:=0_i64;for value in a {total=total.wrapping_add(value as i64)};print(total)}\n", row[0], row[1])
		index, total, count := row[0], int64(0), int64(0)
		for index < row[1] {
			v := index % 251
			if v < 0 {
				v += 251
			}
			total += v
			index++
			count++
		}
		fmt.Fprintf(&want, "%d\n%d\n%d\n", index, count, total)
	}
	source += "gate.send(1);held.value()or{err=>raise err};void}"
	if got := runJar(t, graalJava(t), compileJar(t, "append_chunks.able", source)); got != want.String() {
		t.Fatalf("append cast/growth: %q, want %q", got, want.String())
	}
}

func TestNativeAppendLoopRetainsSourcePush(t *testing.T) {
	source := strings.Replace(nativeAppendChunkSource, "fn main()->void {}", `
fn push(self:Array i64,value:i64)->void {print(value);self.write_slot(self.len(),value+10_i64)}
fn main()->void {data:Array i64:=[];fill(data,0_i64,3_i64);print(data)}
`, 1)
	if got := runJar(t, graalJava(t), compileJar(t, "append_chunk_source.able", source)); got != "0\n1\n2\n[10, 11, 12]\n" {
		t.Fatalf("source push was bypassed: %q", got)
	}
}
