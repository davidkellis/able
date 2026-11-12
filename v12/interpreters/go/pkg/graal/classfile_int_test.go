package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestJVMIntegerConstantWidths(t *testing.T) {
	values := []int{-2147483648, -32769, -32768, -129, -128, 127, 128, 32767, 32768, 2147483647}
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "[Ljava/lang/String;"})
	var expected []string
	for _, value := range values {
		a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		a.iconst(value)
		a.invoke(0xb6, "java/io/PrintStream", "println", "(I)V", true)
		expected = append(expected, strconv.Itoa(value))
	}
	a.retV()
	main, err := a.finish(0x0009, "main", "([Ljava/lang/String;)V")
	if err != nil {
		t.Fatal(err)
	}
	image := &classImage{name: programClass, super: "java/lang/Object", methods: []methodInfo{main}, pool: pool}
	dir := t.TempDir()
	path := filepath.Join(dir, "able", "prog")
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "Program.class"), image.bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-cp", dir, "able.prog.Program").CombinedOutput()
	if want := strings.Join(expected, "\n") + "\n"; err != nil || string(output) != want {
		t.Fatalf("JVM int constants: %v\n%s; want %s", err, output, want)
	}
}
