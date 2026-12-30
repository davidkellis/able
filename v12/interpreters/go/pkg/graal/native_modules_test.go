package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStaticDependencyStateSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/13_59_static_dependency_state/main.able", "setup\n8\n1\n52\n10\n3\n")
}

func staticDependencyFixture(t *testing.T, replacement string) string {
	t.Helper()
	base := "../../../../fixtures/exec/13_59_static_dependency_state"
	files := map[string]string{}
	for _, name := range []string{"defs.able", "api.able", "main.able"} {
		body, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(body)
	}
	files["defs.able"] = replacement
	main := strings.TrimPrefix(files["main.able"], "package main\n")
	delete(files, "main.able")
	return sourcePackageEntry(t, main, files)
}

func TestStaticDependencyArrayIdentityAcrossDynamicExtension(t *testing.T) {
	entry := staticDependencyFixture(t, `package defs
count:= [do {print("setup");0_i64}]
private fn advance()->i64 {count[0]+=1_i64;count[0] or{e=>raise e}}
fn observed()->i64 {count[0] or{e=>raise e}}
interface Lens {fn raw(self:Self)->i64;fn read(self:Self)->i64 {advance()+self.raw()}}
`)
	runImplementationEntry(t, entry, "setup\n8\n1\n52\n10\n3\n")
}

func TestStaticDependencyNominalIdentityAcrossDynamicExtension(t *testing.T) {
	entry := staticDependencyFixture(t, `package defs
struct Counter {value:i64}
count:= Counter {value:do {print("setup");0_i64}}
private fn advance()->i64 {count.value+=1_i64;count.value}
fn observed()->i64 {count.value}
interface Lens {fn raw(self:Self)->i64;fn read(self:Self)->i64 {advance()+self.raw()}}
`)
	runImplementationEntry(t, entry, "setup\n8\n1\n52\n10\n3\n")
}

func TestStaticDependencyGenericDefaultKeepsOriginalState(t *testing.T) {
	entry := staticDependencyFixture(t, `package defs
count:i64:=do {print("setup");0_i64}
private fn advance()->i64 {count+=1_i64;count}
fn observed()->i64 {count}
interface Lens {fn raw(self:Self)->i64;fn read<U>(self:Self,tag:U)->i64 {advance()+self.raw()}}
`)
	p := filepath.Join(filepath.Dir(entry), "main.able")
	body, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(body), "first.read()", "first.read(false)")
	text = strings.ReplaceAll(text, "second.read()", "second.read(1_i64)")
	if err := os.WriteFile(p, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "setup\n8\n1\n52\n10\n3\n")
}

func TestStaticModuleNativeCapabilityConcurrencyAndRetry(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	jar := compileJar(t, "native_modules.able", "fn main(){}")
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/NativeModulesCheck.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("native module oracle compile: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "able.prog.NativeModulesCheck")
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "native module checks passed\n" {
		t.Fatalf("native module oracle: %v\n%s", err, output)
	}
}

func TestStaticDependencyCommentsAndFilesDoNotForkLoadedState(t *testing.T) {
	base := "../../../../fixtures/exec/13_59_static_dependency_state"
	body, err := os.ReadFile(filepath.Join(base, "defs.able"))
	if err != nil {
		t.Fatal(err)
	}
	entry := staticDependencyFixture(t, string(body))
	compiled, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "original.jar")
	if err := os.WriteFile(jar, compiled, 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(entry), "defs.able")
	body = append(body, []byte("\n## Comment added after the executable was compiled.\n")...)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(entry), "defs_extra.able"), []byte("package defs\n## Another file with no new declarations.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "setup\n8\n1\n52\n10\n3\n" {
		t.Fatalf("static package state forked after a source-only edit: %q", got)
	}
}

func TestStaticModuleProfiledLoopEffectsFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/08_21_profiled_loop_effects/main.able", "200\n21\n27\n202\n0\n200\n600\n0\n")
}

func TestStaticModuleProfiledScopedBodyKeepsOriginalOwner(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `counter:i64:=0_i64
fn inspect<T>(value:T)->i64 {counter+=1_i64;i:=0_i64;while i<2_i64 {i+=1_i64};counter}
fn main(){value:=dyn.eval("7_i64")or{e=>raise e};for _ in 0...200 {value.inspect()};print(counter)}`
	body, err := compileSource("profiled_scope.able", []byte(source), true)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "profiled.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "200\n" {
		t.Fatalf("profiled scoped owner: %q", got)
	}
}
