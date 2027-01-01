package graal

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/internal/reporoot"
)

// testCompileServer is a client of one `ablegraal -serve` process.
type testCompileServer struct {
	command *exec.Cmd
	in      io.WriteCloser
	out     io.Reader
}

func startCompileServer(t *testing.T, compiler string) *testCompileServer {
	t.Helper()
	command := exec.Command(compiler, ServeFlag)
	command.Stderr = os.Stderr
	in, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	server := &testCompileServer{command, in, out}
	t.Cleanup(func() { in.Close(); _ = command.Wait() })
	return server
}

func (s *testCompileServer) request(directory string, environment, arguments []string) (int, []byte, error) {
	var body []byte
	text := func(value string) {
		body = binary.BigEndian.AppendUint32(body, uint32(len(value)))
		body = append(body, value...)
	}
	text(directory)
	body = binary.BigEndian.AppendUint32(body, uint32(len(arguments)))
	for _, value := range append(append([]string{}, arguments...), environment...) {
		text(value)
	}
	if _, err := s.in.Write(append(binary.BigEndian.AppendUint32(nil, uint32(len(body))), body...)); err != nil {
		return 0, nil, err
	}
	header := make([]byte, len(answerMark)+8)
	if _, err := io.ReadFull(s.out, header); err != nil {
		return 0, nil, err
	}
	if string(header[:4]) != answerMark {
		return 0, nil, fmt.Errorf("answer begins with %q", header)
	}
	output := make([]byte, binary.BigEndian.Uint32(header[8:]))
	_, err := io.ReadFull(s.out, output)
	return int(int32(binary.BigEndian.Uint32(header[4:]))), output, err
}

// recordedRequest is a run of the one-shot compiler by a program's runtime.
type recordedRequest struct {
	arguments []string
	artifact  string // the file it was asked to write
	exit      string
	output    []byte
	written   []byte
}

// recordCompilations runs jar with a compiler of its own for each request and
// returns the requests, whose input files it keeps in place.
func recordCompilations(t *testing.T, compiler, java, jar, directory string, environment []string) []recordedRequest {
	t.Helper()
	temporary, saved := t.TempDir(), t.TempDir()
	wrapper := filepath.Join(saved, "compiler")
	// The runtime removes its files; the copies are put back afterwards.
	script := `#!/bin/sh
n=1; while ! mkdir "$RECORD/$n" 2>/dev/null; do n=$((n + 1)); done
printf '%s\0' "$@" > "$RECORD/$n.arguments"
"$RECORD_COMPILER" "$@" > "$RECORD/$n.output" 2>&1; code=$?
echo $code > "$RECORD/$n.exit"
mkdir -p "$RECORD/files" && cp -R "$RECORD_FILES/." "$RECORD/files/"
while [ $# -gt 1 ]; do # a later request can write the same file
  if [ "$1" = -o ] && [ -f "$2" ]; then cp "$2" "$RECORD/$n.written"; fi
  shift
done
cat "$RECORD/$n.output"; exit $code
`
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := exec.CommandContext(ctx, java, "-Djava.io.tmpdir="+temporary, "-jar", jar)
	run.Dir = directory
	run.Env = append(append([]string{}, environment...), "ABLEGRAAL="+wrapper, "ABLE_GRAAL_SERVE=off", "ABLEGRAAL_MODE=",
		"RECORD="+saved, "RECORD_COMPILER="+compiler, "RECORD_FILES="+temporary)
	run.Stdin = nil
	output, _ := run.CombinedOutput() // fixtures may exit with any status
	t.Logf("program: %s", output)
	if ctx.Err() != nil {
		t.Fatalf("program did not end: %s", output)
	}
	var requests []recordedRequest
	for n := 1; ; n++ {
		arguments, err := os.ReadFile(filepath.Join(saved, fmt.Sprintf("%d.arguments", n)))
		if err != nil {
			break
		}
		request := recordedRequest{arguments: strings.Split(strings.TrimSuffix(string(arguments), "\x00"), "\x00")}
		request.output, _ = os.ReadFile(filepath.Join(saved, fmt.Sprintf("%d.output", n)))
		exit, _ := os.ReadFile(filepath.Join(saved, fmt.Sprintf("%d.exit", n)))
		request.exit = strings.TrimSpace(string(exit))
		requests = append(requests, request)
	}
	if len(requests) == 0 {
		return nil
	}
	if err := exec.Command("cp", "-R", filepath.Join(saved, "files")+"/.", temporary).Run(); err != nil {
		t.Fatal(err)
	}
	for i := range requests {
		for j, argument := range requests[i].arguments {
			if argument == "-o" {
				requests[i].artifact = requests[i].arguments[j+1]
			}
		}
		requests[i].written, _ = os.ReadFile(filepath.Join(saved, fmt.Sprintf("%d.written", i+1)))
	}
	return requests
}

// replayCompilations has the server answer the requests in order and then in
// reverse, so that of any two neighbours each follows the other once.
func replayCompilations(t *testing.T, server *testCompileServer, requests []recordedRequest, directory string, environment []string) {
	t.Helper()
	check := func(i int) {
		request := requests[i]
		if err := os.Remove(request.artifact); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		status, output, err := server.request(directory, environment, request.arguments)
		if err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		if fmt.Sprint(status) != request.exit || !bytes.Equal(steadyOutput(output), steadyOutput(request.output)) {
			t.Errorf("request %d: status %d, output %q; a new process has status %s, output %q", i+1, status, output, request.exit, request.output)
		}
		written, _ := os.ReadFile(request.artifact)
		if !bytes.Equal(written, request.written) {
			t.Errorf("request %d: the file differs from that of a new process in %s", i+1, differingEntries(written, request.written))
			_ = os.WriteFile(request.artifact, request.written, 0o644)
		}
	}
	start := time.Now()
	for i := range requests {
		check(i)
	}
	t.Logf("%d requests in %v", len(requests), time.Since(start).Round(time.Millisecond))
	for i := len(requests) - 1; i >= 0; i-- {
		check(i)
	}
}

// steadyOutput leaves out the random part of the name of the entry file that a
// package is compiled through, which an error can mention.
func steadyOutput(output []byte) []byte {
	return packageEntryName.ReplaceAll(output, []byte("$1"))
}

var packageEntryName = regexp.MustCompile("(able.dynamic.package.entry.)[0-9]+")

func differingEntries(first, second []byte) string {
	bodies := func(jar []byte) map[string]string {
		archive, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
		if err != nil {
			return map[string]string{"": fmt.Sprintf("%d bytes", len(jar))}
		}
		result := map[string]string{}
		for _, file := range archive.File {
			reader, err := file.Open()
			if err != nil {
				return nil
			}
			body, _ := io.ReadAll(reader)
			result[file.Name] = string(body)
		}
		return result
	}
	one, other := bodies(first), bodies(second)
	var names []string
	for name, body := range one {
		if known, ok := other[name]; !ok || known != body {
			at := 0
			for at < len(body) && at < len(known) && body[at] == known[at] {
				at++
			}
			part := func(text string) string { return text[max(0, at-60):min(len(text), at+60)] }
			names = append(names, fmt.Sprintf("%s (%q, not %q)", name, part(body), part(known)))
		}
	}
	for name := range other {
		if _, ok := one[name]; !ok {
			names = append(names, name+" (missing)")
		}
	}
	slices.Sort(names)
	return strings.Join(names[:min(len(names), 3)], "; ") + fmt.Sprintf("; %d entries", len(names))
}

func TestCompileServerMatchesNewProcesses(t *testing.T) {
	compiler, java := buildAblegraal(t), graalJava(t)
	jar := compileJar(t, "server.able", `
struct Pair { a: i32, b: String }
fn main() {
  p := dyn.def_package("served.one")!!
  p.def("struct Point { x: i32, y: i32 }\nfn sum(p: Point) -> i32 { p.x + p.y }\nfn make(x: i32) { Point { x: x, y: 2 } }")!!
  p.def("import able.collections.linked_list.{LinkedList}\nfn list() { l: LinkedList i32 = LinkedList.new()\n l.push_back(4)\n l }")!!
  p.def("fn broken( {") match { case e: Error => print("rejected"), case _ => print("accepted") }
  p.def("fn wrong() -> i32 { missing_name(1) }") match { case e: Error => print("rejected"), case _ => print("accepted") }
  dynimport served.one.{make, sum, list}
  print(sum(make(1)))
  print(list().len())
  print(dyn.eval("[1, 2].len() + 1")!!)
  p.def("fn sum(p) { 9 }")!!
  print(sum(make(1)))
  p.def("import able.std\nfn doubled(n: i64) -> i64 { [n, 2].map { x => x * 2 }.sum() }")!!
  p.def("fn tripled(n: i64) -> i64 { [n, 2].map { x => x * 3 }.sum() }")!!
  print(p.eval("doubled(3) + tripled(4)")!!)
}`)
	directory := t.TempDir()
	environment := testCompilerEnvironment(t)
	requests := recordCompilations(t, compiler, java, jar, directory, environment)
	if len(requests) < 11 { // else the program stopped early
		t.Fatalf("%d requests recorded", len(requests))
	}
	server := startCompileServer(t, compiler)
	replayCompilations(t, server, requests, directory, environment)
	if status, output, err := server.request(filepath.Join(directory, "none"), environment, nil); status != notStarted || err != nil {
		t.Errorf("missing directory: status %d, output %q, %v", status, output, err)
	}
	if status, output, err := server.request(directory, environment, []string{"-bad"}); status != 2 || err != nil || !bytes.Contains(output, []byte("-bad")) {
		t.Errorf("wrong argument: status %d, output %q, %v", status, output, err)
	}
}

// With ABLE_GRAAL_FIXTURE_SWEEP=1, the same for the shared fixtures that
// ABLE_GRAAL_FIXTURE_FILTER selects, with one server for all.
func TestCompileServerMatchesNewProcessesForFixtures(t *testing.T) {
	if os.Getenv("ABLE_GRAAL_FIXTURE_SWEEP") != "1" {
		t.Skip("set ABLE_GRAAL_FIXTURE_SWEEP=1 to compare the exec fixtures")
	}
	compiler, java := buildAblegraal(t), graalJava(t)
	directories, err := graalSweepFixtures(filepath.Join(reporoot.Path(), "v12", "fixtures", "exec"), os.Getenv("ABLE_GRAAL_FIXTURE_FILTER"))
	if err != nil {
		t.Fatal(err)
	}
	server := startCompileServer(t, compiler)
	compared := 0
	for _, directory := range directories {
		t.Run(filepath.Base(directory), func(t *testing.T) {
			var manifest graalFixtureManifest
			data, err := os.ReadFile(filepath.Join(directory, "manifest.json"))
			if err != nil || json.Unmarshal(data, &manifest) != nil {
				t.Fatalf("manifest: %v", err)
			}
			if len(manifest.Expect.TypecheckDiagnostics) > 0 {
				return
			}
			environment := testCompilerEnvironment(t)
			for key, value := range manifest.Env {
				environment = append(environment, key+"="+value)
			}
			jar := filepath.Join(t.TempDir(), "fixture.jar")
			compile := exec.Command(compiler, "-o", jar, "main.able")
			compile.Dir, compile.Env = directory, environment
			if output, err := compile.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, output)
			}
			requests := recordCompilations(t, compiler, java, jar, directory, environment)
			compared += len(requests)
			replayCompilations(t, server, requests, directory, environment)
		})
	}
	t.Logf("%d compilations compared", compared)
}
