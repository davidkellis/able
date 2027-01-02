package clr

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/pkg/graal"
)

// lower makes the jar that Translate takes.
// graal.Run is for one program in a process, so the tests run themselves for
// each.
const lowering = "ABLE_CLR_TEST_LOWERS"

func TestMain(m *testing.M) {
	if os.Getenv(lowering) != "" {
		os.Exit(graal.Run(os.Args[1:]))
	}
	os.Exit(m.Run())
}

func lower(t *testing.T, source string) []byte {
	t.Helper()
	jar := filepath.Join(t.TempDir(), "program.jar")
	command := exec.Command(os.Args[0], "-quiet", "-net", "-typecheck", "strict", "-o", jar, source)
	command.Env = append(os.Environ(), lowering+"=1")
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("%s does not compile: %v\n%s", source, err, out)
	}
	data, err := os.ReadFile(jar)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func testdata(t *testing.T, name string) string {
	t.Helper()
	file, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// The functions of arrays.able with loops that may keep their arrays, and
// those with loops that may not, and why.
func TestArraysLookedAtOnce(t *testing.T) {
	classes, _, _, err := readJar(lower(t, testdata(t, "arrays.able")))
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewProgram(classes, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"sum": "", "two_loops": "", "outside": "", "backwards": "", "known_twice": "",
		"grow_self": WhyGrows, "grow_other": WhyAlias, "grow_in_call": WhyGrows, "shrink_in_call": WhyGrows,
		"field_changes": WhyField,
	}
	for _, m := range p.Classes[programClass].Methods {
		why, ok := want[m.Name]
		if !ok {
			continue
		}
		delete(want, m.Name)
		b := p.Bodies[m]
		found := false
		for _, l := range b.Flow.Loops {
			uses, _ := p.LoopUses(b, l)
			for _, u := range uses {
				if u.Why == "" && why != "" && m.Name != "grow_other" || u.Why != "" && why == "" {
					t.Errorf("%s: %q, expected %q", m.Name, u.Why, why)
				}
				found = found || why == "" && u.Why == "" || why != "" && strings.HasPrefix(u.Why, why)
			}
		}
		if !found {
			t.Errorf("%s: no use of an array with the answer %q", m.Name, why)
		}
	}
	for name := range want {
		t.Errorf("no function %s", name)
	}
}

// Two loops share a view only when nothing between them changes the array.
func TestLoopsShareViews(t *testing.T) {
	classes, _, _, err := readJar(lower(t, testdata(t, "views.able")))
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewProgram(classes, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"apart": 1, "grown_between": 2, "called_between": 2}
	for _, m := range p.Classes[programClass].Methods {
		if n := want[m.Name]; n > 0 {
			if got := len(p.arrays(p.Bodies[m]).views); got != n {
				t.Errorf("%s: %d views, expected %d", m.Name, got, n)
			}
			delete(want, m.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("not found: %v", want)
	}
}

// What a function of the library receives as a number never is an object.
func TestNumbersInChannels(t *testing.T) {
	classes, _, _, err := readJar(lower(t, testdata(t, "channels.able")))
	if err != nil {
		t.Fatal(err)
	}
	p, err := NewProgram(classes, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	receives, heard := 0, 0
	for m, b := range p.Bodies {
		for k := range m.Code {
			if in := &m.Code[k]; in.Ref.Name == "receive" && "C:"+in.Ref.Class == chanType {
				receives++
				if p.hears(b, k) {
					heard++
				}
			}
		}
	}
	if heard == 0 || heard < receives {
		t.Errorf("%d of %d receives take both words", heard, receives)
	}
}

func TestUnknownCallsAreRefused(t *testing.T) {
	m, err := ReadManifest("type C:able/prog/Error interface\n")
	if err != nil {
		t.Fatal(err)
	}
	_, err = Translate(lower(t, testdata(t, "views.able")), m)
	if err == nil || !strings.Contains(err.Error(), "cannot build this program yet") {
		t.Errorf("translated for a runtime that has nothing: %v", err)
	}
}

// Overloads are chosen by the types of the call, not by what its values are
// known to be.
func TestOverloads(t *testing.T) {
	m, err := ReadManifest(`type C:x static
method C:x static show void bool
method C:x static show void i8
method C:x static show void r8
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"bool", "i8", "r8"} {
		if got, ok := m.Method("C:x", "show", true, []string{kind}); !ok || got.Params[0] != kind {
			t.Errorf("show(%s) calls show(%v)", kind, got.Params)
		}
	}
	if got, ok := m.Method("C:x", "show", true, []string{"str"}); ok {
		t.Errorf("show(str) calls show(%v)", got.Params)
	}
}

// The programs in testdata do on .NET what they do on the JVM, which the .out
// files hold: both outputs, then the status. Runs only where DOTNET_ROOT asks
// for it, not with any SDK that happens to be installed.
//
// endless and thousand are about tasks that never wait: the others run beside
// them, and main ends.
func TestProgramsOnNet(t *testing.T) {
	tools := toolchain(t)
	for _, name := range []string{"arrays", "numbers", "views", "chars", "unions", "flags", "ranges", "guarded", "between", "exact", "channels", "twice", "shared", "fills", "unroll", "rows", "callbacks", "variables", "products", "bigints", "words", "paths", "methods", "trick", "endless", "thousand", "errors/caused", "errors/divides", "errors/exact", "errors/narrow",
		"errors/index", "errors/passes", "errors/returned", "errors/status", "errors/tasks", "errors/unasked"} {
		t.Run(name, func(t *testing.T) {
			source := testdata(t, name+".able")
			text, err := Translate(lower(t, source), tools.Manifest)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := tools.Write(text, dir, "program"); err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(testdata(t, name+".out"))
			if err != nil {
				t.Fatal(err)
			}
			// A program that hangs must not outlive the test.
			limit, stop := context.WithTimeout(t.Context(), time.Minute)
			defer stop()
			command := exec.CommandContext(limit, tools.Dotnet, filepath.Join(dir, "program.dll"))
			command.Env = append(os.Environ(), "DOTNET_PROCESSOR_COUNT=4")
			var out bytes.Buffer
			command.Stdout, command.Stderr = &out, &out
			if err := command.Run(); command.ProcessState == nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&out, "status %d\n", command.ProcessState.ExitCode())
			if got := out.String(); got != string(want) {
				t.Errorf("printed\n%s\nexpected\n%s", got, want)
			}
		})
	}
}

func toolchain(t *testing.T) *Toolchain {
	t.Helper()
	if os.Getenv("DOTNET_ROOT") == "" {
		t.Skip("DOTNET_ROOT does not name a .NET SDK")
	}
	tools, err := OpenToolchain(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return tools
}

// Every function of the C# runtime says what it does to the objects it gets,
// and a program that calls one that says nothing, or something else than the
// JVM's does, is refused.
func TestEffectsAreStated(t *testing.T) {
	tools := toolchain(t)
	jar := lower(t, testdata(t, "trick.able"))
	for key, methods := range tools.Manifest.methods {
		for _, m := range methods {
			if _, err := stated(m.Effect); err != nil {
				t.Errorf("%s: %v", key, err)
			}
		}
	}
	const key = "arr(T) push"
	for _, effect := range []string{"", "none"} {
		right := tools.Manifest.methods[key]
		if len(right) == 0 {
			t.Fatalf("the runtime has no %s", key)
		}
		wrong := slices.Clone(right)
		for i := range wrong {
			wrong[i].Effect = effect
		}
		tools.Manifest.methods[key] = wrong
		if _, err := Translate(jar, tools.Manifest); err == nil || !strings.Contains(err.Error(), "push") {
			t.Errorf("a push that says %q is taken: %v", effect, err)
		}
		tools.Manifest.methods[key] = right
	}
}
