package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDerivedNominalIterationInStrictSource(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "14_01_derived_nominal_iteration", "main.able")
	jar := filepath.Join(t.TempDir(), "derived.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict derived iteration rejected: %d", code)
	}
	if got := runJar(t, graalJava(t), jar); got != "8\n1\n11\n1\n" {
		t.Fatalf("derived iteration/cleanup: %q", got)
	}
}

func TestDerivedNominalIterationChecksElementPattern(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "14_01_derived_nominal_iteration", "main.able")
	source, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	entry = filepath.Join(dir, "main.able")
	source = []byte(strings.Replace(string(source), "for value in cursor", "for value: String in cursor", 1))
	if err := os.WriteFile(entry, source, 0600); err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "invalid.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 1 {
		t.Fatalf("wrong derived element pattern accepted: %d", code)
	}
	if _, err := os.Stat(jar); !os.IsNotExist(err) {
		t.Fatalf("invalid derived element emitted an artifact: %v", err)
	}
}
