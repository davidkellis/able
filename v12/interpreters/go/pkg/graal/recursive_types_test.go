package graal

import (
	"strings"
	"testing"
)

func TestRecursiveNominalTypeTerminates(t *testing.T) {
	source := `
struct Node T { value:T, next:?Node T }
type List T = ?Node T
fn head(value: List i32)->?i32 { value!.value }
fn main() {
  tail := Node i32 { value: 2, next:nil }
  first := Node i32 { value: 1, next:tail }
  print(head(first))
  print(first.next!.value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "recursive.able", source)); got != "1\n2\n" {
		t.Fatalf("recursive type output: %q", got)
	}
}

func TestGrowingRecursiveLayoutErased(t *testing.T) {
	source := `struct Spiral T { value: T, next: ?Spiral (Array T) }
fn turns<T>(s: Spiral T) -> i32 { s.next match { case nil => 0, case n => 1 + turns(n) } }
fn main() {
 s := Spiral i32 { value: 1, next: Spiral (Array i32) { value: [2, 3], next: nil } }
 print(turns(s)); print(s.value + 1); print(s.next!.value.len())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "growing.able", source)); got != "1\n2\n2\n" {
		t.Fatalf("growing layout: %q", got)
	}
}

func TestOptionalAliasInfersFromPresentValuesAndIgnoresNil(t *testing.T) {
	source := `struct Node T {value:T,next:?Node T}
type List T = ?Node T
type Maybe T = ?T
fn push<T>(value:T,rest:List T)->List T {Node T {value:value,next:rest}}
fn identity<T>(value:Maybe T)->Maybe T {value}
fn pick<T>(first:Maybe T,last:T)->T {first or {last}}
fn main() {
 names:=push("head",push("tail",nil))
 loop {if names==nil {break};print(names!.value);names=names!.next}
 print(identity(7_i32));print(pick(nil,8_i32))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "optional_alias_inference.able", source)); got != "head\ntail\n7\n8\n" {
		t.Fatalf("optional alias inference: %q", got)
	}
	for _, invalid := range []string{
		`type Maybe T = ?T;fn identity<T>(value:Maybe T)->Maybe T {value};fn main(){print(identity(nil))}`,
		`type Maybe T = ?T;fn pick<T>(first:Maybe T,last:T)->T {last};fn main(){print(pick(1_i32,"conflict"))}`,
	} {
		if _, err := compileSource("invalid_optional_alias.able", []byte(invalid)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("expected optional alias inference rejection, got %v", err)
		}
	}
}
