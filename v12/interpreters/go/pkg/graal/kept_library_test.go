package graal

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A server lowers imported packages once (kept_library.go). Units that change
// what it kept, and packages whose source changes, must not show that.
func TestCompileServerWithKeptLibrariesMatchesNewProcesses(t *testing.T) {
	compiler, java := buildAblegraal(t), graalJava(t)
	directory := t.TempDir()
	tools := filepath.Join(directory, "tools", "tools.able")
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	source := `struct Tool { weight: i32 }
fn tool(weight: i32) -> Tool { Tool { weight } }
fn twice(n: i32) -> i32 { n * 2 }
`
	write(filepath.Join(directory, "package.yml"), "name: kept\n")
	write(tools, source)
	write(filepath.Join(directory, "main.able"), `
import kept.tools.{tool}
fn main() {
  p := dyn.def_package("kept_one")!!
  p.def("import able.std\nimport kept.tools.{Tool, tool, twice}\nfn first(n: i32) -> i32 { twice(n) }")!!
  p.def("interface Weighs for T { fn weight(self: Self) -> i32 }\nimpl Weighs for Tool { fn weight(self: Self) -> i32 { self.weight } }\nimpl Weighs for Array T { fn weight(self: Self) -> i32 { 1 } }")!!
  p.def("struct Box T { value: T }\nimpl Display for Box T { fn to_string(self: Self) -> String { \"box\" } }\nfn boxed() -> String { [Box { value: tool(1) }].map { b => b.to_string() }.first()!! }")!!
  print(p.eval("first(2) + [1].weight() + tool(5).weight()")!!)
  print(p.eval("boxed()")!!)
  q := dyn.def_package("kept_two")!!
  q.def("import able.std\nimport kept.tools.{Tool, tool, twice}\nfn second(n: i32) -> i32 { twice(n) + 1 }")!!
  q.def("fn wrong() -> i32 { [1].weight() }") match { case e: Error => print("rejected"), case _ => print("accepted") }
  print(q.eval("[second(1)].map { x => x + 1 }.len()")!!)
  print(tool(1).weight)
}`)
	environment := testCompilerEnvironment(t)
	jar := filepath.Join(t.TempDir(), "program.jar")
	compile := exec.Command(compiler, "-o", jar, "main.able")
	compile.Dir, compile.Env = directory, environment
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	requests := recordCompilations(t, compiler, java, jar, directory, environment)
	if len(requests) < 8 {
		t.Fatalf("%d requests recorded", len(requests))
	}
	// An expression leaves its package as it is (evaluation_unit.go).
	evaluations := 0
	for i, request := range requests {
		if request.exit != "0" || !slices.Contains(request.arguments, "-evaluated-program") {
			continue
		}
		if !bytes.Contains(request.written, []byte(evaluationPath)) { // a name in the archive
			continue
		}
		evaluations++
		if size, first := len(request.written), len(requests[0].written); size*4 > first {
			t.Errorf("request %d: an evaluation has %d bytes, the package %d", i+1, size, first)
		}
	}
	if evaluations != 3 {
		t.Errorf("%d evaluations that declare nothing, want 3", evaluations)
	}
	server := startCompileServer(t, compiler)
	replayCompilations(t, server, requests, directory, environment)

	compare := func(what string, request recordedRequest) {
		t.Helper()
		_ = os.Remove(request.artifact)
		run := exec.Command(compiler, request.arguments...)
		run.Dir, run.Env = directory, environment
		output, _ := run.CombinedOutput()
		want, _ := os.ReadFile(request.artifact)
		_ = os.Remove(request.artifact)
		status, answer, err := server.request(directory, environment, request.arguments)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(request.artifact)
		if status != run.ProcessState.ExitCode() || !bytes.Equal(steadyOutput(answer), steadyOutput(output)) || !bytes.Equal(got, want) {
			t.Errorf("%s: status %d, output %q; a new process has status %d, output %q; files differ in %s", what, status, answer, run.ProcessState.ExitCode(), output, differingEntries(got, want))
		}
		_ = os.WriteFile(request.artifact, request.written, 0o644) // later requests link to it
	}
	for i, changed := range []string{
		strings.Replace(source, "n * 2", "n * 3", 1),
		source + "fn added() -> i32 { missing( }\n",
		source + "struct Other { a: String }\nimpl Display for Tool { fn to_string(self: Self) -> String { \"tool\" } }\n",
		source,
	} {
		write(tools, changed)
		compare(fmt.Sprintf("source %d", i), requests[0])
		compare(fmt.Sprintf("source %d, next unit", i), requests[3])
	}
	write(filepath.Join(directory, "tools", "more.able"), "fn more() -> i32 { 1 }\n")
	compare("another file", requests[0])
	environment = append(environment, "ABLE_GRAAL_PRUNE=late")
	compare("another environment", requests[0])
}
