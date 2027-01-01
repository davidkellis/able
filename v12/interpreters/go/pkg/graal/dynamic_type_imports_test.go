package graal

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestDynamicImportedDefaultsDoNotSubstituteProducerBindings(t *testing.T) {
	for _, tc := range []struct{ name, declaration string }{
		{"function", `private fn print(text:String)->void {}`},
		{"global", `print:=fn(text:String)->void {}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			producer := tc.declaration + `;interface Named {fn show(self:Self)->void {print("wrong")}};struct Item {n:i64};fn make()->Item {Item {n:0_i64}}`
			consumer := `dynimport imports.shadows.owner.{Named,Item,make};impl Named for Item {};fn read()->void {make().show()}`
			source := `fn main()->void {
 p:=dyn.def_package("imports.shadows.owner") or {e=>raise e};p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.shadows.consumer") or {e=>raise e}
 q.def(` + strconv.Quote(consumer) + `) match {
   case e:Error=>print(e.message()),
   case _=>{dynimport imports.shadows.consumer.{read};print("before");read();print("after")}
 }
}`
			got := runJar(t, graalJava(t), compileJar(t, "producer_shadow.able", source))
			// Complete dependency restoration may execute the producer. Until
			// then it must report that dependency rather than call a builtin.
			if got != "before\nafter\n" && (!strings.Contains(got, "unavailable producer binding print") || strings.Contains(got, "wrong")) {
				t.Fatalf("lost producer binding: %q", got)
			}
		})
	}
}

func TestDynamicImportedDefaultLocalCanShadowProducerBinding(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn print(text:String)->void {};interface Named {fn number(self:Self)->i64 {print:=fn()->i64 {7_i64};print()}};struct Item {n:i64};fn make()->Item {Item {n:0_i64}}`
	consumer := `dynimport imports.local_shadow.owner.{Named,Item,make};impl Named for Item {};fn read()->i64 {make().number() as i64}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.local_shadow.owner") or {e=>raise e};p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.local_shadow.consumer") or {e=>raise e};q.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.local_shadow.consumer.{read};print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_producer_shadow.able", source)); got != "7\n" {
		t.Fatalf("local shadow rejected: %q", got)
	}
}

func TestDynamicImportedDefaultsKeepStaticImportShadows(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main()->void {
 dynimport sourced.api.{make};make()
 q:=dyn.def_package("imports.static_shadow.consumer") or {e=>raise e}
 q.def("dynimport sourced.api.{Named,Item,make};impl Named for Item {};fn read()->void {make().show()}") match {
   case e:Error=>print(e.message()),
   case _=>{dynimport imports.static_shadow.consumer.{read};print("before");read();print("after")}
 }
}`, map[string]string{
		"api.able": `package api
import sourced.helper.{print}
interface Named {fn show(self:Self)->void {print("wrong")}}
struct Item {n:i64}
fn make()->Item {Item {n:0_i64}}`,
		"helper.able": "package helper\nfn print(text:String)->void {}",
	})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "static_import.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	got := runJar(t, graalJava(t), jar)
	if got != "before\nafter\n" && (!strings.Contains(got, "unavailable producer binding print") || strings.Contains(got, "wrong")) {
		t.Fatalf("lost static import: %q", got)
	}
}

func TestDynamicImportedUnusedDefaultsDoNotBlockProducerViews(t *testing.T) {
	producer := `private fn print(text:String)->void {};interface Named {fn show(self:Self)->void {print("wrong")}};struct Item {n:i64};private impl Named for Item {};fn make()->Named {Item {n:0_i64}};fn raw()->Item {Item {n:0_i64}}`
	for _, tc := range []struct{ name, consumer string }{
		{"captured", `dynimport imports.unused.owner.{Named,Item,make};fn read()->void {make().show()}`},
		{"override", `dynimport imports.unused.owner.{Named,Item,raw};impl Named for Item {fn show(self:Self)->void {}};fn read()->void {raw().show()}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := `fn main()->void {
 p:=dyn.def_package("imports.unused.owner") or {e=>raise e};p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.unused.consumer") or {e=>raise e};q.def(` + strconv.Quote(tc.consumer) + `) or {e=>raise e}
 dynimport imports.unused.consumer.{read};print("before");read();print("after")
}`
			if got := runJar(t, graalJava(t), compileJar(t, "unused_default.able", source)); got != "before\nafter\n" {
				t.Fatalf("unused default changed execution: %q", got)
			}
		})
	}
}

func TestDynamicImportedTypeHeadersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_49_dynamic_imported_interface_headers/main.able", "7\n900\n11\n")
}

func TestDynamicImportedInterfaceKeepsCapturedPrivateProof(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `interface Valued {fn value(self:Self)->i64}
struct Item {n:i64}
private impl Valued for Item {fn value(self:Self)->i64 {self.n}}
struct Box F {call:F,item:Item}
fn factory<T:Valued>(seed:T) {Box {item:seed,call:fn<U>(unused:U)->i64 {seed.value()}}}
fn make() {factory(Item {n:7_i64})}`
	consumer := `dynimport imports.proof.owner.{Item,Valued,make}
impl Valued for Item {fn value(self:Self)->i64 {900_i64}}
fn consume()->void {
  box:=make();print(box.call(7_i64));print(box.item.value())
  box.item.n=11_i64;print(box.call("other"));void
}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.proof.owner") or {e=>raise e}
 p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.proof.consumer") or {e=>raise e}
 q.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.proof.consumer.{consume};consume()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "imported_private_proof.able", source)); got != "7\n900\n11\n" {
		t.Fatalf("captured proof was reselected: %q", got)
	}
}

func TestDynamicImportedTypeHeadersDoNotReplayInitializers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `print("initialized")
interface Counted {fn count(self:Self)->i64}
struct Item {n:i64}
private struct Hidden {n:i64}
fn make()->Item {Item {n:7_i64}}`
	consumer := `dynimport imports.headers.owner.{Item::Row,Counted::Count,make}
impl Count for Row {fn count(self:Self)->i64 {self.n+1_i64}}
fn inspect(item:Row)->i64 {item.count()}
fn read()->i64 {inspect(make())}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.headers.owner") or {e=>raise e}
 p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.headers.consumer") or {e=>raise e}
 q.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.headers.consumer.{read};print(read())
 q.def("fn again()->i64 {read()+1_i64}") or {e=>raise e}
 dynimport imports.headers.consumer.{again};print(again())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "imported_type_headers.able", source)); got != "initialized\n8\n9\n" {
		t.Fatalf("imported header initialization: %q", got)
	}
}

func TestDynamicImportedTypeGenerationsRemainBound(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `interface Counted {fn count(self:Self)->i64};struct Item {n:i64}`
	consumer := `dynimport imports.generation.owner.{Item,Counted}
impl Counted for Item {fn count(self:Self)->i64 {self.n+1_i64}}
fn read()->i64 {Item {n:7_i64}.count()}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.generation.owner") or {e=>raise e}
 p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.generation.consumer") or {e=>raise e}
 q.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.generation.consumer.{read};print(read())
 p.def("interface Counted {fn count(self:Self,other:i64)->String};struct Item {label:String}") or {e=>raise e}
 q.def("fn again()->i64 {read()+1_i64}") or {e=>raise e}
 dynimport imports.generation.consumer.{again};print(again());print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "retained_import_generation.able", source)); got != "8\n9\n8\n" {
		t.Fatalf("retained imported generation: %q", got)
	}
}

func TestDynamicImportedInterfaceDefaultAndParameters(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `interface View T {fn get(self:Self)->T;fn copy(self:Self)->T {self.get()}}
struct Cell T {value:T}`
	consumer := `dynimport imports.parameters.owner.{View,Cell}
impl View i64 for Cell i64 {fn get(self:Self)->i64 {self.value}}
fn read()->i64 {view:View i64:=Cell {value:13_i64};view.copy()}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.parameters.owner") or {e=>raise e}
 p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.parameters.consumer") or {e=>raise e}
 q.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.parameters.consumer.{read};print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "parameterized_import.able", source)); got != "13\n" {
		t.Fatalf("parameterized imported interface: %q", got)
	}
}

func TestDynamicImportedPrivateTypeFailureDoesNotPublish(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void {
 p:=dyn.def_package("imports.private.owner") or {e=>raise e}
 p.def("private struct Hidden {n:i64};interface View {fn get(self:Self)->i64}") or {e=>raise e}
 q:=dyn.def_package("imports.private.consumer") or {e=>raise e}
 q.def("dynimport imports.private.owner.{Hidden,View};impl View for Hidden {fn get(self:Self)->i64 {self.n}};print(\"wrong initializer\")") match {
   case _:Error=>print("private rejected"),case _=>print("wrong success")
 }
 q.def("fn read()->i64 {17_i64}") or {e=>raise e}
 dynimport imports.private.consumer.{read};print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "private_type_import.able", source)); got != "private rejected\n17\n" {
		t.Fatalf("private imported declaration: %q", got)
	}
}

func TestDynamicImportedInheritedHeadersRetainDependencies(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	child := `dynimport imports.inherited.parent.{Parent}
interface Child for T:Parent {fn twice(self:Self)->i64 {self.value()+self.value()}}
struct Item {n:i64}`
	consumer := `dynimport imports.inherited.child.{Child,Item}
dynimport imports.inherited.parent.{Parent}
impl Parent for Item {fn value(self:Self)->i64 {self.n}}
impl Child for Item {}
fn read()->i64 {view:Child:=Item {n:7_i64};view.twice()}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.inherited.parent") or {e=>raise e}
 p.def("interface Parent for T {fn value(self:Self)->i64}") or {e=>raise e}
 q:=dyn.def_package("imports.inherited.child") or {e=>raise e}
 q.def(` + strconv.Quote(child) + `) or {e=>raise e}
 r:=dyn.def_package("imports.inherited.consumer") or {e=>raise e}
 r.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.inherited.consumer.{read};print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "inherited_import.able", source)); got != "14\n" {
		t.Fatalf("inherited imported declaration: %q", got)
	}
}

func TestDynamicImportedLoadedSourceTypeHeaders(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main()->void {
 dynimport sourced.api.{make};print(make().n)
 p:=dyn.def_package("imports.source.consumer") or {e=>raise e}
 p.def("dynimport sourced.api.{Item,View,make};impl View for Item {fn value(self:Self)->i64 {self.n+1_i64}};fn read()->i64 {item:Item:=make();item.value()}") or {e=>raise e}
 dynimport imports.source.consumer.{read};print(read())
}`, map[string]string{"api.able": `package api
interface View {fn value(self:Self)->i64}
struct Item {n:i64}
fn make()->Item {Item {n:7_i64}}`})
	runImplementationEntry(t, entry, "7\n8\n")
}

func TestDynamicImportedConcretePoolKeepsCapturedView(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `interface Valued {fn value(self:Self)->i64}
struct Item {n:i64}
private impl Valued for Item {fn value(self:Self)->i64 {self.n}}
fn make()->Valued {Item {n:17_i64}}`
	consumer := `dynimport imports.view.owner.{Valued,Item,make}
impl Valued for Item {fn value(self:Self)->i64 {900_i64}}
fn read()->void {view:=make();print(view.value());saved:=view.value;print(saved());void}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.view.owner") or {e=>raise e}
 p.def(` + strconv.Quote(producer) + `) or {e=>raise e}
 q:=dyn.def_package("imports.view.consumer") or {e=>raise e}
 q.def(` + strconv.Quote(consumer) + `) or {e=>raise e}
 dynimport imports.view.consumer.{read};read()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "imported_captured_view.able", source)); got != "17\n17\n" {
		t.Fatalf("consumer reselected a captured interface: %q", got)
	}
}

// A definition with a body that fails is compiled twice. The second time the
// imported union was unknown, and naming it in the message never ended.
func TestDynamicImportedUnionSurvivesSecondAttempt(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() -> void {
  a := dyn.def_package("imports.union.owner") or { e => raise e }
  a.def("union N = i32 | String\nfn make() -> N { 3 }\nfn keep(n: N) -> String { n match { case i: i32 => ` + "`i${i}`" + `, case s: String => s } }") or { e => raise e }
  b := dyn.def_package("imports.union.user") or { e => raise e }
  b.def("dynimport imports.union.owner.{N, make, keep}\nfn bad() -> String { n: N := make(); n.nothing() }") or { e => print(e.message()) }
  b.def("dynimport imports.union.owner.{N, make, keep}\nfn run() -> String { n: N := make(); keep(n) }") or { e => raise e }
  dynimport imports.union.user.{run}
  print(run())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "imported_union.able", source)); got != "imports.union.user:2:38 method nothing is not lowered yet\ni3\n" {
		t.Fatal(got)
	}
}
