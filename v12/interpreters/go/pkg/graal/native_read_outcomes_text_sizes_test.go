package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ownLength stands for the method of able.text.string, which loaded code would
// have to import.
const ownLength = `fn len_bytes(text:String)->i64 {text match {case "a"=>1_i64,case "é"=>2_i64,case "😀"=>4_i64,case _=>-1_i64}}
`

func outcomeTextJar(t *testing.T, name, source string, dynamic bool) string {
	t.Helper()
	data, err := compileSource(name, []byte(source), dynamic)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name+".jar")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNativeOutcomeTextSizesKeepFailedWritesAndRuntimeChecks(t *testing.T) {
	source := `fn read(n:i64)->i64 {
 words:=["é","a","😀"]
 words[1]=words[2]
 bad:=words[99]="replacement"
 print(bad match {case _:Error=>true,case _=>false})
 print(words[1].len_bytes());print(words[0].len_bytes())
 (words[-1]=words[0]) or {};(words[4294967296_i64]="ignored") or {}
 print(words[0].len_bytes());print(words[1].len_bytes())
 words[n].len_bytes()
}
fn main(){print(read(2_i64));print(do {read(99_i64);false} rescue {case _:Error=>true})}`
	want := "true\n4\n2\n2\n4\n4\ntrue\n4\n2\n2\n4\ntrue\n"
	if got := runJar(t, graalJava(t), outcomeTextJar(t, "runtime_text_sizes.able", ownLength+source, true)); got != want {
		t.Fatalf("sizes %q, want %q", got, want)
	}
}

func TestNativeOutcomeTextSizesKeepHandlersAndFallbacks(t *testing.T) {
	source := `fn length(n:i64)->i64 {
 words:=["é","😀"]
 words[0]=(words[1] or {err=>print("copy error");raise err})
 print((words[0] or {err=>raise err}).len_bytes())
 print((words[n] or {"missing"}).len_bytes())
 (words[n] or {err=>print("handler");raise err}).len_bytes()
}
fn propagated(n:i64)->!i64 {words:=["é","😀"];words[n]!.len_bytes()}
fn main(){print(length(1_i64));print(do {length(99_i64);false} rescue {case _:Error=>true});print(propagated(0_i64));print(propagated(99_i64) match {case _:Error=>true,case _=>false})}`
	want := "4\n4\n4\n4\n7\nhandler\ntrue\n2\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "handled_text_sizes.able", source)); got != want {
		t.Fatalf("handlers %q, want %q", got, want)
	}
}

func TestNativeOutcomeTextSizesRespectResultReceiverCallable(t *testing.T) {
	source := `fn len_bytes(value:!String)->i64 {print("called");value match {case text:String=>9_i64,case _:Error=>11_i64}}
fn read(n:i64)->i64 {words:=["é","😀"];words[n].len_bytes()}
fn main(){print(read(0_i64));print(read(99_i64))}`
	if got := runJar(t, graalJava(t), outcomeTextJar(t, "result_text_callable.able", source, true)); got != "called\n9\ncalled\n11\n" {
		t.Fatalf("Result callable %q", got)
	}
}

func TestNativeOutcomeTextSizesAvoidRepeatedEncoding(t *testing.T) {
	java := graalJava(t)
	for _, test := range []struct{ name, source string }{
		{"handled", `fn step(n:i64)->i64 {words:=["red","blue","é","green",""];words[1]=(words[2] or {err=>raise err});(words[n%5_i64] or {err=>raise err}).len_bytes()+n};fn main(){print(step(2_i64))}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			jar := outcomeTextJar(t, "text_no_encoding.able", test.source, false)
			if got := runJar(t, java, jar); got != "4\n" {
				t.Fatalf("output %q", got)
			}
			dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(dump), "java/lang/String.getBytes") || strings.Contains(string(dump), "class able/prog/Array_") {
				t.Fatalf("eligible scalar text still encodes or allocates array storage:\n%s", dump)
			}
		})
	}
}

func TestNativeOutcomeTextSizesCheckCopyRHSBeforeDestination(t *testing.T) {
	source := `fn copy(n:i64)->i64 {words:=["é","a"];words[0]=words[n];words[0].len_bytes()}
fn main(){print(copy(0_i64));print(copy(1_i64));print(do {copy(99_i64);false} rescue {case _:Error=>true})}`
	if got := runJar(t, graalJava(t), outcomeTextJar(t, "text_copy_rhs.able", ownLength+source, true)); got != "2\n1\ntrue\n" {
		t.Fatalf("copy RHS %q", got)
	}
}
