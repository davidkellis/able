package graal

import (
	"strings"
	"testing"
)

func TestScalarTextLengthsPreserveCopiesMutationAndOrder(t *testing.T) {
	source := `fn event(value:i64)->i64 {print(value);value}
fn run(n:i64) {
 words:=["é","a","😀","","e\u0301"]
 words[event(1)] = (words[event(2)] or {err=>raise err})
 print((words[n] or {err=>raise err}).len_bytes());print((words[1] or {err=>raise err}));print((words[4] or {err=>raise err}).len_bytes())
 words[0]="🦀";words[2]=(words[0] or {err=>raise err});print((words[2] or {err=>raise err}).len_bytes());print((words[0] or {err=>raise err}).len_bytes())
 words[1]="";print((words[1] or {err=>raise err}).len_bytes())
 words[0]=(words[0] or {err=>raise err});print((words[0] or {err=>raise err}).len_bytes())
}
fn main() {run(1_i64)}`
	want := "2\n1\n4\n😀\n3\n4\n4\n0\n4\n"
	for _, program := range []string{source, strings.Replace(source, "words:=[", "unused:=0\nwords:=[", 1)} {
		if got := runJar(t, graalJava(t), compileJar(t, "scalar_text_sizes.able", program)); got != want {
			t.Fatalf("text sizes and argument order: %q", got)
		}
	}
}

func TestScalarTextLengthsKeepBoundsAndEscapingArrays(t *testing.T) {
	source := `fn read(n:i64)->i64 {words:=["é","😀"];(words[n] or {err=>raise err}).len_bytes()}
fn main() {
 print(read(0_i64));print(read(1_i64))
 read(-1_i64) rescue {case _:Error=>print("negative")}
 read(4294967296_i64) rescue {case _:Error=>print("wide")}
 words:=["a","é"];alias:=words;alias[0]="😀";print((words[0] or {err=>raise err}).len_bytes())
 captured:=["a","é"];change:=fn() {captured[0]="😀"};change();print((captured[0] or {err=>raise err}).len_bytes())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "scalar_text_boundaries.able", source)); got != "2\n4\nnegative\nwide\n4\n4\n" {
		t.Fatalf("text bounds and escaping aliases: %q", got)
	}
}

func TestScalarTextLengthsRespectSourceCallable(t *testing.T) {
	source := `fn len_bytes(value:String)->i64 {print("called");9_i64}
fn main() {words:=["é","😀"];words[0]=(words[1] or {err=>raise err});print((words[0] or {err=>raise err}).len_bytes())}`
	if got := runJar(t, graalJava(t), compileJar(t, "scalar_text_source_callable.able", source)); got != "called\n9\n" {
		t.Fatalf("source text callable lost its effects: %q", got)
	}
}
