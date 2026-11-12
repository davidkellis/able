package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func foreignInterfaceProgram(t *testing.T, body, main string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: foreignproofs\n",
		"defs.able": `package defs
interface Reader {
 fn read(self:Self)->i64
 fn copy(self:Self)->Self {self}
 fn default_read(self:Self)->i64 {self.read()}
}
interface Other {fn other(self:Self)->i64}
interface Generic {fn label<U>(self:Self,value:U)->String}
interface Read R {fn read(self:Self)->R}
interface WithArgs {fn apply(self:Self,n:i8,b:bool,s:String,f:f32,d:f64,c:char)->String}
interface Base {fn read(self:Self)->i64}
interface Child for Self: Base {fn extra(self:Self)->i64}
struct Item {value:i64}
interface Project {fn project(self:Self)->?Item}
interface Values {fn item(self:Self,present:bool)->?i64}
interface Transfer {
 fn change(self:Self,item:Item,delta:i64)->Item
 fn maybe(self:Self,item:Item,present:bool)->?Item
 fn checked(self:Self,item:Item,present:bool)->!Item
}
`,
		"main.able": "package main\nimport foreignproofs.defs.{Reader,Other,Generic,Read,WithArgs,Base,Child,Item,Project,Values,Transfer}\nfn adapt<I>(channel:i64)->?I {dyn.as_interface(__able_channel_receive(channel),I)}\nfn main(){p:=dyn.def_package(\"foreignproofs.runtime\")!;p.def(" + fmt.Sprintf("%q", body) + ") or {err=>raise err};" + main + "}",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "main.able")
}

func TestForeignInterfaceNonconformance(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `interface Reader {fn read(self:Self)->i64}
fn main(){p:=dyn.def_package("adapters.foreign")!;p.def("struct Foreign {value:i64};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {value:7_i64});0_i64}")!;dynimport adapters.foreign.{send};h:=__able_channel_new(1);send(h);print(dyn.as_interface(__able_channel_receive(h),Reader)==nil)}`
	if got := runJar(t, graalJava(t), compileJar(t, "foreign_nonconformance.able", source)); got != "true\n" {
		t.Fatalf("foreign nonconformance: %q", got)
	}
}

func TestForeignInterfaceSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_30_dyn_foreign_interface_proofs/main.able", "7\n9\ntrue\ntrue\n11\n9\n113\n9\ntrue\n")
}

func TestForeignInterfaceKernelError(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `struct Stop {};impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}};fn send(h:i64)->i64 {__able_channel_send(h,Stop {});0_i64}`
	source := `fn main(){p:=dyn.def_package("foreign.errors")!;p.def(` + fmt.Sprintf("%q", body) + `)!;dynimport foreign.errors.{send};h:=__able_channel_new(1);send(h);item:=__able_channel_receive(h);dyn.as_interface(item,Error) match {case err:Error=>print(err.message()),case nil=>print("missing")};__able_channel_close(h);print(dyn.as_interface(__able_channel_receive(h),Error)==nil)}`
	if got := runJar(t, graalJava(t), compileJar(t, "foreign_error.able", source)); got != "stop\ntrue\n" {
		t.Fatalf("foreign kernel Error: %q", got)
	}
}

func TestForeignInterfaceIndependentDeclarationIdentity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `interface Reader {fn read(self:Self)->i64};struct Foreign {};impl Reader for Foreign {fn read(self:Self)->i64 {7_i64}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	source := `interface Reader {fn read(self:Self)->i64};fn main(){p:=dyn.def_package("foreign.unrelated")!;p.def(` + fmt.Sprintf("%q", body) + `)!;dynimport foreign.unrelated.{send};h:=__able_channel_new(1);send(h);print(dyn.as_interface(__able_channel_receive(h),Reader)==nil)}`
	if got := runJar(t, graalJava(t), compileJar(t, "independent_reader.able", source)); got != "true\n" {
		t.Fatalf("independent interface declarations collided: %q", got)
	}
}

func TestForeignInterfaceConcurrentPolymorphicCalls(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	var main strings.Builder
	main.WriteString(`dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);a0:=dyn.as_interface(__able_channel_receive(h),Reader)!;`)
	for index := 1; index < 6; index++ {
		body := fmt.Sprintf(`import foreignproofs.defs.{Reader};struct Foreign {};impl Reader for Foreign {fn read(self:Self)->i64 {%d_i64}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`, index+19)
		fmt.Fprintf(&main, "p.def(%q)!;send(h);a%d:=dyn.as_interface(__able_channel_receive(h),Reader)!;", body, index)
	}
	main.WriteString(`fn probe(value:Reader)->i64 {index:=0_i64;total:=0_i64;while index < 100_i64 {total+=value.copy().default_read();index+=1_i64};total};`)
	for index := 0; index < 6; index++ {
		fmt.Fprintf(&main, "f%d:=spawn probe(a%d);", index, index)
	}
	for index := 0; index < 6; index++ {
		fmt.Fprintf(&main, "print(f%d.value()!);", index)
	}
	main.WriteString(`print(probe(a0));print(probe(a5));`)
	entry := foreignInterfaceProgram(t, foreignReaderBody, main.String())
	runImplementationEntry(t, entry, "700\n2000\n2100\n2200\n2300\n2400\n700\n2400\n")
}

func TestForeignInterfacePrimitiveOutcome(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Values};struct Foreign {};impl Values for Foreign {fn item(self:Self,present:bool)->?i64 {if present {7_i64} else {nil}}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);view:=dyn.as_interface(__able_channel_receive(h),Values)!;print(view.item(true) or {-1_i64});print(view.item(false) or {-1_i64})`)
	runImplementationEntry(t, entry, "7\n-1\n")
}

func TestForeignInterfaceSharedNominalOutcome(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Item,Project};struct Foreign {};impl Project for Foreign {fn project(self:Self)->?Item {Item {value:7_i64}}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);view:=dyn.as_interface(__able_channel_receive(h),Project)!;print(view.project()!.value)`)
	runImplementationEntry(t, entry, "7\n")
}

// Equal logical names and a shared Outcome cannot hide a different class role.
// This shape still requires conversion; sharing must not replace its private Error.
func TestForeignInterfaceRejectsUnconvertedNominalOutcome(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Item,Project};private impl Error for Item {fn message(self:Self)->String {"private"};fn cause(self:Self)->?Error {nil}};struct Foreign {};impl Project for Foreign {fn project(self:Self)->?Item {Item {value:7_i64}}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);do {view:=dyn.as_interface(__able_channel_receive(h),Project)!;print(view.project()!.value)} rescue {case err:Error=>print(err.message())}`)
	runImplementationEntry(t, entry, "foreign nominal interface slot conversion is not lowered yet\n")
}

// Producer semantic preflight now materializes this blanket implementation.
// Require callable evidence, rather than the former unsupported diagnostic.
func TestForeignInterfaceProducerMaterializesGenericProof(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Reader};struct Foreign {};impl<T> Reader for T {fn read(self:Self)->i64 {7_i64}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);do {view:=dyn.as_interface(__able_channel_receive(h),Reader);print(view==nil);checked:=view!;print(checked.read());print(checked.copy().read());print(checked.default_read())} rescue {case err:Error=>print(err.message())}`)
	runImplementationEntry(t, entry, "false\n7\n7\n7\n")
}

func TestForeignInterfaceSeparatelyPublishedProofs(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Item};fn send(h:i64)->i64 {__able_channel_send(h,Item {value:7_i64});0_i64}`
	evidence := `import foreignproofs.defs.{Item,Reader};impl Reader for Item {fn read(self:Self)->i64 {self.value}};fn marker()->i64 {0_i64};fn captured(h:i64)->i64 {view:Reader:=Item {value:11_i64};__able_channel_send(h,view);0_i64}`
	private := `import foreignproofs.defs.{Item,Reader};private impl Reader for Item {fn read(self:Self)->i64 {self.value}}`
	main := `q:=dyn.def_package("foreignproofs.evidence")!;q.def(` + fmt.Sprintf("%q", evidence) + `)!
dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);item:=__able_channel_receive(h)
print(dyn.as_interface(item,Reader)==nil)
dynimport foreignproofs.evidence.{marker,captured}
do {view:=dyn.as_interface(item,Reader)!;print(view.read())} rescue {case err:Error=>print(err.message())}
q.def("fn unrelated()->i64 {0_i64}")!
do {view:=dyn.as_interface(item,Reader)!;print(view.read())} rescue {case err:Error=>print(err.message())}
captured(h);kept:=dyn.as_interface(__able_channel_receive(h),Reader)!
q.def(` + fmt.Sprintf("%q", private) + `)!
print(dyn.as_interface(item,Reader)==nil);print(kept.copy().default_read())`
	entry := foreignInterfaceProgram(t, body, main)
	runImplementationEntry(t, entry, "true\n7\n7\ntrue\n11\n")
}

func TestForeignInterfaceImportLinkIsLazyAndKeepsRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Item};fn send(h:i64)->i64 {__able_channel_send(h,Item {value:7_i64});0_i64}`
	evidence := `import foreignproofs.defs.{Item,Reader};impl Reader for Item {fn read(self:Self)->i64 {self.value}};fn marker()->i64 {3_i64}`
	main := `fn expose()->i64 {dynimport foreignproofs.evidence.{marker};marker()}
q:=dyn.def_package("foreignproofs.evidence")!;q.def(` + fmt.Sprintf("%q", evidence) + `)!
dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);item:=__able_channel_receive(h)
print(dyn.as_interface(item,Reader)==nil)
a:=spawn expose();b:=spawn expose();print(a.value()!+b.value()!)
index:=0_i64;while index < 1000_i64 {expose();index+=1_i64}
do {view:=dyn.as_interface(item,Reader)!;print(view.read())} rescue {case err:Error=>print(err.message())}
q.def("fn marker()->i64 {5_i64}")!;print(expose())`
	entry := foreignInterfaceProgram(t, body, main)
	runImplementationEntry(t, entry, "true\n6\n7\n5\n")
}

func TestForeignInterfaceIndependentNominalsWithSameSpelling(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	other := `import foreignproofs.defs.{Reader};struct Foreign {};impl Reader for Foreign {fn read(self:Self)->i64 {9_i64}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, foreignReaderBody, `q:=dyn.def_package("foreignproofs.other")!;q.def(`+fmt.Sprintf("%q", other)+`)!
dynimport foreignproofs.runtime.{send};dynimport foreignproofs.other.{send::send_other}
h:=__able_channel_new(1);send(h);first:=dyn.as_interface(__able_channel_receive(h),Reader)!
send_other(h);second:=dyn.as_interface(__able_channel_receive(h),Reader)!
print(first.copy().read());print(second.copy().read());print(first.default_read())`)
	runImplementationEntry(t, entry, "7\n9\n7\n")
}

const foreignReaderBody = `import foreignproofs.defs.{Reader,Other}
struct Foreign {value:i64}
impl Reader for Foreign {fn read(self:Self)->i64 {self.value}}
cell:=Foreign {value:7_i64}
fn send(h:i64)->i64 {__able_channel_send(h,cell);0_i64}
fn send_view(h:i64)->i64 {view:Reader:=cell;__able_channel_send(h,view);0_i64}
fn mutate(value:i64)->i64 {cell.value=value;0_i64}`

func TestForeignInterfacePublicProofAndIdentity(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := foreignInterfaceProgram(t, foreignReaderBody, `dynimport foreignproofs.runtime.{send,mutate}
h:=__able_channel_new(1);send(h);item:=__able_channel_receive(h)
view:=dyn.as_interface(item,Reader) or {raise "missing Reader"}
print(view.read());mutate(9_i64);print(view.copy().default_read())
print(dyn.as_interface(item,Other)==nil)`)
	runImplementationEntry(t, entry, "7\n9\ntrue\n")
}

func TestForeignInterfaceInstantiatedGenericSlot(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Generic}
struct Foreign {}
impl Generic for Foreign {fn label<U>(self:Self,value:U)->String {"generic"}}
fn seed()->String {view:Generic:=Foreign {};view.label(1_i64)}
fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send}
h:=__able_channel_new(1);send(h);view:=dyn.as_interface(__able_channel_receive(h),Generic)!
print(view.label(7_i64))`)
	runImplementationEntry(t, entry, "generic\n")
}

func TestForeignInterfaceBoundTypeArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Read};struct Foreign {};impl Read i64 for Foreign {fn read(self:Self)->i64 {7_i64}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send}
h:=__able_channel_new(1);send(h)
print(adapt<Read i64>(h)!.read());send(h);print(adapt<Read String>(h)==nil)`)
	runImplementationEntry(t, entry, "7\ntrue\n")
}

func TestForeignInterfacePrimitiveSlotArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{WithArgs};struct Foreign {};impl WithArgs for Foreign {fn apply(self:Self,n:i8,b:bool,s:String,f:f32,d:f64,c:char)->String {if n == 7_i8 && b && s == "ok" && f == 1.5_f32 && d == 2.5_f64 && c == 'λ' {"passed"} else {"wrong"}}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h)
print(dyn.as_interface(__able_channel_receive(h),WithArgs)!.apply(7_i8,true,"ok",1.5_f32,2.5_f64,'λ'))`)
	runImplementationEntry(t, entry, "passed\n")
}

func TestForeignInterfaceCapturedBase(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Base,Child};struct Foreign {};private impl Base for Foreign {fn read(self:Self)->i64 {7_i64}};private impl Child for Foreign {fn extra(self:Self)->i64 {9_i64}};fn send(h:i64)->i64 {view:Child:=Foreign {};__able_channel_send(h,view);0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h)
item:=__able_channel_receive(h);print(dyn.as_interface(item,Base)!.read());print(dyn.as_interface(item,Child)!.extra())`)
	runImplementationEntry(t, entry, "7\n9\n")
}

func TestForeignInterfaceCapturedPrivateProof(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Reader}
struct Foreign {value:i64}
private impl Reader for Foreign {fn read(self:Self)->i64 {self.value}}
fn send(h:i64)->i64 {cell:=Foreign {value:7_i64};__able_channel_send(h,cell);0_i64}
fn send_view(h:i64)->i64 {view:Reader:=Foreign {value:11_i64};__able_channel_send(h,view);0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send,send_view}
h:=__able_channel_new(1);send(h);print(dyn.as_interface(__able_channel_receive(h),Reader)==nil)
send_view(h);view:=dyn.as_interface(__able_channel_receive(h),Reader) or {raise "missing captured Reader"}
print(view.copy().default_read())`)
	runImplementationEntry(t, entry, "true\n11\n")
}

func TestForeignInterfaceOldViewSurvivesRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	replacement := `import foreignproofs.defs.{Reader};struct Foreign {value:i64};impl Reader for Foreign {fn read(self:Self)->i64 {self.value+100_i64}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {value:13_i64});0_i64}`
	entry := foreignInterfaceProgram(t, foreignReaderBody, `dynimport foreignproofs.runtime.{send}
h:=__able_channel_new(1);send(h);old:=dyn.as_interface(__able_channel_receive(h),Reader)!
p.def(`+fmt.Sprintf("%q", replacement)+`)!
send(h);next:=dyn.as_interface(__able_channel_receive(h),Reader)!
print(old.copy().read());print(next.copy().read());print(old.default_read())`)
	runImplementationEntry(t, entry, "7\n113\n7\n")
}
