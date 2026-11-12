package graal

import (
	"strings"
	"testing"
)

const kernelArrayContextSource = `
struct Empty {}
struct Value T {value:T}
union Slot T = Empty | Value T
fn empty<T>()->Slot T {print("value");Empty {}}
fn missing<T>()->?T {print("option");nil}
fn index()->i32 {print("index");0}
fn main() {
 values:Array (Slot i32):=[]
 values.push(empty())
 _ = values.set(index(),empty())
 values.write_slot(index(),empty())
 values.write_slot(0,Value {value:7})
 values.read_slot(0) match {case v:Value i32=>print(v.value),case _=>print(-1)}
 options:Array (?i32):=Array.with_capacity(1)
 options.write_slot(index(),missing())
 print(options.read_slot(0) or {9})
 bytes:Array u8:=Array.with_capacity(2)
 bytes.write_slot(1,255)
 print(bytes.read_slot(1))
}`

func TestKernelArrayWritesSupplyGenericAndLiteralContexts(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "kernel_array_contexts.able", kernelArrayContextSource)); got != "value\nindex\nvalue\nindex\nvalue\n7\nindex\noption\n9\n255\n" {
		t.Fatalf("kernel Array contexts/evaluation order: %q", got)
	}
}

func TestKernelArrayWriteContextKeepsWidthAndConcreteChecks(t *testing.T) {
	for _, value := range []string{"256", "-1", "1_i64"} {
		source := `fn main(){values:Array u8:=Array.with_capacity(1);values.write_slot(0,` + value + `)}`
		_, err := compileSource("invalid_array_context.able", []byte(source))
		if err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid concrete/width value %s: %v", value, err)
		}
	}
}
