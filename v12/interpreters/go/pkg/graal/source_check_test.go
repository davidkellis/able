package graal

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerSourceCheckingModes(t *testing.T) {
	for _, mode := range []string{"off", "warn", "strict"} {
		t.Run(mode, func(t *testing.T) {
			directory := t.TempDir()
			entry := filepath.Join(directory, "main.able")
			jar := filepath.Join(directory, "main.jar")
			// The checker rejects the non-exhaustive match; the compiler itself
			// accepts it, so off and warn still build and run the program.
			source := `fn main(){x: i32 | String := 1;print(x match{case _: i32=>true})}`
			if err := os.WriteFile(entry, []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			code := Run([]string{"-typecheck", mode, "-o", jar, entry})
			if mode == "strict" {
				if code != 1 {
					t.Fatalf("strict checking exit %d, want 1", code)
				}
				if _, err := os.Stat(jar); !os.IsNotExist(err) {
					t.Fatalf("strict checking emitted an artifact: %v", err)
				}
				return
			}
			if code != 0 {
				t.Fatalf("%s checking exit %d", mode, code)
			}
			if got := runJar(t, graalJava(t), jar); got != "true\n" {
				t.Fatalf("typed pattern result after %s checking: %q", mode, got)
			}
		})
	}
}

func TestCompilerSourceCheckingPreservesWidening(t *testing.T) {
	directory := t.TempDir()
	entry := filepath.Join(directory, "main.able")
	jar := filepath.Join(directory, "main.jar")
	if err := os.WriteFile(entry, []byte(`fn main(){value:i64:=0;result:=(value=13_i32);print(value);print(result)}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("valid widening rejected: exit %d", code)
	}
	if got := runJar(t, graalJava(t), jar); got != "13\n13\n" {
		t.Fatalf("checked assignment output: %q", got)
	}
}

func TestCompilerSourceDiagnosticsRetainLocations(t *testing.T) {
	entry := filepath.Join(t.TempDir(), "invalid.able")
	if err := os.WriteFile(entry, []byte("fn main(){\n  value:i32:=1_u64\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := checkCompilerSource(entry, entry, "strict", &output); err == nil {
		t.Fatal("missing strict diagnostic")
	}
	if text := output.String(); !strings.Contains(text, entry+":2:") || !strings.Contains(text, "literal 1_u64 has type u64, expected i32") {
		t.Fatalf("source diagnostic: %q", text)
	}
}

func TestCompilerSourceCheckingUsesModuleContext(t *testing.T) {
	directory := t.TempDir()
	entry := filepath.Join(directory, "main.able")
	files := map[string]string{
		"package.yml": "name: checking\n",
		"api.able":    "package api\nfn identity(value:i32)->i32{value}\n",
		"main.able":   "package main\nimport checking.api.{identity}\nfn main(){print(identity(1_u64))}\n",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var output bytes.Buffer
	if err := checkCompilerSource(entry, entry, "strict", &output); err == nil {
		t.Fatal("imported argument mismatch was not checked")
	}
	if text := output.String(); !strings.Contains(text, entry+":3:") || !strings.Contains(text, "literal 1_u64 has type u64, expected i32") {
		t.Fatalf("imported source diagnostic: %q", text)
	}
}

func TestCompilerSourceCheckingRejectsInvalidConfiguration(t *testing.T) {
	for _, args := range [][]string{
		{"-typecheck", "unknown", "unused.able"},
		{"-typecheck", "strict", "-dynamic-source", "unused.able"},
		{"-typecheck", "warn", "-dynamic-eval", "unused.able"},
		{"-typecheck", "strict", "-dynamic-generic", "unused.json", "unused.able"},
	} {
		if code := Run(args); code != 2 {
			t.Fatalf("invalid configuration %v: exit %d", args, code)
		}
	}
}
