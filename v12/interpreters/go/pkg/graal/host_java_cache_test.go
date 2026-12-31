package graal

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var hostJavaRuntime struct {
	once    sync.Once
	classes map[string][]byte
	err     error
}

type hostJavaCacheCheck struct {
	t                                        *testing.T
	ctx                                      context.Context
	java, dir, cache, log, wrapper, compiler string
	script, body                             string
	runtimeClasses                           map[string][]byte
}

// Adapter compiles go through a logging javac wrapper; the runtime classes are
// seeded into an isolated runtime cache so only adapter requests reach javac.
func newHostJavaCacheCheck(t *testing.T) *hostJavaCacheCheck {
	t.Helper()
	javac := findJavac()
	if javac == "" {
		t.Skip("javac is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	c := &hostJavaCacheCheck{t: t, ctx: ctx, java: graalJava(t), dir: t.TempDir(), body: `return "host:" + value;`}
	c.cache, c.log, c.wrapper = filepath.Join(c.dir, "host-java"), filepath.Join(c.dir, "adapter-calls"), filepath.Join(c.dir, "javac")
	t.Setenv("ABLEGRAAL_RUNTIME_CACHE", filepath.Join(c.dir, "runtime"))
	t.Setenv("ABLEGRAAL_HOST_JAVA_CACHE", c.cache)
	hostJavaRuntime.once.Do(func() { hostJavaRuntime.classes, hostJavaRuntime.err = compileDynClasses(false) })
	if hostJavaRuntime.err != nil {
		t.Fatal(hostJavaRuntime.err)
	}
	c.runtimeClasses = hostJavaRuntime.classes
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
	c.script = "#!/bin/sh\nfor arg in \"$@\"; do case \"$arg\" in *able-java-extern*) printf x >> " + quote(c.log) + "; break;; esac; done\nexec " + quote(javac) + " \"$@\"\n"
	c.setWrapper(c.script)
	c.compiler = buildAblegraal(t)
	return c
}

func (c *hostJavaCacheCheck) setWrapper(script string) {
	c.t.Helper()
	if err := os.WriteFile(c.wrapper, []byte(script), 0700); err != nil {
		c.t.Fatal(err)
	}
	c.t.Setenv("ABLEGRAAL_JAVAC", c.wrapper)
	nativeABI, err := nativeOSDigest(c.wrapper)
	if err != nil {
		c.t.Fatal(err)
	}
	path, key, err := runtimeClassesCachePath(c.wrapper, nativeABI)
	if err != nil {
		c.t.Fatal(err)
	}
	if err := writeRuntimeClassesCache(path, key, c.runtimeClasses); err != nil {
		c.t.Fatal(err)
	}
}

func (c *hostJavaCacheCheck) source(value int) string {
	return fmt.Sprintf("extern java fn host_text(value: i64) -> String { %s }\nfn main(){print(host_text(%d))}\n", c.body, value)
}

// Adapter owners are named after the source file, so every compile reuses one
// entry path, as a dynamic request reuses its stdlib sources.
func (c *hostJavaCacheCheck) start(value int, jar string) (*exec.Cmd, *bytes.Buffer) {
	c.t.Helper()
	entry := filepath.Join(c.dir, "program.able")
	if err := os.WriteFile(entry, []byte(c.source(value)), 0600); err != nil {
		c.t.Fatal(err)
	}
	cmd := exec.CommandContext(c.ctx, c.compiler, "-o", jar, entry)
	output := &bytes.Buffer{}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Start(); err != nil {
		c.t.Fatal(err)
	}
	return cmd, output
}

func (c *hostJavaCacheCheck) check(jar string, value int) {
	c.t.Helper()
	cmd := exec.CommandContext(c.ctx, c.java, "-jar", jar)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil || stderr.Len() != 0 {
		c.t.Fatalf("cached adapter execution: %v\n%s", err, stderr.String())
	}
	if want := fmt.Sprintf("host:%d\n", value); stdout.String() != want {
		c.t.Fatalf("cached adapter changed program: %q, want %q", stdout.String(), want)
	}
}

func (c *hostJavaCacheCheck) compile(value int) {
	c.t.Helper()
	jar := filepath.Join(c.t.TempDir(), "program.jar")
	cmd, output := c.start(value, jar)
	if err := cmd.Wait(); err != nil {
		c.t.Fatalf("compile: %v\n%s", err, output)
	}
	c.check(jar, value)
}

func (c *hostJavaCacheCheck) calls() int {
	c.t.Helper()
	calls, err := os.ReadFile(c.log)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		c.t.Fatal(err)
	}
	return len(calls)
}

func (c *hostJavaCacheCheck) count(want int) {
	c.t.Helper()
	if got := c.calls(); got != want {
		c.t.Fatalf("adapter compiler requests %d, want %d", got, want)
	}
}

func TestHostJavaCacheAcrossProcesses(t *testing.T) {
	c := newHostJavaCacheCheck(t)
	c.compile(42)
	c.count(1)
	c.compile(43)
	c.count(1)
}

func TestHostJavaCacheRepairsCorruption(t *testing.T) {
	c := newHostJavaCacheCheck(t)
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
	c.compile(45)
	c.count(2)
}

func TestHostJavaCacheCompilerIdentity(t *testing.T) {
	c := newHostJavaCacheCheck(t)
	c.compile(42)
	c.count(1)
	c.setWrapper(c.script + "# changed compiler identity\n")
	c.compile(46)
	c.count(2)
}

func TestHostJavaCacheSourceIdentity(t *testing.T) {
	c := newHostJavaCacheCheck(t)
	c.compile(42)
	c.count(1)
	c.body = `return "host:" + Long.toString(value);`
	c.compile(47)
	c.count(2)
}

func TestHostJavaCacheFailureFallback(t *testing.T) {
	c := newHostJavaCacheCheck(t)
	blocked := filepath.Join(c.dir, "not-a-directory")
	if err := os.WriteFile(blocked, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLEGRAAL_HOST_JAVA_CACHE", blocked)
	c.compile(48)
	c.count(1)
}

func TestHostJavaCacheConcurrentPublication(t *testing.T) {
	c := newHostJavaCacheCheck(t)
	var commands []*exec.Cmd
	var outputs []*bytes.Buffer
	var jars []string
	for i := 0; i < 2; i++ {
		jar := filepath.Join(t.TempDir(), "program.jar")
		cmd, output := c.start(49, jar)
		commands = append(commands, cmd)
		outputs = append(outputs, output)
		jars = append(jars, jar)
	}
	for i, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Fatalf("concurrent compile: %v\n%s", err, outputs[i].String())
		}
		c.check(jars[i], 49)
	}
	calls := c.calls()
	if calls < 1 || calls > 2 {
		t.Fatalf("unexpected concurrent adapter compiles %d", calls)
	}
	c.compile(51)
	c.count(calls)
}
