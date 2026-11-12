package graal

import (
	"fmt"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestGeneratorCallbackProofStaysRejectedAfterUnitSibling(t *testing.T) {
	// Walk skips rejected descendants but still visits siblings. An empty unit
	// block must not turn a previously rejected callback escape into a proof.
	expression := ast.NewArrayLiteral([]ast.Expression{ast.ID("callback"), ast.NewBlockExpression(nil)})
	if linearCallbackHelper(ast.NewBlockExpression([]ast.Statement{expression}), map[string]bool{"callback": true}) {
		t.Fatal("callback escape accepted after a later unit expression")
	}
}

func TestGeneratorStaticCallbackArgumentsLocalsAndRepeatedCalls(t *testing.T) {
	source := `fn mark(n:i32)->i32 {print("argument");n}
fn visit(n:i32,yield:i32->void)->void {local:=n;yield(local);local+=1;yield(local)}
fn main(){n:=2
 values:=Iterator {gen=>visit(mark(n),gen.yield);visit(mark(n),gen.yield)}
 print("created");print(values.next());n=8;print(values.next());print(values.next());print(values.next());print(values.next())
 total:=0
 private_values:=Iterator i32 {gen=>visit(3,gen.yield)}
 for n in private_values {total+=n};print(total)
}`
	want := "created\nargument\n2\n3\nargument\n8\n9\n[iterator_end]\n7\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_static_callback.able", source)); got != want {
		t.Fatalf("static callback arguments/locals: %q, want %q", got, want)
	}
}

func TestGeneratorEscapingCallbacksAndHelperCleanup(t *testing.T) {
	source := `saved:i32->void:=fn(n:i32)->void {}
fn escape(callback:i32->void)->void {saved=callback;callback(4);callback(5)}
fn protected(callback:i32->void)->void {do {callback(6);callback(7)} ensure {print("helper closed")}}
fn main(){values:=Iterator i32 {gen=>escape(gen.yield)}
 print(values.next());saved(99) rescue {case _:Error=>print("escaped driver rejected")};print(values.next());values.close()
 guarded:=Iterator i32 {gen=>protected(gen.yield)};print(guarded.next());guarded.close()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generator_callback_escape.able", source)); got != "4\nescaped driver rejected\n5\n6\nhelper closed\n" {
		t.Fatalf("escaping/protected callbacks: %q", got)
	}
}

func TestExpandedGeneratorCallbackDiagnosticChain(t *testing.T) {
	lines := []string{
		"fn visit(n:i32,callback:i32->void)->void {callback(n+1)}",
		"fn main(){values:=Iterator i32 {gen=>visit(2147483647,gen.yield)};values.next()}",
	}
	source := strings.Join(lines, "\n") + "\n"
	got := jarFailure(t, compileJar(t, "expanded_callback_error.able", source))
	want := fmt.Sprintf("runtime: expanded_callback_error.able:1:%d integer overflow\nnote: expanded_callback_error.able:2:%d called from here\nnote: expanded_callback_error.able:2:%d called from here\n", strings.Index(lines[0], "n+1")+1, strings.Index(lines[1], "visit(")+1, strings.Index(lines[1], "values.next()")+1)
	if got != want {
		t.Fatalf("expanded callback diagnostic: %q, want %q", got, want)
	}
}
