package graal

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const scalarArraySource = `
struct Item { value: i64 }
fn event(n: i64) -> i64 { print(n); n }
fn indexed(n: i64) -> i64 {
  xs := [n, n + 1, n + 2, n + 3]
  xs[n % 4] = (xs[0] or {err=>raise err}) + (xs[3] or {err=>raise err})
  xs[1] = (xs[2] or {err=>raise err}) + (xs[n % 4] or {err=>raise err})
  100 + (xs[1] or {err=>raise err})
}
fn flags(n: i64) -> bool {
  xs := [true, false, true, false, true]
  xs[1] = (xs[0] or {err=>raise err});
  (xs[n % 5] or {err=>raise err})
}
fn word(n: i64) -> String {
  xs := ["red", "blue", "é", "green", ""]
  xs[1] = (xs[0] or {err=>raise err});
  (xs[n % 5] or {err=>raise err})
}
fn reference() -> i64 {
  item := Item { value: 3 }
  xs := [item, Item { value: 5 }]
  xs[1] = (xs[0] or {err=>raise err});
  (xs[0] or {err=>raise err}).value = 7;
  (xs[1] or {err=>raise err}).value
}
fn nested() -> i64 {
  inner := [1, 2]
  xs := [inner, [3, 4]];
  (xs[0] or {err=>raise err})[0] = 5;
  (inner[0] or {err=>raise err}) + ((xs[1] or {err=>raise err})[1] or {err=>raise err})
}
fn metadata() -> i64 {
  xs: Array i64 := [event(11), event(12), event(13)]
  if xs.is_empty() { 0 } else { (xs.size() as i64) + (xs.len() as i64) + (xs.capacity() as i64) }
}
fn order() -> i64 {
  xs := [event(1), event(2), event(3)]
  xs[event(1)] = (xs[event(0)] or {err=>raise err}) + event(5);
  (xs[1] or {err=>raise err})
}
fn main() {
  print(indexed(6))
  print(flags(1))
  print(word(2))
  print(reference())
  print(nested())
  print(metadata())
  print(order())
}
`

const scalarArrayBoundsSource = `
fn event(n: i64) -> i64 { print(n); n }
fn read(n: i64) -> i64 {
  xs: Array i64 := [10, 20, 30];
  (xs[n] or {err=>raise err})
}
fn write() -> i64 {
  xs: Array i64 := [10, 20, 30];
  ((xs[event(8)] = event(99)) or {err=>raise err})
  0
}
fn main() {
  read(-1) rescue { case e: IndexError => { print(e.index); print(e.length); 0 } }
  read(3) rescue { case e: IndexError => { print(e.index); print(e.length); 0 } }
  read(9223372036854775807_i64) rescue { case e: IndexError => { print(e.index); print(e.length); 0 } }
  write() rescue { case e: IndexError => { print(e.index); print(e.length); 0 } }
}
`

const scalarArrayEscapeSource = `
fn change(xs: Array i64) -> i64 { xs[0] = 17; (xs[0] or {err=>raise err}) }
fn make(n: i64) -> Array i64 { xs := [n, n + 1, n + 2]; xs }
fn alias(n: i64) -> i64 { xs := [n, n + 1, n + 2]; other := xs; other[0] = 7; (xs[0] or {err=>raise err}) }
fn argument(n: i64) -> i64 { xs := [n, n + 1, n + 2]; change(xs); (xs[0] or {err=>raise err}) }
fn resize(n: i64) -> i64 { xs := [n, n + 1, n + 2]; xs.push(4); (xs[3] or {err=>raise err}) }
fn replace(n: i64) -> i64 { xs := [n, n + 1, n + 2]; xs = [n + 3, n + 4]; (xs[0] or {err=>raise err}) }
fn capture(n: i64) -> i64 {
  xs := [n, n + 1, n + 2]
  read := fn() -> i64 { (xs[0] or {err=>raise err}) }
  xs[0] = 8
  read()
}
fn one() -> i64 { 1 }
fn main() {
  print(make(one())[0])
  print(alias(one()))
  print(argument(one()))
  print(resize(one()))
  print(replace(one()))
  print(capture(one()))
}
`

func TestScalarArraySemantics(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"values", scalarArraySource, "130\ntrue\né\n7\n9\n11\n12\n13\n9\n1\n2\n3\n0\n5\n1\n6\n"},
		{"bounds", scalarArrayBoundsSource, "-1\n3\n3\n3\n9223372036854775807\n3\n99\n8\n8\n3\n"},
		{"escape", scalarArrayEscapeSource, "1\n7\n17\n4\n4\n8\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, test.name+".able", test.source)
			if got := runJar(t, graalJava(t), jar); got != test.want {
				t.Fatalf("output %q, expected %q", got, test.want)
			}
		})
	}
}

// Bounds errors and reference/boolean cases above use spec-based outputs;
// the Go backend currently requires an interpreter bridge for those programs.
const scalarArrayParitySource = `
fn pick(n: i64) -> i64 {
  xs := [n, n + 1, n + 2, n + 3];
  (xs[n % 4] or {err=>raise err})
}
fn six() -> i64 { 6 }
fn main() { print(pick(six())) }

`

func TestScalarArrayMatchesInterpreter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping interpreter parity in short mode")
	}
	for _, test := range []struct{ name, source string }{
		{"numeric", scalarArrayParitySource}, {"escape", scalarArrayEscapeSource},
	} {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, test.name+".able", test.source)
			got := runJar(t, graalJava(t), jar)
			if want := runReferenceInterpreter(t, test.source); got != want {
				t.Fatalf("Graal %q, interpreter %q", got, want)
			}
		})
	}
}

func TestScalarArraySwitchAllIndexes(t *testing.T) {
	source := `
fn add(x: i64, y: i64) -> i64 { x + y }
fn pick(n: i64) -> i64 {
  xs: Array i64 := [0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,18]
  xs[n] = n + 100
  add(1000, (xs[(n + 1) % 17] or {err=>raise err})) + (xs[n] or {err=>raise err})
}

fn main() { for n in 0...17 { print(pick(n)) } }
`
	var want strings.Builder
	for n := 0; n < 17; n++ {
		next := (n + 1) % 17
		if next == 16 {
			next = 18
		}
		want.WriteString(strconv.Itoa(1100 + n + next))
		want.WriteByte('\n')
	}
	jar := compileJar(t, "array_switch.able", source)
	java := graalJava(t)
	if got := runJar(t, java, jar); got != want.String() {
		t.Fatalf("all-index switch output %q, want %q", got, want.String())
	}
	body, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "tableswitch") {
		t.Fatal("runtime-index local array did not emit tableswitch")
	}
}

func TestPackedBoolArraySemantics(t *testing.T) {
	var elements []string
	var want strings.Builder
	for i := 0; i < 64; i++ {
		elements = append(elements, strconv.FormatBool(i%3 == 0))
		want.WriteString(strconv.FormatBool(i%3 != 0) + "\n")
	}
	source := "fn pick(n: i64) -> bool { xs := [" + strings.Join(elements, ",") + `]
  xs[n] = !(xs[n] or {err=>raise err});
  (xs[n] or {err=>raise err})
}
fn event(n: i64) -> bool { print(n); n > 1 }
fn initialized() -> bool { xs := [event(1), event(2), event(3), event(4), event(5), event(6), event(7), event(8), event(9), event(10), event(11), event(12), event(13), event(14), event(15), event(16)]; xs[0] = (xs[1] or {err=>raise err}); (xs[0] or {err=>raise err}) }
fn main() {
  for n in 0...64 { print(pick(n)) }
  print(pick(64) rescue { case IndexError {} => true })
  print(pick(-1) rescue { case IndexError {} => true })
  print(pick(4294967296_i64) rescue { case IndexError {} => true })
  print(initialized())
  print(high())
}
`
	want.WriteString("true\ntrue\ntrue\n")
	for i := 1; i <= 16; i++ {
		want.WriteString(strconv.Itoa(i) + "\n")
	}
	want.WriteString("true\ntrue\n")
	source += "\nfn high() -> bool { xs := [" + strings.TrimSuffix(strings.Repeat("false,", 64), ",") + "]; xs[63] = true; (xs[63] or {err=>raise err}) }\n"
	if got := runJar(t, graalJava(t), compileJar(t, "packed_bool.able", source)); got != want.String() {
		t.Fatalf("packed boolean output %q, want %q", got, want.String())
	}
}

func TestScalarArrayStorageElimination(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	for _, test := range []struct {
		name, source string
		elided       bool
	}{
		{"local", "fn pick(n: i64) -> i64 { xs := [1, 2, 3, 4, 5, 6]; (xs[n] or {err=>raise err}) } fn main() {}", true},
		{"returned", "fn make() -> Array i64 { xs: Array i64 := [1, 2, 3]; xs } fn main() {}", false},
		{"alias", "fn pick() -> i64 { xs := [1, 2, 3]; ys := xs; (ys[0] or {err=>raise err}) } fn main() {}", false},
		{"resized", "fn pick() -> i64 { xs := [1, 2, 3]; xs.push(4); (xs[3] or {err=>raise err}) } fn main() {}", false},
		{"captured", "fn pick() -> i64 { xs := [1, 2, 3]; f := fn() -> i64 { (xs[0] or {err=>raise err}) }; f() } fn main() {}", false},
		{"compound", "fn pick() -> i64 { xs := [1, 2, 3]; xs[0] += 1; (xs[0] or {err=>raise err}) } fn main() {}", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, test.name+".able", strings.ReplaceAll(test.source, "} fn main", "}\nfn main"))
			dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
			if err != nil {
				t.Fatalf("javap: %v\n%s", err, dump)
			}
			hasStorage := strings.Contains(string(dump), "class able/prog/Array_")
			if hasStorage == test.elided {
				t.Fatalf("storage elimination=%v, expected %v:\n%s", !hasStorage, test.elided, dump)
			}
		})
	}
}

func TestScalarArrayLocalBudgetFallback(t *testing.T) {
	var elements []string
	for i := 0; i < 120; i++ {
		elements = append(elements, strconv.Itoa(i))
	}
	source := "fn pick(n: i64) -> i64 { xs := [" + strings.Join(elements, ",") + "]; (xs[n] or {err=>raise err}) }\nfn main() { print(pick(119)) }"
	jar := compileJar(t, "local_budget.able", source)
	if got := runJar(t, graalJava(t), jar); got != "119\n" {
		t.Fatalf("local slot budget fallback: %q", got)
	}
}

func TestIndexAssignmentRHSBeforeReceiver(t *testing.T) {
	jar := compileJar(t, "assignment_order.able", `
fn event(n: i64) -> i64 { print(n); n }
fn order() -> i64 {
  xs := [event(4), event(5)]
  alias := xs
  xs[event(1)] = (alias[event(0)] or {err=>raise err}) + event(6);
  (xs[1] or {err=>raise err})
}

fn replaced() -> i64 {
  xs: Array i64 := [1, 2]
  rhs := fn() -> i64 { xs = [3, 4]; 7 }
  xs[0] = rhs();
  (xs[0] or {err=>raise err})
}
fn main() { print(order()); print(replaced()) }
`)
	if got := runJar(t, graalJava(t), jar); got != "4\n5\n0\n6\n1\n10\n7\n" {
		t.Fatalf("assignment RHS/receiver order: %q", got)
	}
}

func TestFieldAssignmentRHSBeforeReceiver(t *testing.T) {
	jar := compileJar(t, "field_assignment_order.able", `
struct Item { value: i64, word: String, flag: bool }
fn event(n: i64) -> i64 { print(n); n }
fn receiver() -> Item { event(100); Item { value: 1, word: "a", flag: false } }
fn number() -> i64 {
  item := Item { value: 1, word: "a", flag: false }
  rhs := fn() -> i64 { item = Item { value: 3, word: "b", flag: true }; 7 }
  item.value = rhs()
  item.value
}
fn word() -> String {
  item := Item { value: 1, word: "a", flag: false }
  rhs := fn() -> String { item = Item { value: 3, word: "b", flag: true }; "c" }
  item.word = rhs()
  item.word
}
fn main() {
  receiver().value = event(7)
  print(number())
  print(word())
}
`)
	if got := runJar(t, graalJava(t), jar); got != "7\n100\n7\nc\n" {
		t.Fatalf("field assignment RHS/receiver order: %q", got)
	}
}
