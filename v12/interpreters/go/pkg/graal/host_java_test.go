package graal

import (
	"strings"
	"testing"
)

func TestJavaHostCoreBoundary(t *testing.T) {
	source := `prelude java {import java.math.BigInteger;
final class HostValues {static Object handle=new Object(); static int[] saved;}}
extern go fn pick(value:i32)->i32 {return int32(99)}
fn pick(value:i32)->i32 {0}
extern java fn pick(value:i32)->i32 {return value+1;}
extern java fn bytes(value:Array u8)->Array u8 {value[0]=(byte)255;return value.clone();}
extern java fn save(value:Array i32)->Array i32 {HostValues.saved=value.clone();return value.clone();}
extern java fn mutate()->void {HostValues.saved[0]=99;}
extern java fn nested(value:Array (Array i32))->Array (Array i32) {value[0][0]=44;return new int[][]{value[0].clone()};}
extern java fn huge(value:u64)->u128 {return value.add(BigInteger.ONE);}
extern java fn signed(value:i128)->i128 {return value.negate();}
extern java fn maybe(value:?i32)->?i32 {return value==null ? 7 : null;}
extern java fn io()->IoHandle {return HostValues.handle;}
extern java fn proc()->ProcHandle {return HostValues.handle;}
extern java fn roundtrip(value:IoHandle)->IoHandle {return value;}
extern java fn fail()->!i32 {throw host_error("host failed");}
extern java fn invalid()->u16 {return 65536;}
fn main() {
 print(pick(6));a:Array u8:=[1_u8,2_u8];b:=bytes(a);print((a[0] or {err=>raise err}));print((b[0] or {err=>raise err}))
 c:Array i32:=[3];d:=save(c);mutate();print((c[0] or {err=>raise err}));print((d[0] or {err=>raise err}))
 rows:Array (Array i32):=[[8]];copied:=nested(rows);print(((rows[0] or {err=>raise err})[0] or {err=>raise err}));print(((copied[0] or {err=>raise err})[0] or {err=>raise err}))
 print(huge(18446744073709551615_u64));print(signed(-170141183460469231731687303715884105727_i128))
 print(maybe(nil));print(maybe(4));h:=io();print(h);print(proc());print(h==io());print(h==roundtrip(h))
 r:=fail();r match {case e:Error=>print(e.message()),case n:i32=>print(n)}
 do {invalid()} rescue {case err=>print(err.message())}
}`
	want := "7\n255\n255\n3\n3\n44\n44\n18446744073709551616\n170141183460469231731687303715884105727\n7\nnil\n<IoHandle>\n<ProcHandle>\ntrue\ntrue\nhost failed\nhost integer outside u16\n"
	if got := runJar(t, graalJava(t), compileJar(t, "java_host_core.able", source)); got != want {
		t.Fatalf("host boundary: %q, want %q", got, want)
	}
}

func TestJavaHostRejectsNonCoreAndDuplicateBodies(t *testing.T) {
	for _, source := range []string{
		`struct User {x:i32};extern java fn bad(x:User)->i32 {return 0;}
fn main() {}`,
		`extern java fn bad<T>(x:T)->T {return x;}
fn main() {}`,
		`extern java fn bad()->i32 {return 1;}
extern java fn bad()->i32 {return 2;}
fn main() {}`,
		`extern go fn missing()->i32 {return int32(3)}
fn main() {print(missing())}`,
	} {
		if _, err := compileSource("java_host_invalid.able", []byte(source)); err == nil {
			t.Fatalf("accepted %s", source)
		} else if strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid negative test source: %v", err)
		}
	}
}

func TestJavaHostPureFallbackAndInvalidOrdering(t *testing.T) {
	source := `extern go fn answer()->i32 {return int32(99)}
fn answer()->i32 {42};fn main() {print(answer())}`
	if got := runJar(t, graalJava(t), compileJar(t, "host_fallback.able", source)); got != "42\n" {
		t.Fatalf("fallback: %q", got)
	}
	_, err := compileSource("handle_order.able", []byte(`extern java fn handle()->IoHandle {return new Object();}
fn main() {print(handle() < handle())}`))
	if err == nil || !strings.Contains(err.Error(), "ordering") {
		t.Fatalf("ordering: %v", err)
	}
}

func TestJavaHostSharedCoreFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/16_02_host_core_copy_identity/main.able", "17\n17\n4\n<IoHandle>\n<ProcHandle>\ntrue\ntrue\n<IoHandle>\ntrue\ntrue\ntrue\n23\n")
}

func TestJavaHostAliasAndOverloadSelection(t *testing.T) {
	source := `type Word=i32
fn answer(value:Word)->Word {0}
extern java fn answer(other:i32)->Word {return other+2;}
extern java fn answer(value:String)->String {return value+"!";}
fn main() {print(answer(40));print(answer("host"))}`
	if got := runJar(t, graalJava(t), compileJar(t, "java_host_alias.able", source)); got != "42\nhost!\n" {
		t.Fatalf("alias overload: %q", got)
	}
	_, err := compileSource("java_host_bad_fallback.able", []byte(`fn f(x:i32)->i32 {0}
extern java fn f(y:i32)->String {return "x";}
fn main() {}`))
	if err == nil || !strings.Contains(err.Error(), "conflicts with Able fallback") {
		t.Fatalf("fallback result: %v", err)
	}
}

func TestJavaHostClasspathAcceptsLongClassNames(t *testing.T) {
	source := "struct " + strings.Repeat("N", 280) + " {value:i32}\n" + `extern java fn answer()->i32 {return 42;}
fn main() {print(answer())}`
	if got := runJar(t, graalJava(t), compileJar(t, "java_host_long_names.able", source)); got != "42\n" {
		t.Fatalf("long class name: %q", got)
	}
}

func TestJavaHostStringResultsInDynamicLoader(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	// Materialize the returned strings so a fused predicate cannot bypass
	// the Java host return boundary in the child class loader.
	source := `import able.text.string.*
fn main() {
  print(dyn.eval("import able.text.string.*\n\" café \".trim()")!)
  print(dyn.eval("import able.text.string.*\n\" 😀 \".trim()")!)
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "café\n😀\n" {
		t.Fatalf("dynamic host strings: %q", got)
	}
}
