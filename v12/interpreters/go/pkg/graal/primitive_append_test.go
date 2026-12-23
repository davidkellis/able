package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const primitiveAppendLoop = `fn pour(out:Array i64,values:Array i64)->void {
 count:=values.len()
 i:=0
 loop {
  if i>=count {break}
  values.get(i) match {case nil=>{},case value:i64=>out.push(value)}
  i=i+1
 }
}`

func TestPrimitiveAppendGrowthAndSelfAlias(t *testing.T) {
	source := primitiveAppendLoop + `
fn main()->void {
 out:Array i64:=[99_i64];values:Array i64:=[0_i64,1_i64,2_i64,3_i64,4_i64,5_i64,6_i64,7_i64,8_i64,9_i64]
 pour(out,values);print(out);print(out.allocated);print(values)
 pour(values,values);print(values);print(values.allocated)
 empty:Array i64:=[];pour(out,empty);print(out.length);print(out.allocated)
}`
	jar := compileJar(t, "append_growth.able", source)
	want := "[99, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9]\n16\n[0, 1, 2, 3, 4, 5, 6, 7, 8, 9]\n[0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9]\n20\n11\n16\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("append growth/alias: got %q, want %q", got, want)
	}
	dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil || !strings.Contains(string(dump), "java/lang/System.arraycopy") {
		t.Fatalf("proved ordinary copy loop did not use bulk copying: %v\n%s", err, dump)
	}
}

func TestPrimitiveAppendCanonicalSource(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	if err := os.WriteFile(entry, []byte(`import able.collections.array.*
fn main()->void {
 out:Array u8:=[];values:Array u8:=[0_u8,1_u8,2_u8,3_u8,4_u8,5_u8,6_u8,7_u8,8_u8,9_u8]
 out.push_all(values);print(out);print(out.allocated)
 flags:Array bool:=[];flags.push_all([false,true,false]);print(flags)
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "canonical_append.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("canonical append rejected: %d", code)
	}
	if got := runJar(t, graalJava(t), jar); got != "[0, 1, 2, 3, 4, 5, 6, 7, 8, 9]\n16\n[false, true, false]\n" {
		t.Fatalf("canonical append: %q", got)
	}
	dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil || !strings.Contains(string(dump), "java/lang/System.arraycopy") {
		t.Fatalf("canonical source loop did not reach bulk copy: %v\n%s", err, dump)
	}
}
