package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestJVMWideLocalCarriers(t *testing.T) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "[Ljava/lang/String;"})
	output := func() { a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;") }
	print := func(desc string) { a.invoke(0xb6, "java/io/PrintStream", "println", "("+desc+")V", true) }
	for _, slot := range []int{255, 256, 65534} {
		a.iconst(slot)
		a.istore(slot)
		output()
		a.iload(slot)
		print("I")
	}
	a.lconst(9007199254740993)
	a.lstore(65533)
	output()
	a.lload(65533)
	print("J")
	for _, row := range []struct {
		typ   vinfo
		slot  int
		value float64
		desc  string
	}{
		{vinfo{kind: vtFloat}, 256, 1.25, "F"},
		{vinfo{kind: vtDouble}, 65533, -2.5, "D"},
	} {
		a.floatConst(row.value, row.typ)
		a.floatStore(row.slot, row.typ)
		output()
		a.floatLoad(row.slot, row.typ)
		print(row.desc)
	}
	a.ldcString("wide reference")
	a.astore(256, "java/lang/String")
	output()
	a.aload(256)
	print("Ljava/lang/String;")
	a.aconstNull()
	a.astoreNull(65534)
	// aload deliberately requires a known object type, as on the ordinary
	// nullable-local path after the frame has recorded its declared carrier.
	a.noteLocal(65534, vinfo{kind: vtObject, class: "java/lang/String"})
	output()
	a.aload(65534)
	print("Ljava/lang/String;")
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
	got, err := exec.CommandContext(ctx, graalJava(t), "-Xverify:all", "-cp", dir, "able.prog.Program").CombinedOutput()
	want := "255\n256\n65534\n9007199254740993\n1.25\n-2.5\nwide reference\nnull\n"
	if err != nil || string(got) != want {
		t.Fatalf("wide locals: %v\n%s; want %s", err, got, want)
	}
}

func TestLargeAbleLocals(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := "fn run(){"
	for i := 0; i < 140; i++ {
		source += "v" + strconv.Itoa(i) + ":=" + strconv.Itoa(i) + "_i64;"
	}
	source += `flag:=true;single:=1.25_f32;double:=-2.5_f64;text:="wide";
 if flag {print(v0+v139);print(single);print(double);print(text)};return}`
	for _, dynamic := range []bool{false, true} {
		t.Run(strconv.FormatBool(dynamic), func(t *testing.T) {
			program := source + "\nfn main(){run()}"
			if dynamic {
				program = "fn main(){p:=dyn.def_package(\"wide.locals\")!;p.def(" + strconv.Quote(source) + ")!;dynimport wide.locals.{run};run()}"
			}
			if got := runJar(t, graalJava(t), compileJar(t, "wide_locals.able", program)); got != "139\n1.25\n-2.5\nwide\n" {
				t.Fatalf("large Able locals: %q", got)
			}
		})
	}
}
