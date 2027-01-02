package graal

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// openJars makes the programs that a test compiles hold the whole runtime and
// the functions that nothing calls, for code outside the program that uses them.
func openJars(t *testing.T) {
	t.Helper()
	t.Setenv("ABLE_GRAAL_PRUNE", "open")
}

func jarNames(t *testing.T, jar []byte) map[string]bool {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(jar), int64(len(jar)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, file := range archive.File {
		names[file.Name] = true
	}
	return names
}

func runClosedProgram(t *testing.T, source, want string) map[string]bool {
	t.Helper()
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	jar := compileDeadCodeProgram(t, source)
	path := filepath.Join(t.TempDir(), "closed.jar")
	if err := os.WriteFile(path, jar, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != want {
		t.Fatalf("output %q, want %q", got, want)
	}
	return jarNames(t, jar)
}

// Imports that a program does not use leave next to nothing in its jar.
func TestClosedJarHoldsWhatMainReaches(t *testing.T) {
	plain := runClosedProgram(t, "fn main() -> void { print(\"hello\") }\n", "hello\n")
	bundle := runClosedProgram(t, "import able.std\nfn main() -> void { print(\"hello\") }\n", "hello\n")
	if len(plain) > 80 || len(bundle) > len(plain)+30 {
		t.Errorf("%d entries, %d with the bundle", len(plain), len(bundle))
	}
	for name := range bundle {
		if strings.HasPrefix(name, "META-INF/able-jvm-") {
			t.Errorf("a program without run-time code holds %s", name)
		}
	}
}

func TestOpenJarKeepsMetadata(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "strict")
	names := jarNames(t, compileDeadCodeProgram(t, `
fn unused() -> i32 { 1 }
fn main() -> void { print(dyn.def_package("later") match { case _: Error => "failed", case _ => "defined" }) }
`))
	for _, name := range []string{dynamicABIPath, interfaceProofsPath, runtimeABIPath} {
		if !names[name] {
			t.Errorf("a program with run-time code lacks %s", name)
		}
	}
}

// Host code is compiled for the functions that the program calls, and it can
// call functions of the program that nothing else does.
func TestClosedProgramHostCode(t *testing.T) {
	names := runClosedProgram(t, `
prelude java { import java.util.function.LongUnaryOperator; }
extern java fn applied(value: i64) -> i64 {
  LongUnaryOperator twice = v -> Program.host_only(v);
  return twice.applyAsLong(value);
}
extern java fn unused() -> i64 { return java.util.concurrent.ThreadLocalRandom.current().nextLong(); }
fn host_only(value: i64) -> i64 { value * 2 }
fn main() -> void { print(applied(21)) }
`, "42\n")
	hosts := 0
	for name := range names {
		if strings.HasPrefix(name, "able/prog/Host_") {
			hosts++
		}
	}
	if hosts != 1 {
		t.Errorf("%d host classes", hosts)
	}
}

// A host function can be called only by what another host function reaches,
// when their class is compiled already.
func TestClosedProgramLaterHostCode(t *testing.T) {
	runClosedProgram(t, `
extern java fn applied(value: i64) -> i64 { return new Object() { long run() { return Program.host_only(value); } }.run(); }
extern java fn later(value: i64) -> i64 { return value + 1; }
fn host_only(value: i64) -> i64 { later(value) * 2 }
fn main() -> void { print(applied(20)) }
`, "42\n")
}

func TestReachRejectsDamagedClass(t *testing.T) {
	body, err := emitUnitClass()
	if err != nil {
		t.Fatal(err)
	}
	if class, err := readReachClass(body); err != nil || class.name != unitClass {
		t.Fatalf("read %v, %v", class, err)
	}
	for _, damaged := range [][]byte{nil, body[:9], body[:len(body)/2]} {
		if _, err := readReachClass(damaged); err == nil {
			t.Errorf("%d bytes were accepted", len(damaged))
		}
	}
}

// reachOf analyses made-up classes from the method main of the first.
func reachOf(t *testing.T, classes ...*classImage) *reachAnalysis {
	t.Helper()
	files := map[string][]byte{}
	for _, class := range classes {
		class.super = "java/lang/Object"
		files[class.name] = class.bytes()
	}
	r := newReachAnalysis()
	r.load = func(name string) ([]byte, error) { return files[name], nil }
	r.names = func() []string { return sortedKeys(files) }
	r.entry = func(name string) ([]byte, string, bool) {
		if name == "META-INF/list" {
			return []byte("one\table.prog.Listed\n"), "", true
		}
		return nil, name, name == "META-INF/loader"
	}
	r.java = func(name string) bool { return strings.HasPrefix(name, runtimePackage+"Java") }
	r.main()
	r.run()
	if r.err != nil {
		t.Fatal(r.err)
	}
	return r
}

func reachTestMethod(t *testing.T, pool *constPool, access uint16, name, desc string, code func(a *assembler)) methodInfo {
	t.Helper()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	code(a)
	a.retV()
	method, err := a.finish(access, name, desc)
	if err != nil {
		t.Fatal(err)
	}
	return method
}

func TestClassReachRules(t *testing.T) {
	const run = "(Ljava/lang/Object;)V"
	class := func(name string, code func(a *assembler)) *classImage {
		pool := newConstPool()
		return &classImage{name: "able/prog/" + name, access: 0x21, pool: pool, methods: []methodInfo{
			reachTestMethod(t, pool, 0x1, "act", run, code),
			reachTestMethod(t, pool, 0x1, "idle", run, func(*assembler) {}),
			reachTestMethod(t, pool, 0x1, "hashCode", "()I", func(*assembler) {}),
		}}
	}
	program := func(code func(a *assembler)) *classImage {
		pool := newConstPool()
		return &classImage{name: programClass, access: 0x21, pool: pool, methods: []methodInfo{
			reachTestMethod(t, pool, 0x9, "main", "([Ljava/lang/String;)V", code)}}
	}
	nothing := func(*assembler) {}
	reached := func(r *reachAnalysis, class, method string) bool {
		known := r.classes["able/prog/"+class]
		if known == nil {
			return false
		}
		for _, candidate := range known.methods {
			if candidate.name == method {
				return candidate.reached
			}
		}
		t.Fatalf("no method %s", method)
		return false
	}

	r := reachOf(t, program(func(a *assembler) {
		a.newObject("able/prog/Made")
		a.popCat1()
		a.aload(0)
		a.instanceof("able/prog/Tested")
		a.istore(1)
		a.aload(0)
		a.aload(0)
		a.invokeInterface("able/prog/Face", "act", run)
		a.ldcString("META-INF/list")
		a.popCat1()
	}), class("Made", nothing), class("Tested", nothing), class("Listed", nothing), class("Unused", nothing), class("Face", nothing))
	for _, method := range []string{"Made.act", "Made.hashCode", "Listed.act", "Listed.idle"} {
		if owner, name, _ := strings.Cut(method, "."); !reached(r, owner, name) {
			t.Errorf("%s is not reached", method)
		}
	}
	for _, method := range []string{"Made.idle", "Tested.act", "Tested.hashCode"} {
		if owner, name, _ := strings.Cut(method, "."); reached(r, owner, name) {
			t.Errorf("%s is reached", method)
		}
	}
	if r.classes["able/prog/Tested"] == nil || !r.classes["able/prog/Tested"].kept || r.classes["able/prog/Unused"] != nil {
		t.Error("a class that a test names must stay, and one that nothing names must go")
	}

	r = reachOf(t, program(func(a *assembler) {
		a.newObject("able/prog/Made")
		a.popCat1()
		a.newObject("able/prog/JavaMade")
		a.popCat1()
		a.ldcString("idle")
		a.popCat1()
	}), class("Made", nothing), class("JavaMade", nothing))
	if !reached(r, "Made", "idle") || reached(r, "JavaMade", "idle") {
		t.Error("a string of the program must name methods of generated classes only")
	}

	for name, code := range map[string]func(*assembler){
		"metadata of run-time code": func(a *assembler) { a.ldcString("jar:!/META-INF/loader"); a.popCat1() },
		"made-up class name":        func(a *assembler) { a.ldcString("able.prog."); a.popCat1() },
	} {
		if r := reachOf(t, program(code)); r.everything == "" {
			t.Errorf("%s does not reach everything", name)
		}
	}
	r = reachOf(t, program(func(a *assembler) { a.invoke(0xb8, programClass, "absent", "()V", false) }))
	if r.missing["absent"] != "()V" {
		t.Errorf("missing %v", r.missing)
	}
}
