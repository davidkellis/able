package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestLocalInitializationProducesStableProgramImage(t *testing.T) {
	source := `struct Item {number:i64,text:String}
fn consume(n:i64)->i64 {
 first:=Item {number:n,text:"first"};second:=Item {number:2,text:"second"}
 changed:=Item {...first,number:3_i64};other:=Item {...second,text:"updated"}
 callback:=fn()->i64 {first.number+second.number+changed.number+other.number}
 sum:=0_i64;values:=Iterator i64 {gen=>gen.yield(callback());gen.yield(n)}
 for value in values {sum=sum+value};sum
}
fn main() {print(consume(7))}`
	var expected []byte
	for i := 0; i < 12; i++ {
		body, err := compileSource("stable_locals.able", []byte(source))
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
			image, err := io.ReadAll(reader)
			reader.Close()
			if err != nil {
				t.Fatal(err)
			}
			if expected == nil {
				expected = image
			} else if !bytes.Equal(expected, image) {
				t.Fatalf("Program image changed on compilation %d", i+1)
			}
		}
	}
	if len(expected) == 0 {
		t.Fatal("missing Program image")
	}
	if got := runJar(t, graalJava(t), compileJar(t, "stable_locals.able", source)); got != "21\n" {
		t.Fatalf("initialized locals: %q", got)
	}
}
