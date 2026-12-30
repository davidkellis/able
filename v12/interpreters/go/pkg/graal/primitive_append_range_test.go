package graal

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const appendRangeLoop = `fn span(out:Array i64,values:Array i64,start:i64,end:i64)->void {
 i:=start
 while i<end {
  out.push(values.read_slot(i))
  i=i+1
 }
}`

// plainRangeLoop is the same loop with an effect the proof does not know, so
// each of its elements is pushed.
const plainRangeLoop = `fn plain(out:Array i64,values:Array i64,start:i64,end:i64)->void {
 i:=start
 while i<end {
  value:=values.read_slot(i)
  out.push(value)
  i=i+1
 }
}`

func appendUsesBulkCopy(t *testing.T, jar, function string) bool {
	t.Helper()
	dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	for _, method := range strings.Split(string(dump), "\n\n") {
		if head, body, ok := strings.Cut(method, "Code:"); ok && strings.Contains(head, function) {
			return strings.Contains(body, "java/lang/System.arraycopy")
		}
	}
	t.Fatalf("no method %s\n%s", function, dump)
	return false
}

func TestPrimitiveAppendRangeForms(t *testing.T) {
	for _, tc := range []struct{ name, function, call, want string }{
		{"while", appendRangeLoop, `span(out,values,2_i64,5_i64)`, "[9, 2, 3, 4]"},
		{"reversed", `fn span(out:Array i64,values:Array i64,start:i64,end:i64)->void {i:=start;while end>i {out.push(values.read_slot(i));i+=1}}`, `span(out,values,1_i64,3_i64)`, "[9, 1, 2]"},
		{"narrow", `fn span(out:Array i64,values:Array i64,start:i32,end:i32)->void {i:=start;while i<end {out.push(values.read_slot(i));i=i+1}}`, `span(out,values,4_i32,6_i32)`, "[9, 4, 5]"},
		{"literal", `fn span(out:Array i64,values:Array i64)->void {i:=3_i64;while i<5 {out.push(values.read_slot(i));i=i+1}}`, `span(out,values)`, "[9, 3, 4]"},
		{"length", `fn span(out:Array i64,values:Array i64)->void {i:=3_i64;while i<values.len() {out.push(values.read_slot(i));i=i+1}}`, `span(out,values)`, "[9, 3, 4, 5]"},
		{"loop", `fn span(out:Array i64,values:Array i64,start:i64,end:i64)->void {i:=start;loop {if i>=end {break};out.push(values.read_slot(i));i=i+1}}`, `span(out,values,2_i64,4_i64)`, "[9, 2, 3]"},
		{"optional", `fn span(out:Array i64,values:Array i64,start:i64,end:i64)->void {i:=start;while i<end {values.get(i) match {case nil=>{},case value:i64=>out.push(value)};i=i+1}}`, `span(out,values,-2_i64,9_i64)`, "[9, 0, 1, 2, 3, 4, 5]"},
		{"generic", `fn span<T>(out:Array T,values:Array T,start:i64,end:i64)->void {i:=start;while i<end {out.push(values.read_slot(i));i=i+1}}`, `span(out,values,0_i64,2_i64)`, "[9, 0, 1]"},
		{"counter", `fn span(out:Array i64,values:Array i64,start:i64,end:i64)->i64 {i:=start;while i<end {out.push(values.read_slot(i));i=i+1};i}`, `print(span(out,values,1_i64,4_i64));print(span(out,values,4_i64,4_i64));print(span(out,values,7_i64,4_i64))`, "4\n4\n7\n[9, 1, 2, 3]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jar := compileJar(t, "append_range.able", tc.function+`
fn main()->void {out:Array i64:=[9_i64];values:Array i64:=[0_i64,1_i64,2_i64,3_i64,4_i64,5_i64];`+tc.call+`;print(out);print(values.len())}`)
			if got := runJar(t, graalJava(t), jar); got != tc.want+"\n6\n" {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if !appendUsesBulkCopy(t, jar, "span") {
				t.Fatal("the range loop did not become a bulk copy")
			}
		})
	}
}

func TestPrimitiveAppendRangeRefusals(t *testing.T) {
	for _, tc := range []struct{ name, function, call, want string }{
		{"moving_bound", `fn span(out:Array i64,values:Array i64)->void {i:=0_i64;while i<i {out.push(values.read_slot(i));i=i+1}}`, `span(out,values)`, "[9]"},
		{"step_two", `fn span(out:Array i64,values:Array i64)->void {i:=0_i64;while i<6 {out.push(values.read_slot(i));i=i+2}}`, `span(out,values)`, "[9, 0, 2, 4]"},
		{"other_length", `fn span(out:Array i64,values:Array i64)->void {i:=0_i64;while i<out.len() {if i>3 {break};out.push(values.read_slot(i));i=i+1}}`, `span(out,values)`, "[9, 0, 1, 2, 3]"},
		{"captured_counter", `fn span(out:Array i64,values:Array i64)->i64 {i:=0_i64;seen:={=>i};while i<2 {out.push(values.read_slot(i));i=i+1};seen()}`, `print(span(out,values))`, "2\n[9, 0, 1]"},
		{"selected_push", `fn push(self:Array i64,value:i64)->void {self.write_slot(self.len(),value*10)}
fn span(out:Array i64,values:Array i64)->void {i:=1_i64;while i<3 {out.push(values.read_slot(i));i=i+1}}`, `span(out,values)`, "[9, 10, 20]"},
		{"selected_read", `fn read_slot(self:Array i64,at:i64)->i64 {at+100}
fn span(out:Array i64,values:Array i64)->void {i:=1_i64;while i<3 {out.push(values.read_slot(i));i=i+1}}`, `span(out,values)`, "[9, 101, 102]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jar := compileJar(t, "append_range_refused.able", tc.function+`
fn main()->void {out:Array i64:=[9_i64];values:Array i64:=[0_i64,1_i64,2_i64,3_i64,4_i64,5_i64];`+tc.call+`;print(out)}`)
			if got := runJar(t, graalJava(t), jar); got != tc.want+"\n" {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if appendUsesBulkCopy(t, jar, "span") {
				t.Fatal("an unproved loop became a bulk copy")
			}
		})
	}
}

// The range may leave the source on both sides: read_slot yields zeros past
// the end and raises for a negative index, before anything is appended.
func TestPrimitiveAppendRangeOutsideSource(t *testing.T) {
	const uses = `{
 out:Array i64:=[9_i64];values:Array i64:=[1_i64,2_i64,3_i64]
 NAME(out,values,1_i64,6_i64);print(out);print(out.allocated)
 NAME(out,values,5_i64,7_i64);print(out)
 do {NAME(out,values,-1_i64,2_i64);print("no error")} rescue {case err:Error=>print(err.message())}
 print(out)
}`
	source := appendRangeLoop + "\n" + plainRangeLoop + "\nfn first()->void " + strings.ReplaceAll(uses, "NAME", "span") +
		"\nfn second()->void " + strings.ReplaceAll(uses, "NAME", "plain") + "\nfn main()->void {first();print(\"--\");second()}"
	jar := compileJar(t, "append_range_outside.able", source)
	bulk, plain, ok := strings.Cut(runJar(t, graalJava(t), jar), "--\n")
	if !ok || bulk != plain {
		t.Fatalf("bulk %q, one by one %q", bulk, plain)
	}
	if !strings.HasPrefix(bulk, "[9, 2, 3, 0, 0, 0]\n8\n[9, 2, 3, 0, 0, 0, 0, 0]\n") || !strings.HasSuffix(bulk, "\n[9, 2, 3, 0, 0, 0, 0, 0]\n") || strings.Contains(bulk, "no error") {
		t.Fatalf("outside the source: %q", bulk)
	}
	if !appendUsesBulkCopy(t, jar, "span") || appendUsesBulkCopy(t, jar, "plain") {
		t.Fatal("the comparison needs one bulk and one plain loop")
	}
}

func TestPrimitiveAppendRangeSelfAndGrowth(t *testing.T) {
	source := appendRangeLoop + "\n" + plainRangeLoop + `
fn main()->void {
 a:Array i64:=[1_i64,2_i64,3_i64,4_i64,5_i64];b:Array i64:=[1_i64,2_i64,3_i64,4_i64,5_i64]
 span(a,a,1_i64,4_i64);plain(b,b,1_i64,4_i64);print(a);print(a==b);print(a.allocated==b.allocated)
 span(a,a,2_i64,40_i64);plain(b,b,2_i64,40_i64);print(a.len());print(a==b);print(a.allocated==b.allocated)
 k:=0_i64
 while k<70 {
  c:Array i64:=[7_i64];d:Array i64:=[7_i64]
  span(c,a,0_i64,k);plain(d,a,0_i64,k)
  if c!=d || c.allocated!=d.allocated {print("differs")}
  k=k+1
 }
}`
	jar := compileJar(t, "append_range_self.able", source)
	if got := runJar(t, graalJava(t), jar); got != "[1, 2, 3, 4, 5, 2, 3, 4]\ntrue\ntrue\n46\ntrue\ntrue\n" {
		t.Fatalf("self append and growth: %q", got)
	}
}

const appendRangeHarness = `
 static java.lang.reflect.Method named(String part) throws Exception {
  for(var method:Class.forName("able.prog.Program").getDeclaredMethods()) {
   if(method.getName().contains(part) && method.getParameterCount()==4) {method.setAccessible(true);return method;}
  }
  throw new AssertionError("missing "+part);
 }
 static java.lang.reflect.Field field(Object array,String name) throws Exception {return array.getClass().getField(name);}
 static long[] data(Object array) throws Exception {return (long[])field(array,"data").get(array);}
 static int size(Object array) throws Exception {return field(array,"size").getInt(array);}
 static Object array(int capacity,int size) throws Exception {
  var made=named("span").getParameterTypes()[0].getConstructor(int.class).newInstance(capacity);
  for(int i=0;i<size;i++)data(made)[i]=i+1;
  field(made,"size").setInt(made,size);
  return made;
 }
 static String state(Object array) throws Exception {return size(array)+"/"+data(array).length+java.util.Arrays.toString(java.util.Arrays.copyOf(data(array),Math.min(size(array),20)));}
 static Throwable failure(String name,Object target,Object source,long from,long to) throws Exception {
  try {named(name).invoke(null,target,source,from,to);return null;}
  catch(java.lang.reflect.InvocationTargetException wrapped) {return wrapped.getCause();}
 }
 static void same(Object left,Object right,String what) throws Exception {
  if(!state(left).equals(state(right)))throw new AssertionError(what+": "+state(left)+" and "+state(right));
 }
`

func TestPrimitiveAppendRangeSharedBacking(t *testing.T) {
	openJars(t)
	runAppendHarnessFor(t, appendRangeLoop+"\n"+plainRangeLoop, appendRangeHarness+`
 public static void main(String[] args)throws Exception{
  for(int capacity:new int[]{8,12}) for(int size=1;size<=6;size++) for(int from=0;from<6;from++) {
   Object[] results=new Object[2];
   for(int k=0;k<2;k++) {
    var source=array(capacity,6);var target=array(capacity,0);
    field(target,"data").set(target,data(source));field(target,"size").setInt(target,size);
    named(k==0?"span":"plain").invoke(null,target,source,(long)from,8L);
    if(size(source)!=6)throw new AssertionError("source size");
    results[k]=target;
   }
   same(results[0],results[1],"shared");
  }
  System.out.println("shared preserved");
 }`, map[string]string{}, "shared preserved\n")
}

// The size limit is lowered to 40 elements here. The error is raised by the
// push that would exceed it, after the same elements were stored.
func TestPrimitiveAppendRangeSizeLimitPrefix(t *testing.T) {
	openJars(t)
	limits := `package able.prog;
public final class Limits {
 public static final class Full extends RuntimeException{}
 public static int arrayRoom(long needed,int capacity){if(needed>40)throw new Full();return (int)Math.min(40,Math.max(needed,Math.max(4,capacity*2L)));}
 public static int arrayCapacity(long asked){return (int)asked;}
 public static String concat(String left,String right){return left.concat(right);}
}`
	runAppendHarnessFor(t, appendRangeLoop+"\n"+plainRangeLoop, appendRangeHarness+`
 public static void main(String[] args)throws Exception{
  Object[] results=new Object[2];
  for(int k=0;k<2;k++) {
   results[k]=array(4,3);
   var failure=failure(k==0?"span":"plain",results[k],array(100,100),7,90);
   if(!(failure instanceof able.prog.Limits.Full))throw new AssertionError("no limit error",failure);
   if(size(results[k])!=40 || data(results[k])[39]!=44)throw new AssertionError("prefix "+state(results[k]));
  }
  same(results[0],results[1],"limit");
  System.out.println("limit prefix preserved");
 }`, map[string]string{"able/prog/Limits.java": limits}, "limit prefix preserved\n")
}

// With tasks running, the range polls once per quantum of elements, and a poll
// that raises (a cancelled task) leaves the elements before it.
func TestPrimitiveAppendRangePolls(t *testing.T) {
	openJars(t)
	futures := `package able.prog;
import java.lang.invoke.*;
public final class Futures {
 public static int polls,stop;
 public static final class Stop extends RuntimeException{}
 public static CallSite bootstrapPoll(MethodHandles.Lookup l,String n,MethodType t){return new ConstantCallSite(MethodHandles.constant(boolean.class,true).asType(t));}
 public static void poll(){if(++polls==stop)throw new Stop();}
}`
	runAppendHarnessFor(t, appendRangeLoop+"\n"+plainRangeLoop, appendRangeHarness+`
 public static void main(String[] args)throws Exception{
  for(int stop=0;stop<4;stop++) {
   Object[] results=new Object[2];int[] polls=new int[2];
   for(int k=0;k<2;k++) {
    able.prog.Futures.polls=0;able.prog.Futures.stop=stop;
    results[k]=array(0,0);
    var failure=failure(k==0?"span":"plain",results[k],array(9000,9000),500,9500);
    if((failure instanceof able.prog.Futures.Stop)!=(stop>0))throw new AssertionError("stop "+stop,failure);
    polls[k]=able.prog.Futures.polls;
    if(size(results[k])!=(stop==0?9000:stop*1024))throw new AssertionError("prefix "+state(results[k]));
   }
   if(polls[0]!=polls[1] || !java.util.Arrays.equals(data(results[0]),data(results[1])))throw new AssertionError("polls "+polls[0]+" and "+polls[1]);
  }
  System.out.println("polls preserved");
 }`, map[string]string{"able/prog/Futures.java": futures}, "polls preserved\n")
}

// Loops around a bulk copy enter, repeat and leave it without having set the
// local it uses.
func TestPrimitiveAppendRangeInsideLoops(t *testing.T) {
	source := `fn joined(parts: Array (Array i64), skip: i64) -> Array i64 {
  out: Array i64 := Array.new()
  p := 0
  while p < parts.len() {
    part := parts.read_slot(p)
    p = p + 1
    if part.len() == skip { continue }
    i := 0
    while i < part.len() { out.push(part.read_slot(i)); i = i + 1 }
  }
  loop {
    if p <= 0 { break }
    p = p - 1
    part := parts.read_slot(p)
    j := 1
    do {
      loop {
        if j >= part.len() { break }
        out.push(part.read_slot(j))
        j = j + 1
      }
      if part.len() == 2 { raise "two" }
    } rescue { case _ => out.push(-1) }
  }
  for part in parts {
    k := 0
    while k < 2 { out.push(part.read_slot(k)); k = k + 1 }
  }
  out
}
fn main() {
  print(joined([[1, 2, 3], [4], [5, 6], [7, 8, 9]], 1))
  print(joined([], 0))
}`
	jar := compileJar(t, "append_nested.able", source)
	want := "[1, 2, 3, 5, 6, 7, 8, 9, 8, 9, 6, -1, 2, 3, 1, 2, 4, 0, 5, 6, 7, 8]\n[]\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("nested appends: %q, want %q", got, want)
	}
	if !appendUsesBulkCopy(t, jar, "joined") {
		t.Fatal("no bulk copy was emitted")
	}
}
