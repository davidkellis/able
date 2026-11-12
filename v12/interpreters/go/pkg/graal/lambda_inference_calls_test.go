package graal

import (
	"strings"
	"testing"
)

func TestLambdaInferencePreservesImportedCalls(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"types.able": `package types
struct Payload {value:i32}`,
		"main.able": `import collisions.types.{Payload}
fn select_items(items:Array Payload)->Array Payload {items}
fn identity<T>(value:T)->T {value}
fn visit(callback:i32->void)->void {callback(0)}
fn main() {
 items:Array Payload:=[Payload {value:7}]
 visit({index=>{selected:=select_items(items);print(selected.len());print(identity<i32>(index))}})
}`,
	})
	runImplementationEntry(t, entry, "1\n0\n")
}

func TestLambdaInferenceKeepsExplicitInvalidTypeArguments(t *testing.T) {
	source := `fn plain(value:i32)->i32 {value}
fn visit(callback:i32->void)->void {callback(3)}
fn main(){visit({value=>{print(plain<i32>(value))}})}`
	if _, err := compileSource("explicit_monomorphic_typeargs.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "not generic") {
		t.Fatalf("explicit call was rewritten: %v", err)
	}
}

func TestLambdaInferencePreservesNonGenericUFCSPrecedence(t *testing.T) {
	source := `interface Build {fn empty<T>(self:Self)->Array T}
struct Builder {}
impl Build for Builder {fn empty<T>(self:Self)->Array T {[]}}
fn empty(value:Build)->Array u8 {[7]}
fn visit(callback:i32->void)->void {callback(0)}
fn main(){visit({n=>void});value:Build:=Builder {};selected:Array u8:=value.empty();print(selected.len())}`
	if got := runJar(t, graalJava(t), compileJar(t, "lambda_probe_ufcs_precedence.able", source)); got != "1\n" {
		t.Fatalf("probe changed UFCS selection: %q", got)
	}
}
