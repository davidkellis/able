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

func TestBinarySwitchFallbackPrefixAndWideTargets(t *testing.T) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtInt})
	a.lconst(777)
	a.iload(0)
	a.tableSwitch([]string{"zero", "one"}, "bad")
	prefix := append([]vinfo(nil), a.stack...)
	a.label("one")
	for n := 0; n < 33000; n++ {
		a.u8(0)
	}
	a.popLong()
	a.iconst(43)
	a.ireturn()
	a.setStack(prefix)
	a.label("zero")
	a.popLong()
	a.iconst(42)
	a.ireturn()
	a.setStack(prefix)
	a.label("bad")
	a.popLong()
	a.iconst(-9)
	a.ireturn()
	choose, err := a.finish(0x0009, "choose", "(I)I")
	if err != nil {
		t.Fatal(err)
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "[Ljava/lang/String;"})
	var expected []string
	for _, value := range []int{-2147483648, -3, -2, -1, 0, 1, 2, 3, 4, 2147483647} {
		a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		a.iconst(value)
		a.invoke(0xb8, programClass, "choose", "(I)I", false)
		a.invoke(0xb6, "java/io/PrintStream", "println", "(I)V", true)
		want := -9
		if value == 0 {
			want = 42
		}
		if value == 1 {
			want = 43
		}
		expected = append(expected, strconv.Itoa(want))
	}
	a.retV()
	main, err := a.finish(0x0009, "main", "([Ljava/lang/String;)V")
	if err != nil {
		t.Fatal(err)
	}
	image := &classImage{name: programClass, super: "java/lang/Object", methods: []methodInfo{choose, main}, pool: pool}
	dir := t.TempDir()
	path := filepath.Join(dir, "able", "prog")
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "Program.class"), image.bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-Xverify:all", "-cp", dir, "able.prog.Program").CombinedOutput()
	if err != nil || string(output) != strings.Join(expected, "\n")+"\n" {
		t.Fatalf("binary switch: %v\n%s", err, output)
	}
}
