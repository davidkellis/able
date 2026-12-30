package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateArrayReserveCanonicalKernelAndPipeReach(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	for _, entry := range []string{
		filepath.Join("..", "..", "..", "..", "graal", "benchmarks", "concurrency", "pipe_stream.able"),
	} {
		source, err := os.ReadFile(entry)
		if err != nil {
			t.Fatal(err)
		}
		isolated := filepath.Join(t.TempDir(), "main.able")
		if err := os.WriteFile(isolated, source, 0600); err != nil {
			t.Fatal(err)
		}
		body, err := compileFile(isolated)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(t.TempDir(), "phase.jar")
		if err := os.WriteFile(jar, body, 0600); err != nil {
			t.Fatal(err)
		}
		dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
		if err != nil || !strings.Contains(string(dump), "able/prog/Array_u8.size:I") || !strings.Contains(string(dump), "bastore") || !strings.Contains(string(dump), "highestOneBit") {
			t.Fatalf("canonical kernel completion must permit the real private reservation: %v\n%s", err, dump)
		}
	}
}

func TestPrivateArrayReserveGrowthAndLaterCapture(t *testing.T) {
	source := `fn build(n:i64)->Array u8 {
 data:Array u8:=[];i:=0_i64
 while i<n {data.push((i%251_i64) as u8);i+=1_i64}
 inspect:=fn()->i64 {data.length}
 if inspect()!=data.length {raise "capture"}
 data
}
fn report(n:i64) {
 data:=build(n);alias:=data;sum:=0_i64
 for value in data {sum+=value as i64}
 print(data.length);print(data.allocated);print(sum)
 if data.length>0 {alias[0]=19_u8;print(data[0] or {e=>raise e})}
}
fn main() {
 calls:=0_i64;total:=0_i64
 while calls<160_i64 {total+=build(5_i64).length as i64;calls+=1_i64}
 print(total)
 report(-1_i64);report(0_i64);report(1_i64);report(4_i64);report(5_i64);report(1025_i64)
}`
	java := graalJava(t)
	jar := compileJar(t, "private_array_growth.able", source)
	want := "800\n0\n0\n0\n0\n0\n0\n1\n4\n0\n19\n4\n4\n6\n19\n5\n8\n10\n19\n1025\n2048\n125710\n19\n"
	if got := runJar(t, java, jar); got != want {
		t.Fatalf("growth, warmed argument specialization and later publication: %q", got)
	}
	dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil || !strings.Contains(string(dump), "able/prog/Array_u8.size:I") || !strings.Contains(string(dump), "bastore") || !strings.Contains(string(dump), "highestOneBit") {
		t.Fatalf("private native storage path was not exercised: %v\n%s", err, dump)
	}
}

func TestPrivateArrayReservePrimitiveCarriers(t *testing.T) {
	source := `fn bits(n:i64)->Array bool {a:Array bool:=[];i:=0_i64;while i<n {a.push(i<3_i64);i+=1_i64};a}
fn floats(n:i64)->Array f32 {a:Array f32:=[];i:=0_i64;while i<n {a.push(i as f32);i+=1_i64};a}
fn doubles(n:i64)->Array f64 {a:Array f64:=[];i:=0_i64;while i<n {a.push(i as f64);i+=1_i64};a}
fn chars(n:i64)->Array char {a:Array char:=[];i:=0_i64;while i<n {a.push('é');i+=1_i64};a}
fn longs(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i);i+=1_i64};a}
fn main(){print(bits(5_i64)[4] or {e=>raise e});print(floats(5_i64)[4] or {e=>raise e});print(doubles(5_i64)[4] or {e=>raise e});print(chars(5_i64)[4] or {e=>raise e});print(longs(5_i64)[4] or {e=>raise e})}`
	if got := runJar(t, graalJava(t), compileJar(t, "private_array_carriers.able", source)); got != "false\n4.0\n4.0\né\n4\n" {
		t.Fatalf("primitive storage carriers: %q", got)
	}
}

func TestPrivateArrayReservePriorAliasAndCaptureRemainObservable(t *testing.T) {
	source := `fn run(n:i64)->void {
 a:Array i64:=[];i:=0_i64;seen:=0_i64
 alias:=a;probe:=fn()->i64 {seen+=alias.length as i64;alias.length as i64}
 while i<n {a.push(probe());i+=1_i64}
 print(seen);print(alias.length);print(a[4] or {e=>raise e})
}
fn main(){run(5_i64)}`
	if got := runJar(t, graalJava(t), compileJar(t, "private_array_alias_fallback.able", source)); got != "10\n5\n4\n" {
		t.Fatalf("prior aliases must see every append: %q", got)
	}
}

func TestPrivateArrayReservePreservesSourcePush(t *testing.T) {
	source := `fn push(self:Array u8,value:u8)->void {print(value)}
fn run(n:i64)->i64 {a:Array u8:=[];i:=0_i64;while i<n {a.push(i as u8);i+=1_i64};a.length}
fn main(){print(run(3_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "private_array_source_push.able", source)); got != "0\n1\n2\n0\n" {
		t.Fatalf("selected source push was bypassed: %q", got)
	}
}

func TestPrivateArrayReserveRescueObservesWrittenPrefix(t *testing.T) {
	source := `fn item(i:i64)->i64 {if i==3_i64 {raise "stop"};i}
fn main(){a:Array i64:=[];i:=0_i64
 do {while i<5_i64 {a.push(item(i));i+=1_i64}} rescue {case _:Error=>print(a.length)}
 print(a[2] or {e=>raise e})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "private_array_rescue_fallback.able", source)); got != "3\n2\n" {
		t.Fatalf("rescue lost the written prefix: %q", got)
	}
}

func TestPrivateArrayReserveAllowsSingleCarrierPeerProgress(t *testing.T) {
	source := `prelude java {import java.util.concurrent.*;
final class Gate {
 static final CountDownLatch entered=new CountDownLatch(1),release=new CountDownLatch(1);
 static volatile boolean finished;
}}
extern java fn peer()->bool {Gate.entered.countDown();Gate.release.await();return !Gate.finished;}
extern java fn entered()->void {Gate.entered.await();}
extern java fn begin()->void {Gate.release.countDown();}
extern java fn finish()->void {Gate.finished=true;}
fn fill(n:i64)->i64 {
 data:Array u8:=[];i:=0_i64
 while i<n {data.push(7_u8);i+=1_i64};data.length
}
fn main(){task:=spawn peer();entered();fill(4096_i64);begin();print(fill(1000000_i64));finish();print(task.value())}`
	runSingleCarrier(t, "private_array_peer", source, "1000000\ntrue\n")
}

func TestPrivateArrayReserveGuardBoundsAndFallbackShapes(t *testing.T) {
	source := `fn bytes(n:i64)->Array u8 {a:Array u8:=[];i:=0_i64;while i<n {a.push(7_u8);i+=1_i64};a}
 fn longs(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i);i+=1_i64};a}
 fn offset(n:i64)->Array i64 {a:Array i64:=[];i:=1_i64;while i<n {a.push(i);i+=1_i64};a}
 fn stride(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i);i+=2_i64};a}
 fn down(n:i64)->Array i64 {a:Array i64:=[];i:=n;while i>0_i64 {a.push(i);i-=1_i64};a}
 fn main()->void {
  for n in [1048575_i64,1048576_i64,1048577_i64] {a:=bytes(n);print(a.length);print(a.allocated);print(a[n-1_i64] or {e=>raise e})}
  for n in [131071_i64,131072_i64,131073_i64] {a:=longs(n);print(a.length);print(a.allocated);print(a[n-1_i64] or {e=>raise e})}
  print(offset(5_i64));print(offset(5_i64).allocated);print(stride(9_i64));print(stride(9_i64).allocated);print(down(5_i64))
 }`
	want := "1048575\n1048576\n7\n1048576\n1048576\n7\n1048577\n2097152\n7\n131071\n131072\n131070\n131072\n131072\n131071\n131073\n262144\n131072\n[1, 2, 3, 4]\n4\n[0, 2, 4, 6, 8]\n8\n[5, 4, 3, 2, 1]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "private_array_guards.able", source)); got != want {
		t.Fatalf("bounded reservation and original-call fallback: %q", got)
	}
}

func TestPrivateArrayReservePreservesNativeArgumentFailure(t *testing.T) {
	source := `fn fill(n:i64)->Array i64 {a:Array i64:=[];i:=0_i64;while i<n {a.push(i//(2_i64-i));i+=1_i64};a}
 fn main()->void {do {fill(5_i64);print("wrong")} rescue {case e:Error=>print(e.message())};print("after")}`
	runScopedSource(t, source, "division by zero\nafter\n", false)
}
