package graal

import "testing"

func TestLocalFactoryUsesDeclaredFieldDestination(t *testing.T) {
	source := `struct Buffer T {items:Array T}
fn replace(buffer:Buffer u8)->void {
 fresh:=Array.new();fresh.push(254);alias:=fresh;buffer.items=alias
}
fn main() {buffer:=Buffer u8 {items:[]};replace(buffer);print(buffer.items[0])}`
	if got := runJar(t, graalJava(t), compileJar(t, "local_field.able", source)); got != "254\n" {
		t.Fatalf("local field context: %q", got)
	}
}

func TestConflictingLocalFieldContextsDoNotChooseOne(t *testing.T) {
	source := `struct Buffers {bytes:Array u8,words:Array i64}
fn replace(buffer:Buffers)->void {fresh:=Array.new();buffer.bytes=fresh;buffer.words=fresh}
fn main() {replace(Buffers {bytes:[],words:[]})}`
	if _, err := compileSource("local_conflicts.able", []byte(source)); err == nil {
		t.Fatal("incompatible field contexts specialized an unresolved local")
	}
}
