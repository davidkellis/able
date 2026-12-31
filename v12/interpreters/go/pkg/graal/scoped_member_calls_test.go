package graal

import (
	"os"
	"path/filepath"
	"testing"
)

const scopedArrayProducer = `fn main(){
 p:=dyn.def_package("scoped.member.tests")or{e=>raise e}
 p.def("fn make()->Array i64{[7_i64,8_i64]}")or{e=>raise e}
 dynimport scoped.member.tests.{make}
 a:=make()
`

func runScopedSource(t *testing.T, source, want string, retained bool) {
	t.Helper()
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	dir := t.TempDir()
	path := filepath.Join(dir, "main.able")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "main.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if retained {
		if err := os.WriteFile(path, []byte(`fn main(){print("changed source")}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("scoped member output %q, want %q", got, want)
	}
}

func TestScopedGenericArrayHelpers(t *testing.T) {
	source := "import able.collections.array.*\n" + scopedArrayProducer + `
 print(a.first()or{0_i64});print(a.last()or{0_i64})
 print(a.get(0)or{0_i64});print(a.get(99)==nil)
 print(a.set(0,13_i64)==void);print(a.get(0)or{0_i64})
 print(a.set(99,1_i64)or{e=>text:String:=e.message();text.contains("99")})
}`
	runScopedSource(t, source, "7\n8\n7\ntrue\ntrue\n13\ntrue\n", false)
}

func TestScopedGenericMethodsShareNativeGlobals(t *testing.T) {
	source := `counter:i64:=10_i64
fn initialized()->i64{print("init");1_i64}
stamp:=initialized()
methods Array T{fn inspect(self:Self)->i64{counter+=1_i64;counter}}
` + scopedArrayProducer + `print(a.inspect());counter=30_i64;print(a.inspect());print(counter)}`
	runScopedSource(t, source, "init\n11\n31\n31\n", false)
}

func TestScopedGenericFreeFunctionsRetainPrivateState(t *testing.T) {
	source := `counter:i64:=10_i64
private fn adjust()->i64{counter+=1_i64;counter}
fn inspect<T>(array:Array T)->i64{adjust()}
` + scopedArrayProducer + `print(a.inspect());counter=20_i64;print(a.inspect());print(counter)}`
	runScopedSource(t, source, "11\n21\n21\n", false)
}

func TestScopedGenericMembersUseRetainedSource(t *testing.T) {
	source := `counter:i64:=10_i64
methods Array T{fn inspect(self:Self)->i64{counter+=1_i64;counter}}
` + scopedArrayProducer + `print(a.inspect());print(a.inspect());print(counter)}`
	runScopedSource(t, source, "11\n12\n12\n", true)
}

func TestScopedGenericMemberOperandOrder(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self,a:i32,b:i32)->i32{a+b}}
fn event(n:i32)->i32{print(n);n}
` + scopedArrayProducer + `
 print(100+a.inspect(event(1),event(2)))
 do{a.inspect(event(3),do{raise "stop";4})}rescue{case e:Error=>print(e.message())}
 a.inspect(event(5),do{print("return");return;6});print("wrong")
}`
	runScopedSource(t, source, "1\n2\n103\n3\nstop\n5\nreturn\n", false)
}

func TestScopedGenericMembersUseOrdinarySpecificity(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self)->i64{7_i64}}
fn inspect<T>(value:T)->i64{99_i64}
` + scopedArrayProducer + `print(a.inspect())}`
	runScopedSource(t, source, "7\n", false)
}

// The named free function wins the equally specific method set (§9.4 step 3)
// once the argument has been evaluated.
func TestScopedGenericMemberNamedFunctionTieFollowsArguments(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self,n:i32)->i64{7_i64}}
fn inspect<T>(value:Array T,n:i32)->i64{99_i64}
` + scopedArrayProducer + `
 print(a.inspect(do{print("argument");1}))
}`
	runScopedSource(t, source, "argument\n99\n", false)
}

func TestScopedGenericMembersKeepStoredFieldsFirst(t *testing.T) {
	source := `fn inspect<T>(value:Array T,n:i32)->i64{99_i64}
fn main(){p:=dyn.def_package("scoped.member.stored")or{e=>raise e}
p.def("struct Holder{inspect:i32->i64};fn make()->Holder{Holder{inspect:fn(n:i32)->i64{n as i64}}}")or{e=>raise e}
dynimport scoped.member.stored.{make};print(make().inspect(7))}`
	runScopedSource(t, source, "7\n", false)
}

func TestScopedGenericMemberMissingTargetCanBeRescued(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self)->i64{7_i64}}
fn main(){p:=dyn.def_package("scoped.member.missing")or{e=>raise e}
p.def("fn make()->String{\"text\"}")or{e=>raise e};dynimport scoped.member.missing.{make}
do{make().inspect();print("wrong")}rescue{case _:Error=>print("caught")}}`
	runScopedSource(t, source, "caught\n", false)
}

func TestScopedGenericArrayAllocationKeepsAliasing(t *testing.T) {
	source := "import able.collections.array.*\n" + scopedArrayProducer + `
 alias:=a
 a.push_all([11_i64,13_i64]);print(alias.size());print(alias.last()or{0_i64})
 part:=a.slice(1,3)or{e=>raise e};print(part.size());print(part.first()or{0_i64});print(part.last()or{0_i64})
}`
	runScopedSource(t, source, "4\n13\n2\n8\n11\n", false)
}

func TestScopedGenericBoundMembersKeepReceiverSnapshot(t *testing.T) {
	source := "import able.collections.array.*\n" + scopedArrayProducer + `
 original:=a;read:=a.get;write:=a.set
 a=make();print(read(0)or{0_i64});print(write(0,13_i64)==void)
 print(original.get(0)or{0_i64});print(a.get(0)or{0_i64})
 task:=spawn read(0);print(task.value()or{e=>raise e})
}`
	runScopedSource(t, source, "7\ntrue\n13\n7\n13\n", false)
}

func TestScopedGenericSetCompletionPreservesFailureValues(t *testing.T) {
	source := `import able.collections.array.*
fn main(){p:=dyn.def_package("scoped.member.completion")or{e=>raise e}
p.def("fn make()->Array(nil|bool|Error){[nil]};fn failure()->Error{do{raise \"payload\"}rescue{case e:Error=>e}}")or{e=>raise e}
dynimport scoped.member.completion.{make,failure}
a:=make();err:=failure()
print(a.set(0,nil)==void);print(a.set(0,false)==void);print(a.set(0,err)==void)
print(a.get(0)or{e=>e.message()})
a.set(0,nil)or{e=>raise e};print(a.get(0)==nil)
}`
	runScopedSource(t, source, "true\ntrue\ntrue\npayload\ntrue\n", false)
}

func TestScopedGenericMethodsKeepHostState(t *testing.T) {
	source := `prelude java {final class ScopedHostState {static long count=10;}}
extern java fn advance()->i64{return ++ScopedHostState.count;}
methods Array T{fn inspect(self:Self)->i64{advance()}}
` + scopedArrayProducer + `print(advance());print(a.inspect());print(advance());print(a.inspect())}`
	runScopedSource(t, source, "11\n12\n13\n14\n", false)
}

func TestScopedGenericCallsDuringPartialInitialization(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self)->i64{later}}
fn early()->bool{
 p:=dyn.def_package("scoped.member.early")or{e=>raise e}
 p.def("fn make()->Array i64{[7_i64]}")or{e=>raise e}
 dynimport scoped.member.early.{make}
 do{make().inspect();false}rescue{case e:Error=>e.message().contains("Undefined variable")}
}
before:=early()
later:i64:=17_i64
fn main(){print(before);print(later)}`
	runScopedSource(t, source, "true\n17\n", false)
}

func TestScopedGenericMembersRetainNominalGlobalStorage(t *testing.T) {
	source := `struct State{count:i64}
state:=State{count:10_i64}
methods State{fn read(self:Self)->i64{self.count}}
methods Array T{fn inspect(self:Self)->i64{state.count+=1_i64;state.read()}}
` + scopedArrayProducer + `print(a.inspect());state.count=30_i64;print(a.inspect());print(state.read())}`
	runScopedSource(t, source, "11\n31\n31\n", false)
}
