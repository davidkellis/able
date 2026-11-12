package graal

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPackedIntegerArraysPreserveValuesAndMutators(t *testing.T) {
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "04_02_primitive_integer_array_storage", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, strings.Repeat("true\n", 8))
}

func TestPackedByteStringIgnoresCapacityAndCopiesSnapshots(t *testing.T) {
	entry := primitiveStringEntry(t, primitiveStringProvider, `import able.text.string.{String::Text}
fn bytes()->Array u8 {[97_u8,195_u8,169_u8,255_u8]}
fn main() {
 values:=bytes();values.reserve(24_i32);values.pop()
 text:=Text.from_bytes(values);print(text)
 values[0]=122_u8;print(text)
 snapshot:=text.bytes;snapshot[0]=120_u8;print(text)
 ascii:=[97_u8,255_u8];ascii.pop();plain:=Text.from_bytes(ascii)
 ascii[0]=122_u8;print(plain)
}`)
	runImplementationEntry(t, entry, "aé\naé\naé\na\n")
}

func TestPackedCharacterArraysPreserveUnicodeScalars(t *testing.T) {
	source := `fn chars()->Array char {['a','é','😀']}
fn main() {
 values:=chars();copy:=values.clone_shallow();copy.reserve(20_i32)
 values[0]='𐀀';copy.push('世')
 for value in values {print(value)}
 for value in copy {print(value)}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "packed_chars.able", source)); got != "𐀀\né\n😀\na\né\n😀\n世\n" {
		t.Fatalf("character storage: %q", got)
	}
}
