package graal

import (
	"strings"
	"testing"
)

const hostHandleInterfaceSource = `import able.kernel.{Display,Eq,Hash,Hasher,KernelHasher,HashMap}
prelude java {final class HandleObjects {static Object shared=new Object();}}
extern java fn handle()->IoHandle {return HandleObjects.shared;}
extern java fn process()->ProcHandle {return HandleObjects.shared;}
extern java fn fresh()->IoHandle {return new Object();}
fn show<T:Display>(x:T)->String {x.to_string()}
fn same<T:Eq>(x:T,y:T)->bool {x.eq(y)}
fn hash<T:Hash>(x:T)->u64 {state:=KernelHasher.new();x.hash(state);state.finish()}
struct Pair {left:IoHandle,right:ProcHandle}
fn main() {
 h:=handle();p:=process();print(show(h));print(show(p));print(h==handle());print(p==process())
 print(same(h,handle()));print(same(h,fresh()));print(hash(h)==hash(handle()))
 map:HashMap IoHandle i32:=HashMap.new();map.raw_set(h,7);print(map.raw_get(handle()));print(map.raw_get(fresh()))
 pair:=Pair {left:h,right:p};print(pair.left);print(pair.right)
 handles:Array IoHandle:=[h];print(handles[0]==handle())
}`

func TestOpaqueHostImplicitInterfaces(t *testing.T) {
	want := "<IoHandle>\n<ProcHandle>\ntrue\ntrue\ntrue\nfalse\ntrue\n7\nnil\n<IoHandle>\n<ProcHandle>\ntrue\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, hostHandleInterfaceSource)); got != want {
		t.Fatalf("opaque interfaces: %q", got)
	}
}

func TestOpaqueHostRejectsCloneDefaultAndInspection(t *testing.T) {
	for _, source := range []string{
		`import able.kernel.{Clone}
extern java fn handle()->IoHandle {return new Object();}
fn copy<T:Clone>(x:T)->T {x.clone()}
fn main() {copy(handle())}`,
		`import able.kernel.{Default}
fn make<T:Default>()->T {T.default()}
fn main() {h:IoHandle:=make();print(h)}`,
		`extern java fn handle()->IoHandle {return new Object();}
fn main() {print(handle().host)}`,
	} {
		entry := writeReexportPackage(t, map[string]string{"main.able": source})
		_, err := compileFile(entry)
		if err == nil {
			t.Fatalf("accepted opaque clone/default/inspection: %s", source)
		}
		if strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid test source: %v", err)
		}
	}
}
