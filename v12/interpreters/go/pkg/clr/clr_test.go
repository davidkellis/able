package clr

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/graal"
)

// lower makes the jar that Translate takes.
func lower(t *testing.T, source string) []byte {
	t.Helper()
	jar := filepath.Join(t.TempDir(), "program.jar")
	if code := graal.Run([]string{"-quiet", "-net", "-typecheck", "strict", "-o", jar, source}); code != 0 {
		t.Fatalf("%s does not compile", source)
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

// The programs in testdata do on .NET what they do on the JVM. Runs only
// where DOTNET_ROOT asks for it, not with any SDK that happens to be installed.
func TestProgramsOnNet(t *testing.T) {
	if os.Getenv("DOTNET_ROOT") == "" {
		t.Skip("DOTNET_ROOT does not name a .NET SDK")
	}
	tools, err := OpenToolchain(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"arrays", "numbers"} {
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
			command := exec.Command(tools.Dotnet, filepath.Join(dir, "program.dll"))
			var out bytes.Buffer
			command.Stdout, command.Stderr = &out, &out
			err = command.Run()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Errorf("status: %v, expected 1", err)
			}
			if out.String() != string(want) {
				t.Errorf("printed\n%s\nexpected\n%s", out.String(), want)
			}
		})
	}
}
