package graal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestScopedGenericOwnersKeepCoexistingGenerations(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	dir := t.TempDir()
	path := filepath.Join(dir, "same-source.able")
	var jars []string
	for _, start := range []int{10, 100} {
		source := fmt.Sprintf(`counter:i64:=%d_i64
methods Array T{fn inspect(self:Self)->i64{counter+=1_i64;counter}}
%s print(a.inspect())}`, start, scopedArrayProducer)
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
		body, err := compileFile(path)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(dir, fmt.Sprintf("owner-%d.jar", start))
		if err := os.WriteFile(jar, body, 0o600); err != nil {
			t.Fatal(err)
		}
		jars = append(jars, jar)
	}
	checkScopedOwnerPair(t, jars, "11\n101\n12\n102\n")
}

func TestScopedGenericOwnersKeepIdenticalExecutablesIndependent(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	dir := t.TempDir()
	path := filepath.Join(dir, "same-source.able")
	source := `counter:i64:=10_i64
methods Array T{fn inspect(self:Self)->i64{counter+=1_i64;counter}}
` + scopedArrayProducer + ` print(a.inspect())}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "same.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	checkScopedOwnerPair(t, []string{jar, jar}, "11\n11\n12\n12\n")
}

func checkScopedOwnerPair(t *testing.T, jars []string, expected string) {
	t.Helper()
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-d", dir,
		"testdata/ScopedOwnerGenerationsCheck.java")
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("generation oracle compile: %v\n%s", err, out)
	}
	run := exec.CommandContext(ctx, java, "-cp", jars[0]+string(os.PathListSeparator)+dir,
		"ScopedOwnerGenerationsCheck", jars[0], jars[1])
	if out, err := run.CombinedOutput(); err != nil || string(out) != expected {
		t.Fatalf("generation oracle: %v\n%s", err, out)
	}
}

func TestScopedNativeLinkFailuresRemainAbleErrors(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "scoped_native_links.able", "fn main(){}")
	dir, java := t.TempDir(), graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", dir,
		"testdata/ScopedNativeLinkCheck.java")
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("native link oracle compile: %v\n%s", err, out)
	}
	run := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "able.prog.ScopedNativeLinkCheck")
	if out, err := run.CombinedOutput(); err != nil || string(out) != "scoped native linkage checks passed\n" {
		t.Fatalf("native link oracle: %v\n%s", err, out)
	}
}

func TestStaticModuleStorageDoesNotRetainRetiredExecutables(t *testing.T) {
	openJars(t)
	root := t.TempDir()
	var jars []string
	for index := 0; index < 48; index++ {
		dir := filepath.Join(root, fmt.Sprintf("owner_%d", index))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "main.able")
		if err := os.WriteFile(path, []byte("counter:i64:=7_i64\nfn probe()->i64{counter}\nfn main()->void{}\n"), 0600); err != nil {
			t.Fatal(err)
		}
		body, err := compileFile(path)
		if err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(dir, "program.jar")
		if err := os.WriteFile(jar, body, 0600); err != nil {
			t.Fatal(err)
		}
		jars = append(jars, jar)
	}
	java := graalJava(t)
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-d", dir, "testdata/NativeModuleLifetimeCheck.java")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("module lifetime oracle compile: %v\n%s", err, out)
	}
	arguments := append([]string{"-cp", jars[0] + string(os.PathListSeparator) + dir, "NativeModuleLifetimeCheck"}, jars...)
	cmd = exec.CommandContext(ctx, java, arguments...)
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "native module roots released\n" {
		t.Fatalf("module lifetime oracle: %v\n%s", err, out)
	}
}
