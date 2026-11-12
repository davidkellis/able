package graal

import "testing"

func TestDeclaredArgumentSuppliesUnresolvedLocalFactoryContext(t *testing.T) {
	source := `fn consume(bytes:Array u8)->i64 {bytes.len() as i64}
fn main() {bytes:=Array.new();bytes.push(255_u8);alias:=bytes;print(consume(alias))}`
	if got := runJar(t, graalJava(t), compileJar(t, "forward_argument_context.able", source)); got != "1\n" {
		t.Fatalf("declared argument context: %q", got)
	}
}

func TestDeclaredArgumentContextsDoNotChooseConflictingOrOverloadedTypes(t *testing.T) {
	for _, source := range []string{
		`fn left(v:Array u8)->void {} fn right(v:Array i64)->void {}
fn main() {v:=Array.new();left(v);right(v)}`,
		`fn consume(v:Array u8)->void {} fn consume(v:Array i64)->void {}
fn main() {v:=Array.new();consume(v)}`,
	} {
		if _, err := compileSource("invalid_argument_context.able", []byte(source)); err == nil {
			t.Fatal("ambiguous argument consumers selected a local factory type")
		}
	}
}
