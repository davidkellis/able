package graal

import (
	"strings"
	"testing"
)

const factoryFieldSource = `
struct Pair A B {left:?A,right:?B}
methods Pair A B {
 fn empty()->Self {print("factory");Pair {left:nil,right:nil}}
}
type Swapped A B = Pair B A
fn build()->String {
 left:?i32:=nil;right:?String:=nil
 value:=Swapped.empty()
 left=value.left
 right=value.right
 print("projected")
 print(left or {-1})
 right or {"empty"}
}
fn main(){print(build())}`

func TestFactoryLocalsInferNominalArgumentsFromLaterFieldUses(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "factory_field_context.able", factoryFieldSource)); got != "factory\nprojected\n-1\nempty\n" {
		t.Fatalf("factory field context: %q", got)
	}
}

func TestFactoryLocalsUseLaterKnownBindingDestinations(t *testing.T) {
	source := `struct Item T {value:?T}
fn empty<T>()->Item T {print("factory");Item {value:nil}}
fn consume(known:Item i32)->i32 {
 fresh:=empty()
 known=fresh
 known.value or {7}
}
fn main(){print(consume(Item i32 {value:1}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "factory_assignment_context.able", source)); got != "factory\n7\n" {
		t.Fatalf("factory assignment context/effects: %q", got)
	}
}

func TestDirectDestinationCompletesPartialFieldConstraints(t *testing.T) {
	source := `struct Ghost A B {left:?A}
methods Ghost A B {fn empty()->Self {Ghost {left:nil}}}
fn consume(target:Ghost i32 String)->i32 {
 left:?i32:=nil
 value:=Ghost.empty()
 left=value.left
 target=value
 target.left or {9}
}
fn main(){print(consume(Ghost i32 String {left:1}))}`
	if got := runJar(t, graalJava(t), compileJar(t, "partial_factory_fields.able", source)); got != "9\n" {
		t.Fatalf("partial factory field constraints: %q", got)
	}
}
func TestFactoryFieldContextsKeepConcreteConflictingAndDeferredTypes(t *testing.T) {
	definitions := `struct Pair A B {left:?A,right:?B}
methods Pair A B {fn empty()->Self {Pair {left:nil,right:nil}}}
type Fixed B = Pair i64 B
struct Ghost A B {left:?A}
methods Ghost A B {fn empty()->Self {Ghost {left:nil}}}
`
	for name, body := range map[string]string{
		"conflicting_fields": `left:?i32:=nil;other:?String:=nil;right:?String:=nil;value:=Pair.empty();left=value.left;other=value.left;right=value.right`,
		"concrete_arguments": `left:?i32:=nil;right:?String:=nil;value:=Pair.empty<i64,String>();left=value.left;right=value.right`,
		"fixed_alias":        `left:?i32:=nil;right:?String:=nil;value:=Fixed.empty();left=value.left;right=value.right`,
		"deferred_only":      `left:?i32:=nil;right:?String:=nil;value:=Pair.empty();callback:=fn()->void {left=value.left;right=value.right}`,
		"phantom_parameter":  `left:?i32:=nil;value:=Ghost.empty();left=value.left`,
		"unrelated_local":    `left:?i32:=nil;right:?String:=nil;other:=Pair.empty<i32,String>();value:=Pair.empty();left=other.left;right=other.right`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compileSource("invalid_factory_field_context.able", []byte(definitions+"\nfn main(){"+body+"}"))
			if err == nil || strings.Contains(err.Error(), "parser:") {
				t.Fatalf("expected parsed context rejection, got %v", err)
			}
			t.Logf("context diagnostic: %v", err)
		})
	}
}
