package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestUTF8LiteralProofPreservesInitializerEffectsAndOverflow(t *testing.T) {
	source := `fn make(n:i64)->i64 {
 bytes:=[((n+1_i64).&127_i64) as u8]
 text:=__able_String_to_builtin(bytes)
 encoded:=__able_String_from_builtin(text)
 ;(encoded[0] or {err=>raise err}) as i64
}
fn side()->i64 {print("once");42_i64}
fn main() {
 print(make(side()))
 print(make(9223372036854775807_i64) rescue {case _:Error=>-1_i64})
}`
	body, err := compileSource("literal_proof.able", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range archive.File {
		if file.Name != "able/prog/Program.class" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		code, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(code, []byte("kernel_decode_utf8")) || bytes.Contains(code, []byte("kernel_encode_utf8")) {
			t.Fatal("proven literal still decodes or encodes")
		}
	}
	jar := filepath.Join(t.TempDir(), "proof.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "once\n43\n-1\n" {
		t.Fatal(got)
	}
}

func TestUTF8LiteralProofRetainsUnprovenEncodingChecks(t *testing.T) {
	source := `fn check(n:i64)->i64 {
 bytes:=[237_u8,(128_i64+n%64_i64) as u8,128_u8]
 text:=__able_String_to_builtin(bytes)
 encoded:=__able_String_from_builtin(text)
 encoded.size() as i64
}
fn main() {print(check(0_i64));print(check(31_i64));print(check(32_i64) rescue {case _:Error=>-1_i64})}`
	if got := runJar(t, graalJava(t), compileJar(t, "unproven_literal.able", source)); got != "3\n3\n-1\n" {
		t.Fatal(got)
	}
}

func TestUTF8LiteralProofUsesEuclideanBoundsForNegativeInputs(t *testing.T) {
	source := `fn project(n:i64)->i64 {
 bytes:=[(65_i64+n%26_i64) as u8,195_u8,169_u8]
 text:=__able_String_to_builtin(bytes)
 encoded:=__able_String_from_builtin(text)
 ;((encoded[0] or {err=>raise err}) as i64)+(encoded.size() as i64)
}
fn main() {print(project(-1_i64));print(project(0_i64));print(project(26_i64));print(project(-26_i64))}`
	if got := runJar(t, graalJava(t), compileJar(t, "euclidean_literal.able", source)); got != "93\n68\n68\n68\n" {
		t.Fatal(got)
	}
}
