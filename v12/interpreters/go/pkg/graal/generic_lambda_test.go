package graal

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericAnonymousFunctionFixture(t *testing.T) {
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "07_02_01_verbose_anonymous_fn", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "adder 5\nmul 12\nshow 12\nwhere 7\n")
}

func TestGenericAnonymousAndDisplaySharedFixtures(t *testing.T) {
	for _, name := range []string{"07_17_generic_anonymous_values", "14_08_primitive_display_widths"} {
		t.Run(name, func(t *testing.T) {
			directory := filepath.Join("..", "..", "..", "..", "fixtures", "exec", name)
			body, err := os.ReadFile(filepath.Join(directory, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			var manifest struct {
				Expect struct {
					Stdout []string `json:"stdout"`
				} `json:"expect"`
			}
			if err := json.Unmarshal(body, &manifest); err != nil {
				t.Fatal(err)
			}
			runImplementationEntry(t, filepath.Join(directory, "main.able"), strings.Join(manifest.Expect.Stdout, "\n")+"\n")
		})
	}
}

func TestGenericAnonymousCallableContextsAndOuterParameters(t *testing.T) {
	source := `
fn invoke(f:(i64)->i64)->i64 {f(4_i64)}
fn make<T>(captured:T) {
 count:=0
 return fn<U>(value:U) {count+=1;print(captured);print(count);value}
}
fn main() {
 identity:=fn<T>(value:T)->T {value}
 narrow:(i32)->i32:=identity
 wide:(i64)->i64:=identity
 print(narrow(7))
 print(wide(8_i64))
 print(invoke(identity))
 print(invoke(fn<T>(value:T)->T {value}))
 first:=make("first")
 second:=make(9_i32)
 print(first(true))
 print(first(12_i64))
 print(second("second"))
 print(make("inline")(1_i32))
}`
	want := "7\n8\n4\n4\nfirst\n1\ntrue\nfirst\n2\n12\n9\n1\nsecond\ninline\n1\n1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generic_context.able", source)); got != want {
		t.Fatalf("generic contexts %q, want %q", got, want)
	}
}

func TestGenericAnonymousConstraintsAndArityAreChecked(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`interface Show {fn show(self:Self)->String};fn main() {f:=fn<T:Show>(x:T)->T {x};f(7)}`, "does not implement"},
		{`fn main() {f:=fn<T>(x:T)->T {x};f<i64,String>(7)}`, "type arguments"},
		{`fn main() {f:=fn<T>(x:T)->T {x};f(1,2)}`, "expects 1 arguments"},
		{`fn main() {f:=fn<T>(x:T)->String {"x"};g:(i32)->i32:=f;g(1)}`, "callable context"},
	} {
		if _, err := compileSource("generic_reject.able", []byte(tc.source)); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Fatalf("expected %q, got %v", tc.diagnostic, err)
		}
	}
}

func TestGenericAnonymousCaptureAndMultipleSignatures(t *testing.T) {
	source := `
struct Box { value:i32 }
fn main() {
  count:=0
  identity:=fn<T>(value:T)->T {count+=1;value}
  print(identity(7))
  print(identity<String>("text"))
  alias:=identity
  box:=Box {value:11}
  result:=alias(box)
  result.value=19
  print(box.value)
  print(count)
  count=20
  print(identity(true))
  print(count)
  inferred:=fn<T>(value:T) {value}
  print(inferred(3_i64))
  print(inferred("inferred"))
}`
	want := "7\ntext\n19\n3\ntrue\n21\n3\ninferred\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generic_capture.able", source)); got != want {
		t.Fatalf("generic closure output %q, want %q", got, want)
	}
}

func TestGenericAnonymousNestedFactoriesCallbacksAndSpawn(t *testing.T) {
	source := `
fn apply<T>(f:(T)->T,value:T)->T {f(value)}
fn use<F>(f:F)->i32 {f(11_i32)}
fn main() {
 outer:=fn() {return fn<T>(value:T)->T {value}}
 identity:=outer()
 print(apply(identity,3_i32))
 print(use(identity))
 print(apply(fn<T>(value:T)->T {value},"text"))
 future:Future i64:=spawn identity(9_i64)
 print(future.value()!)
 empty:=fn<T>()->?T {nil}
 typed:()->?i32:=empty
 print(typed())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_nested.able", source)); got != "3\n11\ntext\n9\nnil\n" {
		t.Fatalf("nested generic callables: %q", got)
	}
}

func TestGenericAnonymousPartialsAndOptionalArguments(t *testing.T) {
	source := `
fn main() {
 count:=0
 choose:=fn<T,U>(first:T,second:U)->T {count+=1;first}
 partial:(String)->i32:=choose(7)
 print(partial("ignored"))
 print(partial("again"))
 print(count)
 optional:=fn<T>(value:T,other:?i32)->T {print(other);value}
 print(optional("omitted"))
 print(optional("present",3))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_partial.able", source)); got != "7\n7\n2\nnil\nomitted\n3\npresent\n" {
		t.Fatalf("generic partials: %q", got)
	}
}

func TestGenericAnonymousImportedDefinitionAndCallerProof(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
struct Box {value:i64}
interface Score {fn score(self:Self)->i64}`,
		"producer.able": `package producer
import collisions.contracts.{Box,Score}
private impl Score for Box {fn score(self:Self)->i64 {self.value}}
fn make(offset:i64) {return fn<T:Score>(value:T)->i64 {value.score()+offset}}
identity:=fn<T>(value:T)->T {value}`,
		"main.able": `import collisions.contracts.{Box,Score}
import collisions.producer
private impl Score for Box {fn score(self:Self)->i64 {self.value+100_i64}}
fn main() {
 render:=producer.make(3_i64)
 box:=Box {value:7_i64}
 print(render(box))
 print(producer.identity("imported"))
 view:(Box)->i64:=render
 print(view(box))
}`,
	})
	runImplementationEntry(t, entry, "110\nimported\n110\n")
}

func TestGenericAnonymousCaptureAfterFailedAssignment(t *testing.T) {
	source := `fn main() {
 wrong:String|i32:="wrong"
 value:i32:=0
 do {value:i32=wrong} rescue {case _=>print("kept")}
 identity:=fn<T>(input:T)->T {
   do {print(value);input} ensure {print("cleanup")}
 }
 identity(1)
 value:i32=9
 print(identity("ok"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_undefined.able", source)); got != "kept\n0\ncleanup\n9\ncleanup\nok\n" {
		t.Fatalf("generic capture cleanup: %q", got)
	}
}

func TestGenericAnonymousContextPreservesFunctionInvariance(t *testing.T) {
	source := `interface Score {fn score(self:Self)->i64}
struct Box {value:i64}
impl Score for Box {fn score(self:Self)->i64 {self.value}}
fn main() {
 f:=fn<T>(value:Score,other:T)->i64 {value.score()}
 converted:(Box,i32)->i64:=f
 print(converted(Box {value:7_i64},0))
}`
	if _, err := compileSource("generic_interface_context.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "invariant callable context") {
		t.Fatalf("contravariant generic callable accepted: %v", err)
	}
	for _, source := range []string{
		`fn main() {f:=fn<T>(x:T)->T {x};g:(i32)->i64:=f;g(1)}`,
		`fn main() {f:=fn<T>(x:T)->T {x};g:(i32)->void:=f;g(1)}`,
	} {
		if _, err := compileSource("generic_result_invariance.able", []byte(source)); err == nil {
			t.Fatal("covariant generic callable accepted")
		}
	}
}

func TestGenericAnonymousReadsAndWritesModuleGlobals(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `count:i32=0
identity:=fn<T>(value:T)->T {count+=1;value}
fn main() {print(identity(7));print(identity("global"));print(count)}`})
	runImplementationEntry(t, entry, "7\nglobal\n2\n")
}

func TestDirectCallsDoNotConstructBoundFunctionShapes(t *testing.T) {
	source := `interface Score {fn score(self:Self)->i64}
struct Box {value:i64}
impl Score for Box {fn score(self:Self)->i64 {self.value}}
fn main() {box:=Box {value:7_i64};print(box.score())}`
	jar := compileJar(t, "direct_method.able", source)
	if got := runJar(t, graalJava(t), jar); got != "7\n" {
		t.Fatalf("direct method: %q", got)
	}
	z, err := zip.OpenReader(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, file := range z.File {
		if strings.HasPrefix(file.Name, "able/prog/Fn") {
			t.Fatalf("direct call constructed unused callable interface %s", file.Name)
		}
	}
}

func TestGenericAnonymousInnerBinderDoesNotUseOuterConstraintArgument(t *testing.T) {
	source := `interface Accept X {fn accept(self:Self,value:X)->i64}
struct Box {}
impl Accept i32 for Box {fn accept(self:Self,value:i32)->i64 {7_i64}}
fn make<T>(outer:T) {return fn<T:Accept T>(value:T)->i64 {7_i64}}
fn main() {f:=make(0_i32);print(f(Box {}))}`
	if _, err := compileSource("shadowed_generic_constraint.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("inner binder resolved an outer constraint argument: %v", err)
	}
}
