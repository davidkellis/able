package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDynamicDefinitionsShareGlobalLocations(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.shared")!
  p.def("fn initial()->i64 {print(\"initialized\");7_i64};value:=initial();fn bump()->i64 {value+=1_i64;value}")!
  dynimport globals.shared.{bump}
  print(bump())
  p.def("fn read()->i64 {value};fn write(n:i64)->i64 {value=n}")!
  dynimport globals.shared.{read,write}
  print(read());print(write(19_i64));print(bump());print(read())
  p.def("fn initial()->String {\"changed initializer\"}")!
  print(read())
  p.def("value=31_i64")!
  print(read());print(bump())
  p.def("fn read(") match {case _:Error=>print("parse error"),case _=>print("wrong")}
  print(read())
  q:=dyn.def_package("globals.separate")!
  q.def("value:i64:=101_i64;fn read()->i64 {value}")!
  dynimport globals.separate.{read::separate}
  print(separate());print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_shared_globals.able", source)); got != "initialized\n8\n8\n19\n20\n20\n20\n31\n32\nparse error\n32\n101\n32\n" {
		t.Fatalf("shared global locations: %q", got)
	}
}

func TestDynamicGlobalNominalAliasesAndClosures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.nominal")!
  p.def("struct Box T {value:T};box:=Box {value:7_i64};alias:=box;fn old()->i64 {alias.value}")!
  dynimport globals.nominal.{old}
  print(old())
  p.def("fn set(n:i64)->i64 {box.value=n;alias.value};fn rebound()->i64 {box=Box {value:29_i64};box.value}")!
  dynimport globals.nominal.{set,rebound}
  print(set(13_i64));print(old());print(rebound());print(old())
  p.def("fn read()->i64 {box.value};fn alias_read()->i64 {alias.value}")!
  dynimport globals.nominal.{read,alias_read}
  print(read());print(alias_read())
  p.def("counter:i64:=0_i64;callback:=fn(n:i64)->i64 {counter+=n;counter}")!
  p.def("fn invoke(n:i64)->i64 {callback(n)};fn reset()->i64 {counter=17_i64}")!
  dynimport globals.nominal.{invoke,reset}
  print(invoke(3_i64));print(reset());print(invoke(5_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_nominal_globals.able", source)); got != "7\n13\n13\n29\n13\n29\n13\n3\n17\n22\n" {
		t.Fatalf("nominal/callable global aliases: %q", got)
	}
}

func TestDynamicGlobalDestructuringAndNamespaceReplacement(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.pattern")!
  p.def("[left,right]:=[7_i64,11_i64]")!
  p.def("fn read()->i64 {left+right}")!
  dynimport globals.pattern.{read}
  print(read())
  p.def("[left,extra]:=[17_i64,19_i64]")!
  p.def("fn read()->i64 {left+right+extra}")!
  print(read())
  p.def("fn left()->i64 {23_i64};fn read()->i64 {left()+right+extra}")!
  print(read())
  p.def("fn read()->i64 {right+extra}")!
  print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_patterns.able", source)); got != "18\n47\n53\n30\n" {
		t.Fatalf("global destructuring/replacement: %q", got)
	}
}

func TestDynamicSourceExtensionSharesInitializedGlobals(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport sourced.state.{bump}
fn main() {
  print(bump())
  p:=dyn.package("sourced.state")!
  p.def("fn read()->i64 {value};fn write()->i64 {value=23_i64}")!
  dynimport sourced.state.{read,write}
  print(read());print(write());print(bump())
}`, map[string]string{
		"state.able": "package state\nvalue:i64:=7_i64\nfn bump()->i64 {value+=1_i64;value}",
	})
	runImplementationEntry(t, entry, "8\n8\n23\n24\n")
}

func TestDynamicGlobalScalarAndCompositeTypes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.types")!
  p.def("flag:=false;text:=\"old\";fraction:=1.25_f32;wide:=18446744073709551615_u64;letter:char:='λ';items:=[7_i64,11_i64];maybe:?i64:=nil;result:!i64:=17_i64;task:Future i64:=spawn {19_i64};union Choice=i64|String;choice:Choice:=\"union\"")!
  p.def("fn show()->void {print(flag);print(text);print(fraction);print(wide);print(letter);print(items[0] or {err=>raise err});print(maybe==nil);print(result or {err=>raise err});print(task.value() or {err=>raise err});choice match {case s:String=>print(s),case _=>print(\"wrong\")}}")!
  dynimport globals.types.{show}
  show()
  p.def("flag=true;text=\"new\";fraction=2.5_f32;items[0]=23_i64;maybe=29_i64")!
  show()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_types.able", source)); got != "false\nold\n1.25\n18446744073709551615\nλ\n7\ntrue\n17\n19\nunion\ntrue\nnew\n2.5\n18446744073709551615\nλ\n23\nfalse\n17\n19\nunion\n" {
		t.Fatalf("retained scalar/composite types: %q", got)
	}
}

func TestDynamicGlobalPublicationFailureKeepsState(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.failure")!
  p.def("value:i64:=7_i64;fn read()->i64 {value}")!
  dynimport globals.failure.{read}
  p.def("value=\"incompatible\";fn read()->i64 {99_i64}") match {case _:Error=>print("rejected"),case _=>print("wrong")}
  print(read())
  p.def("extra:i64:=1_i64//0_i64") match {case _:Error=>print("initializer error"),case _=>print("wrong")}
  p.def("extra:i64:=11_i64;fn total()->i64 {value+extra}")!
  dynimport globals.failure.{total}
  print(total());print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_failure.able", source)); got != "rejected\n7\ninitializer error\n18\n7\n" {
		t.Fatalf("global publication: %q", got)
	}
}

func TestDynamicGlobalUpdatesSynchronizeThroughFutures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.tasks")!
  p.def("value:i64:=7_i64;fn read()->i64 {value}")!
  p.def("fn write(n:i64)->i64 {value=n}")!
  dynimport globals.tasks.{read,write}
  task:=spawn {write(23_i64)}
  print(task.value() or {err=>raise err});print(read())
  p.def("fn add(n:i64)->i64 {value+=n;value}")!
  dynimport globals.tasks.{add}
  next:=spawn {add(11_i64)}
  print(next.value()!);print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_tasks.able", source)); got != "23\n23\n34\n34\n" {
		t.Fatalf("Future/global visibility: %q", got)
	}
}

func TestDynamicGlobalRedeclarationRequiresNewBinding(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.redeclare")!
  p.def("counter:i64:=7_i64;fn read()->i64 {counter}")!
  dynimport globals.redeclare.{read}
  print(read())
  p.def("counter:i64:=11_i64") match {case _:Error=>print("redeclaration"),case _=>print("wrong")}
  print(read())
  p.def("counter=11_i64")!
  print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_redeclaration.able", source)); got != "7\nredeclaration\n7\n11\n" {
		t.Fatalf("global declaration/assignment distinction: %q", got)
	}
}

func TestDynamicGlobalCapturedGenericInterfaces(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.interfaces")!
  p.def("interface Read R {fn read(self:Self)->R};struct Box T {value:T};impl<T> Read T for Box T {fn read(self:Self)->T {self.value}};first:Read i64:=Box {value:7_i64};second:Read String:=Box {value:\"text\"}")!
  p.def("fn first_read()->i64 {first.read()};fn second_read()->String {second.read()}")!
  dynimport globals.interfaces.{first_read,second_read}
  print(first_read());print(second_read())
  p.def("impl Read i64 for Box i64 {fn read(self:Self)->i64 {self.value+100_i64}};fn fresh()->i64 {view:Read i64:=Box {value:7_i64};view.read()}")!
  dynimport globals.interfaces.{fresh}
  print(first_read());print(second_read());print(fresh())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_interfaces.able", source)); got != "7\ntext\n7\ntext\n107\n" {
		t.Fatalf("captured generic global interfaces: %q", got)
	}
}

func TestDynamicGlobalGeneratorResumesOriginalBody(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("globals.iterator")!
  p.def("stream:=Iterator i64 {gen=>gen.yield(7_i64);gen.yield(11_i64)}")!
  p.def("fn take()->i64 {stream.next() match {case n:i64=>n,case _=>-1_i64}}")!
  dynimport globals.iterator.{take}
  print(take())
  p.def("fn stop()->void {stream.close()}")!
  dynimport globals.iterator.{stop}
  print(take());stop();print(take())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_global_generator.able", source)); got != "7\n11\n-1\n" {
		t.Fatalf("retained generator state: %q", got)
	}
}

func TestDynamicGlobalLinkageFailureIsReturnedAndRepairable(t *testing.T) {
	openJars(t)
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	jar := compileJar(t, "dynamic_global_linkage.able", "fn main() {}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir, "testdata/DynamicGlobalsOracle.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile global oracle: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "DynamicGlobalsOracle")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "dynamic global linkage checks passed\n" {
		t.Fatalf("global linkage oracle: %v\n%s", err, output)
	}
}
