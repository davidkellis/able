//go:build unix

package graal

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// servedProgram runs a program whose compiler processes note their ids.
type servedProgram struct {
	t         *testing.T
	command   *exec.Cmd
	lines     *bufio.Scanner
	errors    bytes.Buffer
	directory string
	compiler  string
}

// startServedProgram compiles source and runs it in a directory of its own.
// Before a compiler process starts, first runs in its shell; N is its number.
func startServedProgram(t *testing.T, source, first string) *servedProgram {
	t.Helper()
	compiler, java := buildAblegraal(t), graalJava(t)
	directory := t.TempDir()
	file, jar := filepath.Join(directory, "main.able"), filepath.Join(directory, "main.jar")
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	compile := exec.Command(compiler, "-quiet", "-o", jar, file)
	compile.Env = testCompilerEnvironment(t)
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	wrapper := filepath.Join(directory, "compiler")
	script := fmt.Sprintf("#!/bin/sh\necho $$ >> '%s/servers'\nN=$(wc -l < '%s/servers')\n%s\nexec '%s' \"$@\"\n", directory, directory, first, compiler)
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	program := &servedProgram{t: t, directory: directory, compiler: compiler}
	program.command = exec.Command(java, "-Djava.io.tmpdir="+t.TempDir(), "-jar", jar)
	program.command.Dir = directory
	program.command.Env = append(testCompilerEnvironment(t), "ABLEGRAAL="+wrapper, "ABLEGRAAL_MODE=", "ABLE_GRAAL_SERVE=")
	program.command.Stderr = &program.errors
	output, err := program.command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := program.command.Start(); err != nil {
		t.Fatal(err)
	}
	program.lines = bufio.NewScanner(output)
	stop := time.AfterFunc(time.Minute, func() { _ = program.command.Process.Kill() })
	t.Cleanup(func() { stop.Stop() })
	return program
}

func (p *servedProgram) line() string {
	p.lines.Scan()
	return p.lines.Text()
}

// await(waits) until the program has written a file of this name; its output
// can stay in a buffer until it ends.
func (p *servedProgram) await(name string) {
	p.t.Helper()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(p.directory, name)); err == nil {
			return
		}
		if time.Now().After(deadline) {
			_ = p.command.Process.Kill()
			output, exit := p.end()
			p.t.Fatalf("no %s: output %q, exit %d, %s", name, output, exit, &p.errors)
		}
	}
}

// end reads the remaining output and waits for the program.
func (p *servedProgram) end() ([]string, int) {
	var rest []string
	for p.lines.Scan() {
		rest = append(rest, p.lines.Text())
	}
	_ = p.command.Wait()
	return rest, p.command.ProcessState.ExitCode()
}

func (p *servedProgram) servers() []int {
	body, _ := os.ReadFile(filepath.Join(p.directory, "servers"))
	var ids []int
	for _, field := range strings.Fields(string(body)) {
		id, err := strconv.Atoi(field)
		if err != nil {
			p.t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

// serves reports that id still is a process of this test's compiler; the id
// of one that ended can belong to another process.
func (p *servedProgram) serves(id int) bool {
	line, err := exec.Command("ps", "-o", "args=", "-p", strconv.Itoa(id)).Output()
	return err == nil && strings.Contains(string(line), p.compiler+" "+ServeFlag)
}

func (p *servedProgram) checkServersEnded() {
	p.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for _, id := range p.servers() {
		for p.serves(id) {
			if time.Now().After(deadline) {
				p.t.Fatalf("compiler process %d outlives its program", id)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
}

func TestCompileServerEndsWithItsProgram(t *testing.T) {
	const define = "  p := dyn.def_package(\"ends.one\")!!\n  p.def(\"fn one() { 1 }\")!!\n  dynimport ends.one.{one}\n  print(one())\n"
	const ready = "  fs.touch(\"ready\")!!\n"
	const more = ready + "  i := 0\n  loop {\n    i += 1\n    p.def(`fn more${i}(x: i32) { x + ${i} }`)!!\n  }\n"
	const rest = ready + "  await([Await.sleep_ms(50000_i64, { => 0 })])\n"
	for _, test := range []struct {
		name, source string
		signal       syscall.Signal
		exit         int
	}{
		{"normal", "fn main() {\n" + define + "}", 0, 0},
		{"exit", "import able.os\nfn main() {\n" + define + "  os.exit(3)\n}", 0, 3},
		{"error", "struct Bad {}\nimpl Error for Bad { fn message(self: Self) -> String { \"bad\" } fn cause(self: Self) -> ?Error { nil } }\nfn main() {\n" + define + "  raise Bad {}\n}", 0, 1},
		{"terminate", "import able.fs\nfn main() {\n" + define + rest + "}", syscall.SIGTERM, 128 + int(syscall.SIGTERM)},
		{"kill", "import able.fs\nfn main() {\n" + define + rest + "}", syscall.SIGKILL, -1},
		{"terminate while compiling", "import able.fs\nfn main() {\n" + define + more + "}", syscall.SIGTERM, 128 + int(syscall.SIGTERM)},
		{"kill while compiling", "import able.fs\nfn main() {\n" + define + more + "}", syscall.SIGKILL, -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			program := startServedProgram(t, test.source, "")
			if test.signal != 0 {
				program.await("ready")
				time.Sleep(200 * time.Millisecond) // some definitions further on
				if err := program.command.Process.Signal(test.signal); err != nil {
					t.Fatal(err)
				}
			}
			output, exit := program.end()
			if exit != test.exit || test.signal == 0 && strings.Join(output, "\n") != "1" {
				t.Errorf("output %q, exit %d, not %d: %s", output, exit, test.exit, &program.errors)
			}
			if count := len(program.servers()); count != 1 {
				t.Errorf("%d compiler processes, not 1", count)
			}
			program.checkServersEnded()
		})
	}
}

func TestCompileServerIsReplaced(t *testing.T) {
	const define = "fn main() {\n  p := dyn.def_package(\"again.one\")!!\n  p.def(\"fn one() { 1 }\") match { case e: Error => print(e.message()), case _ => print(\"defined\") }\n"
	t.Run("after a crash", func(t *testing.T) {
		program := startServedProgram(t, define+"  p.def(\"fn one() { 2 }\")!!\n  dynimport again.one.{one}\n  print(one())\n}",
			"if [ $N = 1 ]; then echo 'the compiler broke' >&2; exit 7; fi")
		if line := program.line(); !strings.Contains(line, "the compiler broke") {
			t.Errorf("first definition gives %q", line)
		}
		if rest, exit := program.end(); exit != 0 || strings.Join(rest, "\n") != "2" {
			t.Errorf("output %q, exit %d, %s", rest, exit, &program.errors)
		}
		if count := len(program.servers()); count != 2 {
			t.Errorf("%d compiler processes, not 2", count)
		}
	})
	t.Run("after a wrong answer", func(t *testing.T) {
		program := startServedProgram(t, define+"  p.def(\"fn one() { 2 }\")!!\n  dynimport again.one.{one}\n  print(one())\n}",
			"if [ $N = 1 ]; then echo 'not the protocol'; exec cat > /dev/null; fi")
		if line := program.line(); !strings.Contains(line, "not the protocol") {
			t.Errorf("first definition gives %q", line)
		}
		if rest, exit := program.end(); exit != 0 || strings.Join(rest, "\n") != "2" {
			t.Errorf("output %q, exit %d, %s", rest, exit, &program.errors)
		}
	})
	t.Run("when it was killed", func(t *testing.T) {
		program := startServedProgram(t, "import able.fs\n"+define+"  fs.touch(\"ready\")!!\n  while !fs.exists(\"go\") { await([Await.sleep_ms(10_i64, { => 0 })]) }\n  p.def(\"fn one() { 2 }\")!!\n  dynimport again.one.{one}\n  print(one())\n}", "")
		program.await("ready")
		id := program.servers()[0]
		if !program.serves(id) {
			t.Fatalf("process %d is not this test's compiler", id)
		}
		if err := syscall.Kill(id, syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(program.directory, "go"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if rest, exit := program.end(); exit != 0 || strings.Join(rest, "\n") != "defined\n2" {
			t.Errorf("output %q, exit %d, %s", rest, exit, &program.errors)
		}
		program.checkServersEnded()
	})
}

func TestCompileServerBoundsItsProcesses(t *testing.T) {
	program := startServedProgram(t, `
fn define(i: i32) -> i32 {
  p := dyn.def_package(`+"`many.p${i}`"+`)!!
  p.def(`+"`fn value() { ${i} }`"+`)!!
  dyn.eval(`+"`${i} * 2`"+`) match { case n: i32 => n, case _ => -1 }
}
fn main() {
  tasks := [spawn define(1), spawn define(2), spawn define(3), spawn define(4), spawn define(5), spawn define(6)]
  total := 0
  for task in tasks { total += task.value()!! }
  print(total)
}`, "")
	if rest, exit := program.end(); exit != 0 || strings.Join(rest, "\n") != "42" {
		t.Errorf("output %q, exit %d, %s", rest, exit, &program.errors)
	}
	if count := len(program.servers()); count < 1 || count > 2 {
		t.Errorf("%d compiler processes, not 1 or 2", count)
	}
	program.checkServersEnded()
}
