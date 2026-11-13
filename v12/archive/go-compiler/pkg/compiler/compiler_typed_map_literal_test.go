package compiler

import (
	"strings"
	"testing"
)

const explicitMapCompilerSource = `package demo
import able.collections.hash_map.*
fn wrap<T>(value:T)->HashMap String T {#<String,T>{"key":value}}
fn main() {
 bytes:=#<String,u8>{"a":255}
 copy:=#<String,u8>{...bytes,"b":254}
 print(copy["a"]!);print(copy["b"]!);print(wrap<i64>(9_i64)["key"]!)
 source:=#<u8,u8>{7:8}
 widened:=#<u64,u64>{...source}
 print(widened[7_u64]!)
}
`

func TestCompilerExplicitMapUsesSharedSpecializedCarriers(t *testing.T) {
	result := compileNoFallbackExecSource(t, "ablec-explicit-map-carriers", explicitMapCompilerSource)
	body, ok := findCompiledFunction(result, "__able_compiled_fn_main")
	if !ok || !strings.Contains(body, "*HashMap_String_u8") || !strings.Contains(body, "__able_hash_map_set_impl") {
		t.Fatalf("explicit map nominal carrier lowering: %s", body)
	}
}

func TestCompilerExplicitMapExecutes(t *testing.T) {
	stdout := compileAndRunExecSourceWithOptions(t, "ablec-explicit-map-exec", explicitMapCompilerSource, Options{PackageName: "main", EmitMain: true})
	if strings.TrimSpace(stdout) != "255\n254\n9\n8" {
		t.Fatalf("explicit map execution: %q", stdout)
	}
}
