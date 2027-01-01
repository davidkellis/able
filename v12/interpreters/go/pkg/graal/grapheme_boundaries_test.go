package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExtendedGraphemeBoundaries(t *testing.T) {
	source := `fn check(text:String) {
 print(text.len_graphemes());print(text.graphemes().size());print(text.split("").size())
 for part in text.graphemes() {print(part.as_string());print(part.len_bytes());print(part.bytes().size())}
 it:=text.graphemes();print(it.size());print(it.size())
 for part in it {print(part.as_string());print(it.size())}
 print(it.size());it.close();print(it.size())
}
fn main() {check("e\u0301x");check("👩🏽‍💻🇺🇸");check("")}`
	want := "2\n2\n2\né\n3\n3\nx\n1\n1\n2\n2\né\n1\nx\n0\n0\n0\n" +
		"2\n2\n2\n👩🏽‍💻\n15\n15\n🇺🇸\n8\n8\n2\n2\n👩🏽‍💻\n1\n🇺🇸\n0\n0\n0\n" +
		"0\n0\n0\n0\n0\n0\n0\n"
	if got := runJar(t, graalJava(t), compileJar(t, "extended_graphemes.able", source)); got != want {
		t.Fatalf("extended graphemes: %q", got)
	}
}

func TestGraphemesAgainstUnicodeBreakTests(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	jar := compileJar(t, "grapheme_oracle.able", "fn main() {}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/GraphemeOracle.java")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("compile grapheme oracle: %v\n%s", err, output)
	}
	command = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.GraphemeOracle", "testdata/GraphemeBreakTest-16.0.0.txt")
	output, err := command.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(output), "grapheme oracle passed ") {
		t.Fatalf("Unicode break oracle: %v\n%s", err, output)
	}
	t.Log(strings.TrimSpace(string(output)))
}

func TestDynamicGraphemeDefinitionsAndRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
 p:=dyn.def_package("text.boundaries")!
 p.def("import able.text.string\nfn count(text:String)->i64 {text.len_graphemes()}")!
 dynimport text.boundaries.{count}
 total:i64:=0;index:i64:=0
 while index < 20000_i64 {total=total+count("e\u0301x");index=index+1}
 print(total)
 p.def("import able.text.string\nfn count(text:String)->i64 {text.len_chars()}")!
 print(count("e\u0301x"))
 p.def("import able.text.string\nfn count(text:String)->i64 {sum:i64:=0;for part in text.graphemes() {sum=sum+part.len_bytes()};sum}")!
 print(count("e\u0301x"))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_graphemes.able", source)); got != "40000\n3\n4\n" {
		t.Fatalf("dynamic text boundaries: %q", got)
	}
}

func TestGraphemeBytesAreIndependentSnapshots(t *testing.T) {
	source := `fn main() {for part in "e\u0301".graphemes() {
 a:=part.bytes();b:=part.bytes();a[0]=120_u8
 print(b[0]);print(part.as_string());print(part.len_bytes());print(part.bytes()[0])
}}`
	if got := runJar(t, graalJava(t), compileJar(t, "grapheme_bytes.able", source)); got != "101\né\n3\n101\n" {
		t.Fatalf("grapheme byte snapshots: %q", got)
	}
}
