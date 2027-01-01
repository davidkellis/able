package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestKernelAwaitWrapperCallbackContext(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"string", `import able.kernel.{__able_channel_await_try_recv}
fn receive_arm(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,"word");task:=spawn {text:="prefix ";text=text+await([receive_arm(h,fn(v){v})]);text};print(task.value());__able_channel_close(h)}`, "prefix word\n"},
		{"alias", `import able.kernel.{__able_channel_await_try_recv::ready}
fn receive_arm(h:i64,cb){ready(h,cb)}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,7_i64);task:=spawn {await([receive_arm(h,fn(v){v match {case n:i64=>n+1_i64,case _=>-1_i64}})])};print(task.value());__able_channel_close(h)}`, "8\n"},
		{"nominal", `import able.kernel.{__able_channel_await_try_recv}
struct Box {value:i64}
fn receive_arm(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){h:=__able_channel_new(1);original:=Box{value:11_i64};__able_channel_send(h,original);task:=spawn {box:=await([receive_arm(h,fn(v){v match {case b:Box=>b,case _=>Box{value:-1_i64}}})]);box.value=13_i64};print(task.value());print(original.value);__able_channel_close(h)}`, "13\n13\n"},
		{"closed", `import able.kernel.{__able_channel_await_try_recv}
fn receive_arm(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){h:=__able_channel_new(1);__able_channel_close(h);task:=spawn {await([receive_arm(h,fn(v){v==nil})])};print(task.value())}`, "true\n"},
		{"typed", `import able.kernel.{__able_channel_await_try_recv}
fn receive_arm(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,"typed");task:=spawn {await([receive_arm(h,fn(v:String)->String{v})])};print(task.value());__able_channel_close(h)}`, "typed\n"},
		{"typed_result", `import able.kernel.{__able_channel_await_try_recv}
fn receive_arm(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,"inferred");task:=spawn {await([receive_arm(h,fn(v:String){v})])};print(task.value());__able_channel_close(h)}`, "inferred\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				t.Setenv("ABLEGRAAL", buildAblegraal(t))
				source := tc.source
				if dynamic {
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("wrapped.awaiting")!;p.def(` + string(quoted) + `)!;dynimport wrapped.awaiting.{run};run()}`
				}
				if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != tc.want {
					t.Fatalf("wrapped callback: got %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestKernelAwaitWrapperRejectsIncompatibleCallbackUses(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`fn wrap(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){h:=__able_channel_new(1);wrap(h,fn(a,b){a})}`, "await callback expects 1 parameters"},
		{`fn wrap(h:i64,cb){__able_channel_await_try_recv(h,cb);__able_channel_await_try_send(h,1_i64,cb)}
fn main(){h:=__able_channel_new(1);wrap(h,fn(v){v})}`, "needs a type"},
	} {
		if _, err := compileSource("incompatible_wrapper_callback.able", []byte(tc.source)); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("incompatible callback: %v", err)
		}
	}
}

func TestKernelAwaitWrapperRetainsSourceShadowing(t *testing.T) {
	source := `fn __able_channel_await_try_recv(h:i64,cb:fn(i64)->i64)->i64{cb(h)}
fn wrap(h:i64,cb){__able_channel_await_try_recv(h,cb)}
fn main(){print(wrap(17_i64,fn(v){v+2_i64}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "untyped_shadowed_callback.able", source)); got != "19\n" {
		t.Fatalf("source function acquired an ambient kernel callback contract: %q", got)
	}
	source = strings.Replace(source, "fn(v)", "fn(v:i64)", 1)
	if got := runJar(t, graalJava(t), compileJar(t, "shadowed_await_wrapper.able", source)); got != "19\n" {
		t.Fatalf("shadowed callback: %q", got)
	}
}

func TestKernelAwaitWrapperFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_15_kernel_await_wrapper_context/main.able", "prefix word\n8\n13\n13\ntrue\ntyped\ninferred\nprefix word\n8\n13\n13\ntrue\ntyped\ninferred\n")
}

func TestKernelAwaitWrapperContextUsesDeclarationHome(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"helpers.able": `package helpers
import able.kernel.{__able_channel_await_try_recv::ready}
fn receive_arm(h:i64,cb){ready(h,cb)}`,
		"main.able": `import collisions.helpers.{receive_arm}
fn ready(h:i64,cb:fn(i64)->i64)->i64{cb(99_i64)}
fn main(){h:=__able_channel_new(1);__able_channel_send(h,22_i64)
task:=spawn {await([receive_arm(h,fn(v){v match {case n:i64=>n+1_i64,case _=>-1_i64}})])}
print(task.value());__able_channel_close(h)}`,
	})
	runImplementationEntry(t, entry, "23\n")
}
