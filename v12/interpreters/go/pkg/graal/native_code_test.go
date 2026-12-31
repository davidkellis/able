package graal

import (
	"os"
	"strings"
	"testing"
)

// What only native executables get computes the same, here on the JVM.
func TestNativeCode(t *testing.T) {
	source, err := os.ReadFile("testdata/native_code/main.able")
	if err != nil {
		t.Fatal(err)
	}
	jar, err := compileNative(t, string(source))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimLeft(`
true false true false false
b none none
127
overflow
overflow
overflow
overflow
-2147483648
overflow
overflow
overflow
18446744073709551614
overflow
4294967295
overflow
18446744069414584320
44 4294967295 44
`, "\n")
	if got := runJarBytes(t, jar); got != want {
		t.Errorf("printed\n%swant\n%s", got, want)
	}
}

// Only a program that can start a task asks in its loops whether others wait.
func TestNativePolls(t *testing.T) {
	count := "  i := 0\n  while i < 1000 { i = i + 1 }\n  print(i)\n"
	for name, test := range map[string]struct {
		source string
		polls  bool
	}{
		"no tasks": {"fn main() {\n" + count + "}\n", false},
		"a task":   {"fn main() {\n  k := 0\n  work := spawn { while k < 2000 { k = k + 1 }\n k }\n" + count + "  print(work.value())\n}\n", true},
	} {
		t.Run(name, func(t *testing.T) {
			jar, err := compileNative(t, test.source)
			if err != nil {
				t.Fatal(err)
			}
			reads := strings.Contains(jarEntry(t, jar, nativeTasksClass+".class"), "started")
			if reads != test.polls {
				t.Errorf("asks for tasks: %v", reads)
			}
		})
	}
}
