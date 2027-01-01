package moduleenv

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func TestMissingStdlibIsInstalled(t *testing.T) {
	const question = "The standard library isn't installed. Install it now? [Y/n] "
	offline := errors.New("no route to host")
	for name, test := range map[string]struct {
		answer      string
		interactive bool
		fetch       error
		asked       bool
		err         string
	}{
		"no terminal":   {"", false, nil, false, ""},
		"enter":         {"\n", true, nil, true, ""},
		"yes":           {"Yes\n", true, nil, true, ""},
		"no":            {"n\n", true, nil, true, "`able setup` installs it"},
		"end of input":  {"", true, nil, true, "`able setup` installs it"},
		"no network":    {"", false, offline, false, "installing it failed: no route to host; run `able setup`"},
		"no network, y": {"y\n", true, offline, true, "installing it failed: no route to host; run `able setup`"},
	} {
		t.Run(name, func(t *testing.T) {
			root := isolateEnvironment(t)
			checkout := filepath.Join(root, "home", "pkg", "src", "able", "pinned")
			envFile(t, filepath.Join(checkout, "package.yml"), "name: able\nversion: "+DefaultStdlibVersion+"\n")
			envFile(t, filepath.Join(checkout, "src", "ready.able"), "fn ready()->bool {true}\n")
			var out bytes.Buffer
			useStdlibConsole(t, stdlibConsole{in: strings.NewReader(test.answer), out: &out, interactive: test.interactive})
			path, err := ensureCachedStdlib(func(string, string, *driver.DependencySpec) (string, string, error) {
				return "pinned", "commit", test.fetch
			})
			if test.err != "" {
				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("error %v, want %q", err, test.err)
				}
			} else if _, statErr := os.Stat(filepath.Join(path, "ready.able")); err != nil || statErr != nil {
				t.Fatalf("not installed: %v %v", err, statErr)
			}
			want := ""
			if test.asked {
				want = question
			} else if test.fetch == nil {
				want = fmt.Sprintf("able: installed the standard library %s in %s\n", DefaultStdlibVersion, filepath.Dir(path))
			}
			if got := strings.TrimSuffix(out.String(), "\n"); got != strings.TrimSuffix(want, "\n") {
				t.Fatalf("said %q, want %q", got, want)
			}
		})
	}
}

// Only somebody who has a checkout of the library hears that the installed
// release may be older than the compiler, and hears it once.
func TestReleaseStdlibBesideCheckoutIsReported(t *testing.T) {
	root := isolateEnvironment(t)
	cached := filepath.Join(root, "home", "pkg", "src", "able", DefaultStdlibVersion)
	envFile(t, filepath.Join(cached, "package.yml"), "name: able\nversion: "+DefaultStdlibVersion+"\n")
	envFile(t, filepath.Join(cached, "src", "ready.able"), "fn ready()->bool {false}\n")
	envFile(t, filepath.Join(root, "work", "app", "main.able"), "fn main() {}\n")
	t.Chdir(filepath.Join(root, "work", "app"))
	var out bytes.Buffer
	useStdlibConsole(t, stdlibConsole{in: strings.NewReader(""), out: &out})
	RepeatNotes()
	t.Cleanup(RepeatNotes)
	use := func() {
		t.Helper()
		if _, err := ensureCachedStdlib(func(string, string, *driver.DependencySpec) (string, string, error) {
			return "", "", fmt.Errorf("the cached release must be reused")
		}); err != nil {
			t.Fatal(err)
		}
	}
	if nearbyStdlibCheckout() == "" { // the temporary directory itself may lie beside one
		use()
		if out.Len() != 0 {
			t.Fatalf("no checkout is around, yet: %q", out.String())
		}
	}
	checkout := filepath.Join(root, "work", "able-stdlib")
	envFile(t, filepath.Join(checkout, "package.yml"), "name: able\n")
	use()
	use()
	if note := out.String(); strings.Count(note, "\n") != 1 || !strings.Contains(note, filepath.Join(cached, "src")) || !strings.Contains(note, "ABLE_STDLIB_ROOT="+checkout) {
		t.Fatalf("note = %q", note)
	}
	out.Reset()
	RepeatNotes()
	envFile(t, filepath.Join(root, "home", "overrides.yml"), DefaultStdlibGitURL+": "+cached+"\n")
	use()
	if out.Len() != 0 {
		t.Fatalf("an override is configured, yet: %q", out.String())
	}
}

func useStdlibConsole(t *testing.T, console stdlibConsole) {
	saved := stdlibTerminal
	stdlibTerminal = &console
	stdlibDeclined.Store(false)
	t.Cleanup(func() { stdlibTerminal = saved; stdlibDeclined.Store(false) })
}
