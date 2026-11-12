package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenericCallsUseExplicitAndImplicitReturnContext(t *testing.T) {
	for name, want := range map[string]string{
		"07_08_return_context_generic_call_inference": "sizes 0 0\n",
		"07_14_generic_result_context":                "0\n0\n0\n255\n0\n0\n0\n0\n",
	} {
		t.Run(name, func(t *testing.T) {
			entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", name, "main.able")
			body, err := compileFile(entry)
			if err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(t.TempDir(), "return_context.jar")
			if err := os.WriteFile(jar, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), jar); got != want {
				t.Fatalf("return contexts: %q", got)
			}
		})
	}
}

func TestGenericResultContextFlowsThroughNestedArguments(t *testing.T) {
	source := `struct Parcel T {items:Array T}
fn collect<T>(items:Array T)->Parcel T {Parcel T {items:items}}
fn identity<T>(value:T)->T {value}
fn explicit()->Parcel u8 {return identity(collect([]))}
fn implicit()->Parcel u8 {identity(collect([]))}
fn main() {print(explicit().items.len());print(implicit().items.len())}`
	if got := runJar(t, graalJava(t), compileJar(t, "nested_return_context.able", source)); got != "0\n0\n" {
		t.Fatalf("nested return contexts: %q", got)
	}
}

func TestGenericResultContextFitsArrayAndIntegerLiterals(t *testing.T) {
	source := `struct Packet T {value:T}
fn packet<T>(value:T)->Packet T {Packet T {value:value}}
fn items<T>(values:Array T)->Packet (Array T) {Packet (Array T) {value:values}}
fn bytes()->Packet (Array u8) {items([1,255])}
fn byte()->Packet u8 {packet(255)}
fn main() {print(bytes().value[1]);print(byte().value)}`
	if got := runJar(t, graalJava(t), compileJar(t, "contextual_literals.able", source)); got != "255\n255\n" {
		t.Fatalf("contextual literals: %q", got)
	}
}

func TestGenericResultContextRejectsConflictingConcreteAndExplicitArguments(t *testing.T) {
	for _, expression := range []string{"packet(256)", "packet(1_i64)", "packet<i64>(1)"} {
		source := `struct Packet T {value:T};fn packet<T>(value:T)->Packet T {Packet T {value:value}}
fn make()->Packet u8 {` + expression + `};fn main() {print(make().value)}`
		if _, err := compileSource("conflicting_return_context.able", []byte(source)); err == nil {
			t.Fatalf("conflicting context accepted: %s", expression)
		}
	}
}

func TestGenericResultContextSuppliesResultOnlyParameters(t *testing.T) {
	source := `fn empty<T>()->Array T {[]}
fn direct()->Array u8 {empty()}
fn branch(flag:bool)->Array u8 {if flag {empty()} else {empty()}}
fn main() {print(direct().len());print(branch(true).len());print(branch(false).len())}`
	if got := runJar(t, graalJava(t), compileJar(t, "result_only_parameters.able", source)); got != "0\n0\n0\n" {
		t.Fatalf("result-only parameters: %q", got)
	}
}

func TestResultContextDoesNotSupplyDiscardedOrConditionExpressions(t *testing.T) {
	for _, statement := range []string{"empty();0", "if empty() {1} else {0}"} {
		source := `fn empty<T>()->T {raise "unused"}
fn make()->i32 {` + statement + `};fn main() {print(make())}`
		if _, err := compileSource("unrelated_return_context.able", []byte(source)); err == nil {
			t.Fatalf("unrelated result context supplied generic argument: %s", statement)
		}
	}
}

func TestGenericFunctionValueUsesCallableResultContext(t *testing.T) {
	source := `fn empty<T>()->Array T {[]}
fn factory()->()->Array u8 {empty}
fn main() {callback:()->Array u8:=empty;print(callback().len());print(factory()().len())}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_callable_result.able", source)); got != "0\n0\n" {
		t.Fatalf("generic callable result: %q", got)
	}
}
