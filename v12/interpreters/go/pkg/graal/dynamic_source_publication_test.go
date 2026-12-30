package graal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDynamicSourcePackageRetryAndConcurrentPublication(t *testing.T) {
	openJars(t)
	entry := sourcePackageEntry(t, "fn main() {}", map[string]string{})
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "parent.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	compiler := os.Getenv("ABLEGRAAL")
	log := filepath.Join(t.TempDir(), "compiler.log")
	wrapper := filepath.Join(t.TempDir(), "compiler-wrapper")
	script := fmt.Sprintf("#!/usr/bin/env python3\nimport os,sys\nwith open(%q,'a') as log: log.write(('route' if '-dynamic-route' in sys.argv else 'call')+'\\n')\nos.execv(%q,[%q]+sys.argv[1:])\n", log, compiler, compiler)
	if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLEGRAAL", wrapper)
	t.Setenv("ABLE_GRAAL_SERVE", "off") // one process for each compilation, to count them
	java := graalJava(t)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, "testdata/DynamicSourceLoadCheck.java")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("source oracle compile: %v\n%s", err, output)
	}
	cmd = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "DynamicSourceLoadCheck", filepath.Dir(entry))
	if output, err := cmd.CombinedOutput(); err != nil || string(output) != "source package load checks passed\n" {
		t.Fatalf("source oracle: %v\n%s", err, output)
	}
	count, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(count), "route\n"); got != 0 {
		t.Fatalf("routing executions=%d, want none for a source without a package declaration", got)
	}
	if got := strings.Count(string(count), "call\n"); got != 4 {
		t.Fatalf("compiler executions=%d, want two failed loads, one concurrent load, one explicit definition", got)
	}
}
