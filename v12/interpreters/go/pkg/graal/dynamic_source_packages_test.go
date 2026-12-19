package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func sourcePackageEntry(t *testing.T, main string, files map[string]string) string {
	t.Helper()
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	root := t.TempDir()
	files["package.yml"] = "name: sourced\n"
	files["main.able"] = "package main\n" + main
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "main.able")
}

func TestDynamicSourcePackageUsesWholeCanonicalPackage(t *testing.T) {
	entry := sourcePackageEntry(t, `
dynimport sourced.api.{bump,hidden}
fn main() {
 print(bump("one"))
 p:=dyn.package("sourced.api")!
 print(bump("two"))
 print(hidden() rescue {case _:Error=>"private"})
 p.def("fn bump(text:String)->String {text+suffix()+@ redefined@}")!
 print(bump("three"))
}`, map[string]string{
		"api.able":       "package api\nimport sourced.helper.{suffix}\ncount:i64:=extra()+3_i64\nfn bump(text:String)->String {count=count+1; text+suffix()+@ ${count}@}\nprivate fn hidden()->String {@secret@}",
		"api_extra.able": "package api\nfn extra()->i64 {7}",
		"helper.able":    "package helper\nfn suffix()->String {\"!\"}",
	})
	// @ keeps Able interpolation delimiters legible inside Go raw strings.
	for _, name := range []string{"main.able", "api.able"} {
		p := filepath.Join(filepath.Dir(entry), name)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for i := range b {
			if b[i] == '@' {
				b[i] = '`'
			}
		}
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, entry, "one! 11\ntwo! 12\nprivate\nthree! redefined\n")
}

func TestDynamicSourcePackageLookupBeforeCall(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main() {
 p:=dyn.package("sourced.api")!
 dynimport sourced.api.{answer}
 print(answer())
 p.def("fn answer()->i64 {43}")!
 print(answer())
}`, map[string]string{"api.able": "package api\nfn answer()->i64 {42}"})
	runImplementationEntry(t, entry, "42\n43\n")
}

func TestDynamicSourcePackageCanAppearAfterCompilation(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport sourced.api.{answer}
fn main() {print(answer())}`, map[string]string{})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "program.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(entry), "api.able"), []byte("package api\nfn answer()->i64 {42}"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "42\n" {
		t.Fatal(got)
	}
}

func TestExplicitDynamicDefinitionPrecedesDiskSource(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport sourced.api.{answer}
fn main() {
 p:=dyn.def_package("sourced.api")!
 p.def("fn answer()->i64 {99}")!
 print(answer())
}`, map[string]string{"api.able": "package api\nfn broken("})
	runImplementationEntry(t, entry, "99\n")
}

func TestDynamicSourcePackageKeepsEntryContextThroughGeneratedCode(t *testing.T) {
	entry := sourcePackageEntry(t, `fn main() {
 p:=dyn.def_package("generated.bridge")!
 p.def("dynimport sourced.api.{answer}\nfn invoke()->i64 {answer()}")!
 dynimport generated.bridge.{invoke}
 print(invoke())
 print(dyn.eval("dynimport sourced.api.{answer}\nanswer()")!)
}`, map[string]string{"api.able": "package api\nfn answer()->i64 {42}"})
	runImplementationEntry(t, entry, "42\n42\n")
}

func TestDynamicSourcePackageUsesRuntimeModuleRoots(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport runtime_added.api.{answer}
fn main() {print(answer())}`, map[string]string{})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "program.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for name, text := range map[string]string{"package.yml": "name: runtime_added\n", "api.able": "package api\nfn answer()->String {\"runtime root\"}"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Clearing the stdlib override must not bootstrap a second stdlib in
	// the caller's cache. Supply the resolver fixture only at run time.
	_, stdlib, _ := resolverPackage(t)
	t.Setenv("ABLE_MODULE_PATHS", root+string(os.PathListSeparator)+filepath.Join(stdlib, "src"))
	t.Setenv("ABLE_STDLIB_ROOT", "")
	if got := runJar(t, graalJava(t), jar); got != "runtime root\n" {
		t.Fatal(got)
	}
}

func TestDynamicSourceMissingNamespaceStatusIsDistinctFromMissingDependency(t *testing.T) {
	entry := sourcePackageEntry(t, "fn main() {}", map[string]string{})
	jar := filepath.Join(t.TempDir(), "package.jar")
	if code := Run([]string{"-dynamic-package", "sourced.absent", "-o", jar, entry}); code != 3 {
		t.Fatalf("absent package status=%d", code)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(entry), "api.able"), []byte("package api\nimport sourced.absent\nfn answer()->i64 {42}"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"-dynamic-package", "sourced.api", "-o", jar, entry}); code != 1 {
		t.Fatalf("missing dependency status=%d", code)
	}
}
