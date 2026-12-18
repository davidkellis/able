package interpreter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/runtime"
)

// mergedFixtureOutput sends a fixture's stdout and stderr, and its print
// lines, to one file in write order, as `2>&1` would. The io module's stdout
// and stderr handles are os.Stdout and os.Stderr, so they are swapped for the
// run; nothing else in the test process writes there meanwhile.
type mergedFixtureOutput struct {
	file           *os.File
	stdout, stderr *os.File
	restored       bool
}

func captureMergedFixtureOutput(t *testing.T, interp *Interpreter, stdout *[]string) *mergedFixtureOutput {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatalf("merged output: %v", err)
	}
	merged := &mergedFixtureOutput{file: file, stdout: os.Stdout, stderr: os.Stderr}
	os.Stdout, os.Stderr = file, file
	interp.GlobalEnvironment().Define("print", runtime.NativeFunctionValue{
		Name:  "print",
		Arity: 1,
		Impl: func(_ *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
			var parts []string
			for _, arg := range args {
				parts = append(parts, interp.fixturePrintText(arg))
			}
			line := strings.Join(parts, " ")
			*stdout = append(*stdout, line)
			_, _ = file.WriteString(line + "\n")
			return runtime.VoidValue{}, nil
		},
	})
	return merged
}

func (m *mergedFixtureOutput) restore() {
	if m.restored {
		return
	}
	m.restored = true
	os.Stdout, os.Stderr = m.stdout, m.stderr
	_ = m.file.Close()
}

// lines ends the capture and returns what was written.
func (m *mergedFixtureOutput) lines(t *testing.T) []string {
	t.Helper()
	name := m.file.Name()
	m.restore()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("merged output: %v", err)
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		return []string{}
	}
	return strings.Split(text, "\n")
}

// mergedOutputMatches reports whether actual is the expected merged output.
// A program expected to exit nonzero may end with the runtime's diagnostic,
// whose text differs between runtimes, after the expected lines.
func mergedOutputMatches(expected, actual []string, exit *int) bool {
	if len(actual) < len(expected) || (len(actual) > len(expected) && (exit == nil || *exit == 0)) {
		return false
	}
	for i := range expected {
		if actual[i] != expected[i] {
			return false
		}
	}
	return true
}
