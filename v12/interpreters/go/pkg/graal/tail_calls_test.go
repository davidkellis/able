package graal

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// The JIT turns many self tail calls into loops by itself, so the output of
// the fixture does not show a call that the compiler left (spec 7.4.6).
func TestSelfTailCallsAreNotCalls(t *testing.T) {
	jar := filepath.Join(t.TempDir(), "tail_calls.jar")
	if code := Run([]string{"-o", jar, "../../../../fixtures/exec/07_04_06_tail_calls/main.able"}); code != 0 {
		t.Fatalf("compile: %d", code)
	}
	javap := filepath.Join(filepath.Dir(graalJava(t)), "javap")
	dump, err := exec.Command(javap, "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	var calls []string
	method := ""
	for _, line := range regexp.MustCompile(`(?m)^  \S.*?([\w$]+)\(.*\);$|invokestatic .*// Method ([\w$]+):`).FindAllStringSubmatch(string(dump), -1) {
		if line[1] != "" {
			method = line[1]
		} else if line[2] == method {
			calls = append(calls, method)
		}
	}
	if len(calls) != 1 || calls[0] != "sum_up" {
		t.Fatalf("functions that call themselves: %v, want only sum_up", calls)
	}
}
