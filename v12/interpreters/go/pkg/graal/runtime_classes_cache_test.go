package graal

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type runtimeCacheCheck struct {
	t                                                *testing.T
	ctx                                              context.Context
	java, dir, cache, log, wrapper, compiler, script string
}

func newRuntimeCacheCheck(t *testing.T) *runtimeCacheCheck {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	t.Cleanup(cancel)
	c := &runtimeCacheCheck{t: t, ctx: ctx, java: graalJava(t), dir: t.TempDir()}
	// Exercise real cache files and compiler processes with verified runtime
	// classfiles as the compiler output. Rebuilding the whole Java runtime twice
	// obscures cache-protocol failures and exceeds the per-test time budget.
	classes, err := compileDynClasses(false)
	if err != nil {
		t.Fatal(err)
	}
	seed := filepath.Join(c.dir, "compiler-output")
	for name, body := range classes {
		path := filepath.Join(seed, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	c.cache, c.log, c.wrapper = filepath.Join(c.dir, "cache"), filepath.Join(c.dir, "javac-calls"), filepath.Join(c.dir, "javac")
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
	c.script = "#!/bin/sh\nif [ \"$1\" = -version ]; then exec " + quote(filepath.Join(filepath.Dir(c.java), "javac")) + " \"$@\"; fi\n" +
		"printf x >> " + quote(c.log) + "\nwhile [ \"$#\" -gt 0 ]; do if [ \"$1\" = -d ]; then shift; mkdir -p \"$1\"; exec cp -R " +
		quote(seed+"/.") + " \"$1\"; fi; shift; done\nexit 2\n"
	if err := os.WriteFile(c.wrapper, []byte(c.script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLEGRAAL_JAVAC", c.wrapper)
	t.Setenv("ABLEGRAAL_RUNTIME_CACHE", c.cache)
	c.compiler = buildAblegraal(t)
	return c
}

func (c *runtimeCacheCheck) run(jar string) string {
	c.t.Helper()
	cmd := exec.CommandContext(c.ctx, c.java, "-jar", jar)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil || stderr.Len() != 0 {
		c.t.Fatalf("cached runtime execution: %v\n%s", err, stderr.String())
	}
	return stdout.String()
}

func (c *runtimeCacheCheck) compile(value int) {
	c.t.Helper()
	entry := filepath.Join(c.dir, "program.able")
	if err := os.WriteFile(entry, []byte(fmt.Sprintf("fn main(){print(%d)}", value)), 0600); err != nil {
		c.t.Fatal(err)
	}
	jar := filepath.Join(c.dir, "program.jar")
	if output, err := exec.CommandContext(c.ctx, c.compiler, "-o", jar, entry).CombinedOutput(); err != nil {
		c.t.Fatalf("compile: %v\n%s", err, output)
	}
	if got := c.run(jar); got != fmt.Sprintf("%d\n", value) {
		c.t.Fatalf("cached runtime changed program: %q", got)
	}
}

func (c *runtimeCacheCheck) calls() int {
	c.t.Helper()
	calls, err := os.ReadFile(c.log)
	if err != nil {
		c.t.Fatal(err)
	}
	return len(calls)
}

func (c *runtimeCacheCheck) count(want int) {
	c.t.Helper()
	if got := c.calls(); got != want {
		c.t.Fatalf("runtime compiler requests %d, want %d", got, want)
	}
}

func TestRuntimeClassesCacheAcrossProcesses(t *testing.T) {
	c := newRuntimeCacheCheck(t)
	c.compile(42)
	c.count(1)
	c.compile(43)
	c.count(1)
}

func TestRuntimeClassesCacheRepairsCorruption(t *testing.T) {
	c := newRuntimeCacheCheck(t)
	c.compile(42)
	c.count(1)
	files, err := filepath.Glob(filepath.Join(c.cache, "*.jar"))
	if err != nil || len(files) != 1 {
		t.Fatalf("cache files %v: %v", files, err)
	}
	if err := os.WriteFile(files[0], []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	c.compile(44)
	c.count(2)
}

func TestRuntimeClassesCacheCompilerIdentity(t *testing.T) {
	c := newRuntimeCacheCheck(t)
	c.compile(42)
	c.count(1)
	if err := os.WriteFile(c.wrapper, []byte(c.script+"# changed compiler identity\n"), 0700); err != nil {
		t.Fatal(err)
	}
	c.compile(45)
	c.count(2)
}

func TestRuntimeClassesCacheFailureFallback(t *testing.T) {
	c := newRuntimeCacheCheck(t)
	blocked := filepath.Join(c.dir, "not-a-directory")
	if err := os.WriteFile(blocked, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLEGRAAL_RUNTIME_CACHE", blocked)
	c.compile(46)
	c.count(1)
}

func TestRuntimeClassesCacheConcurrentPublication(t *testing.T) {
	c := newRuntimeCacheCheck(t)
	t.Setenv("ABLEGRAAL_RUNTIME_CACHE", filepath.Join(c.dir, "concurrent-cache"))
	var commands []*exec.Cmd
	var outputs []*bytes.Buffer
	var jars []string
	for i := 0; i < 2; i++ {
		dir := t.TempDir()
		entry := filepath.Join(dir, "program.able")
		if err := os.WriteFile(entry, []byte(fmt.Sprintf("fn main(){print(%d)}", 47+i)), 0600); err != nil {
			t.Fatal(err)
		}
		jar := filepath.Join(dir, "program.jar")
		cmd := exec.CommandContext(c.ctx, c.compiler, "-o", jar, entry)
		output := &bytes.Buffer{}
		cmd.Stdout, cmd.Stderr = output, output
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, cmd)
		outputs = append(outputs, output)
		jars = append(jars, jar)
	}
	for i, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("concurrent compile: %v\n%s", err, outputs[i].String())
		}
		if got := c.run(jars[i]); got != fmt.Sprintf("%d\n", 47+i) {
			t.Fatalf("concurrent cache changed program: %q", got)
		}
	}
	calls := c.calls()
	if calls < 1 || calls > 2 {
		t.Fatalf("unexpected concurrent javac calls %d", calls)
	}
	c.compile(49)
	c.count(calls)
}
