package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestOpenNativeLoopVersionsPreserveTransfersAndTypes(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn up(start:i64)->i64 {
 dynimport nativebounds.versions.{bound}
 n:=bound();i:=start
 while i < n {i+=1_i64}
 i
}
fn down(start:i64)->i64 {
 dynimport nativebounds.versions.{bound}
 n:=bound();i:=start
 while i > n {i-=1_i64}
 i
}
fn transfers()->i64 {
 dynimport nativebounds.versions.{bound}
 n:=bound();i:=0_i64
 result:=do {while i < n {
  i+=1_i64
  (do {if i == 2_i64 {continue};if i == 4_i64 {break 77_i64}}) ensure {print(i)}
 }
 }
 result match {case value:i64=>value,case _=>0_i64}
}
fn inspect()->void {
 dynimport nativebounds.versions.{bound}
 n:=bound();i:=0_i64
 while i < n {print(n match {case _:i32=>true,case _=>false});i+=1_i64}
}
fn main()->void {
 p:=dyn.def_package("nativebounds.versions") or{e=>raise e}
 p.def("fn bound()->i64 {9223372036854775807_i64}") or{e=>raise e}
 print(up(9223372036854775806_i64))
 p.def("fn bound()->i64 {-9223372036854775808_i64}") or{e=>raise e}
 print(down(-9223372036854775807_i64))
 p.def("fn bound()->u64 {9223372036854775808_u64}") or{e=>raise e}
 do {print(up(9223372036854775807_i64));print("unexpected")} rescue {case _:Error=>print("overflow")}
 p.def("fn bound()->i64 {5_i64}") or{e=>raise e}
 print(transfers())
 p.def("fn bound()->i32 {2_i32}") or{e=>raise e}
 inspect()
}`
	jar := compileJar(t, "native_loop_versions.able", source)
	want := "9223372036854775807\n-9223372036854775808\noverflow\n1\n2\n3\n4\n77\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("native loop transfers: %q, want %q", got, want)
	}
	archive, err := zip.OpenReader(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	for _, f := range archive.File {
		if f.Name != "able/prog/Program.class" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(body, []byte("\x01\x00\x06signed")) {
			t.Fatal("the semantic control did not exercise a native-bound version")
		}
		return
	}
	t.Fatal("missing program class")
}
