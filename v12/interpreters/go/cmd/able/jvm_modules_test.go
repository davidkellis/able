package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// Host code may use any module of the JDK; a built program's runtime has it.
func TestBuiltRuntimeHasTheModulesOfHostCode(t *testing.T) {
	home, err := buildJDKHome()
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "main.able")
	program := `extern java fn client() -> String { return java.net.http.HttpClient.Version.HTTP_2.name(); }
extern java fn level() -> String { return java.util.logging.Level.INFO.getName(); }
fn main() -> void { print(client()); print(level()) }
`
	if err := os.WriteFile(source, []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"build", "-o", filepath.Join(dir, "out"), source}); code != 0 {
		t.Fatalf("able build: exit %d", code)
	}
	modules, err := programModules(home, filepath.Join(dir, "out", "main.jar"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(modules, []string{"java.logging", "java.net.http"}) {
		t.Fatalf("modules %v", modules)
	}
	output, err := exec.Command(filepath.Join(dir, "out", "main")).CombinedOutput()
	if err != nil || string(output) != "HTTP_2\nINFO\n" {
		t.Fatalf("%v\n%s", err, output)
	}
}
