package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKernelConcurrencyImportsPreservePackageFiles(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: demo\n",
		"main.able": `package main
import able.kernel.{Channel}
fn main() {
  gate:Channel String:=Channel.new(1)
  task:=spawn {gate.receive(); answer()}
  gate.send("release")
  print(task.value())
}`,
		"other.able": "package main\nfn answer()->String {\"other file\"}\n",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	jar, err := compileFile(filepath.Join(root, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "kernel.jar")
	if err := os.WriteFile(path, jar, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "other file\n" {
		t.Fatalf("kernel import package: %q", got)
	}
}
