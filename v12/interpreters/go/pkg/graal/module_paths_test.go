package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func resolverPackage(t *testing.T) (string, string, string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("ABLE_HOME", filepath.Join(root, "home"))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	t.Setenv("ABLE_PATH", "")
	stdlib := filepath.Join(root, "stdlib")
	files := map[string]string{
		"stdlib/package.yml":          "name: able\nversion: 8.0.0\n",
		"stdlib/src/core/marker.able": "package marker\nfn number()->i32 {7}\n",
		"tools/package.yml":           "name: tools\n",
		"tools/lib.able":              "package lib\nfn number()->i32 {5}\n",
		"entry/main.able": `package main
import able.core.marker.{number::seven}
import tools.lib.{number::five}
fn main() {print(seven()); print(five())}
`,
	}
	for name, source := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, stdlib, filepath.Join(root, "entry", "main.able")
}

func TestModuleEnvironmentImports(t *testing.T) {
	root, stdlib, entry := resolverPackage(t)
	t.Setenv("ABLE_MODULE_PATHS", filepath.Join(stdlib, "src")+string(os.PathListSeparator)+filepath.Join(root, "tools"))
	t.Setenv("ABLE_STDLIB_ROOT", "")
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "environment.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "7\n5\n" {
		t.Fatalf("imports: %q", got)
	}
}

func TestModuleEnvironmentRetainsKernelImports(t *testing.T) {
	root, stdlib, entry := resolverPackage(t)
	t.Setenv("ABLE_MODULE_PATHS", filepath.Join(stdlib, "src")+string(os.PathListSeparator)+filepath.Join(root, "tools"))
	t.Setenv("ABLE_STDLIB_ROOT", "")
	source := `package main
import able.core.marker.{number::seven}
import tools.lib.{number::five}
import able.kernel.{__able_f64_bits}
fn main() {print(seven());print(five());print(__able_f64_bits(-0.0))}`
	if err := os.WriteFile(entry, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(root, "kernel-import.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n5\n9223372036854775808\n" {
		t.Fatalf("kernel with ordinary module paths: %q", got)
	}
}

func TestModuleLockfileSources(t *testing.T) {
	root, stdlib, entry := resolverPackage(t)
	t.Setenv("ABLE_MODULE_PATHS", "")
	t.Setenv("ABLE_STDLIB_ROOT", "")
	manifest := "name: demo\ndependencies:\n  tools:\n    path: ../tools\n"
	if err := os.WriteFile(filepath.Join(root, "entry", "package.yml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	lock := driver.NewLockfile("demo", "test")
	lock.Packages = []*driver.LockedPackage{{Name: "tools", Version: "1", Source: "path:../tools"}, {Name: "able", Version: "8.0.0", Source: "path:" + stdlib}}
	if err := driver.WriteLockfile(lock, filepath.Join(root, "entry", "package.lock")); err != nil {
		t.Fatal(err)
	}
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "locked.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "7\n5\n" {
		t.Fatalf("locked imports: %q", got)
	}
}

func TestCanonicalStdlibCollisionOnStandaloneSource(t *testing.T) {
	root, stdlib, entry := resolverPackage(t)
	if err := os.WriteFile(entry, []byte("fn main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "package.yml"), []byte("name: able\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_MODULE_PATHS", stdlib+string(os.PathListSeparator)+other)
	t.Setenv("ABLE_STDLIB_ROOT", "")
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "multiple env-provided") {
		t.Fatalf("conflicting stdlib roots: %v", err)
	}
}
