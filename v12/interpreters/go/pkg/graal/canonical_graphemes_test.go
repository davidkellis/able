package graal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalGraphemeBoundariesAndSizedBaseConversion(t *testing.T) {
	useCanonicalOSLibrary(t)
	fixture := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_12_35_stdlib_grapheme_boundaries")
	data, err := os.ReadFile(filepath.Join(fixture, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Expect struct {
			Stdout []string `json:"stdout"`
		} `json:"expect"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	jar, err := compileFile(filepath.Join(fixture, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "canonical_graphemes.jar")
	if err := os.WriteFile(path, jar, 0600); err != nil {
		t.Fatal(err)
	}
	want := strings.Join(manifest.Expect.Stdout, "\n") + "\n"
	if got := runJar(t, graalJava(t), path); got != want {
		t.Fatalf("canonical text: %q, want %q", got, want)
	}
}
