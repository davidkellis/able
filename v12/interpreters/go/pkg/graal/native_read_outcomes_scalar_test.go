package graal

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestNativeReadOutcomeScalarValuesAndWrites(t *testing.T) {
	source := `
fn prefix(n:i64)->i64 {xs:Array i64:=[10,12,14,16];100_i64+(xs[n] or {-1_i64})}
fn mutable(n:i64)->i64 {
  xs:Array i64:=[10,20,30]
  written := (xs[n]=77_i64)
  print(written or {-1_i64})
  (xs[99]=5_i64) or {}
  print(xs[0] or {-1_i64})
  (xs[99] or {-2_i64})+(xs[n] or {-3_i64})
}
fn mark(n:i64)->i64 {print(n);n}
fn order(n:i64)->!i64 {xs:Array i64:=[10,20];xs[mark(n)]=mark(77)}
fn float32(n:i64)->bool {xs:Array f32:=[1.25_f32,2.5_f32,3.75_f32];10.0_f32+(xs[n] or {-0.5_f32})==12.5_f32}
fn float64(n:i64)->bool {xs:Array f64:=[1.25_f64,2.5_f64,3.75_f64];10.0_f64+(xs[n] or {-0.5_f64})==9.5_f64}
fn main(){
  print(prefix(2));print(prefix(-1));print(prefix(4294967296_i64))
  print(mutable(1));print(mutable(-1));print(mutable(4294967296_i64))
  print(order(0) or {-1_i64});print(order(9) or {-1_i64})
  print(float32(1));print(float32(9));print(float64(9));print(float64(1))
}`
	want := "114\n99\n99\n77\n10\n75\n-1\n10\n-5\n-1\n10\n-5\n77\n0\n77\n77\n9\n-1\ntrue\nfalse\ntrue\nfalse\n"
	jar := compileJar(t, "scalar_outcome_values.able", source)
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("scalar outcome values %q, want %q", got, want)
	}
	assertNativeOutcomeStorage(t, jar, false, false)
}

func TestNativeReadOutcomeScalarSwitch(t *testing.T) {
	var elements []string
	var want strings.Builder
	for n := 0; n < 32; n++ {
		elements = append(elements, strconv.Itoa(n*n+3))
		want.WriteString(strconv.Itoa(1000+n*n+3) + "\n")
	}
	source := "fn pick(n:i64)->i64 {xs:Array i64:=[" + strings.Join(elements, ",") + `];1000_i64+(xs[n] or {-1_i64})}
fn main(){for n in 0...32 {print(pick(n))};print(pick(-1));print(pick(32));print(pick(4294967296_i64))}`
	want.WriteString("999\n999\n999\n")
	jar := compileJar(t, "scalar_outcome_switch.able", source)
	if got := runJar(t, graalJava(t), jar); got != want.String() {
		t.Fatalf("scalar outcome switch %q, want %q", got, want.String())
	}
	assertNativeOutcomeStorage(t, jar, true, false)
}

func TestNativeReadOutcomePackedBooleans(t *testing.T) {
	var elements []string
	var want strings.Builder
	for n := 0; n < 64; n++ {
		elements = append(elements, strconv.FormatBool(n%3 == 0))
		want.WriteString("false\nfalse\n")
	}
	source := "fn pick(n:i64)->!bool {xs:=[" + strings.Join(elements, ",") + `]
  result := (xs[n]=false)
  print(result or {true})
  (xs[999]=true) or {}
  xs[n]
}
fn main(){for n in 0...64 {print(pick(n) or {true})};print(pick(-1) or {true});print(pick(64) or {true});print(pick(4294967296_i64) or {true})}`
	want.WriteString(strings.Repeat("true\n", 6))
	jar := compileJar(t, "scalar_outcome_packed.able", source)
	if got := runJar(t, graalJava(t), jar); got != want.String() {
		t.Fatalf("packed boolean outcomes %q, want %q", got, want.String())
	}
	assertNativeOutcomeStorage(t, jar, false, true)
}

func TestNativeReadOutcomeScalarReferences(t *testing.T) {
	source := `struct Item {value:i64}
fn reference(n:i64)->i64 {
  item := Item {value:3_i64}
  xs := [item,Item {value:5_i64}]
  xs[1]=item
  selected := xs[n] or {return -1_i64}
  selected.value=7_i64
  item.value
}
fn word(n:i64)->String {xs:=["red","é","blue"];xs[1]="green";(xs[99]="bad") or {};xs[n] or {"missing"}}
fn main(){print(reference(1));print(reference(9));print(word(1));print(word(9))}`
	jar := compileJar(t, "scalar_outcome_references.able", source)
	if got := runJar(t, graalJava(t), jar); got != "7\n-1\ngreen\nmissing\n" {
		t.Fatalf("scalar reference outcomes %q", got)
	}
	assertNativeOutcomeStorage(t, jar, false, false)
}

func assertNativeOutcomeStorage(t *testing.T, jar string, switches, packed bool) {
	t.Helper()
	java := graalJava(t)
	dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatalf("javap: %v\n%s", err, dump)
	}
	body := string(dump)
	if strings.Contains(body, "class able/prog/Array_") {
		t.Fatalf("local array storage survived outcome lowering:\n%s", body)
	}
	if switches && !strings.Contains(body, "tableswitch") {
		t.Fatal("ordinary outcome read did not retain its scalar tableswitch")
	}
	if packed && !strings.Contains(body, "lshl") {
		t.Fatal("ordinary outcome write did not retain packed boolean storage")
	}
}
