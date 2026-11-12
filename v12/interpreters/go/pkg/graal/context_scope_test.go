package graal

import (
	"strings"
	"testing"
)

func TestMatchGuardsCannotInferFromBodyResults(t *testing.T) {
	for _, expression := range []string{
		`value:=false match {case _ if empty()=>source.items,case _=>source.items};print(value.len())`,
		`false match {case _ if empty()=>print(source.items.len()),case _=>print(0)}`,
	} {
		source := `struct Source {items:Array i32};fn empty<T>()->Array T {[]}
fn main(){source:=Source {items:[7]};` + expression + `}`
		_, err := compileSource("invalid_match_guard_context.able", []byte(source))
		if err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("guard inferred from unrelated result: %v", err)
		}
		t.Logf("guard context diagnostic: %v", err)
	}
}

func TestKernelCapacityArgumentsHaveTheirOwnContext(t *testing.T) {
	source := `import able.kernel.{Channel}
fn identity<T>(value:T)->T {value}
struct Wrap T {channel:Channel T}
fn wrap<T>()->Wrap T {Wrap {channel:Channel.new(identity(1))}}
fn main(){bytes:Array u8:=Array.with_capacity(identity(1));bytes.write_slot(0,255);print(bytes.read_slot(0));value:=wrap<String>();print(value.channel.try_send("ok"));print(value.channel.receive() or {"missing"})}`
	if got := runJar(t, graalJava(t), compileJar(t, "kernel_capacity_context.able", source)); got != "255\ntrue\nok\n" {
		t.Fatalf("kernel capacity argument context: %q", got)
	}
}
