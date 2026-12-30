package graal

import (
	"strings"
	"testing"
)

// The quotient held in an f64 local takes the general conversion; the direct
// cast must agree with it at every edge of the exact range.
func TestTruncatedQuotientMatchesFloatDivision(t *testing.T) {
	var checks strings.Builder
	for _, k := range []string{"2", "3", "7", "10", "4503599627370497", "9223372036854775807"} {
		checks.WriteString("  same_q(a, (a / " + k + ") as i64, a / " + k + ")\n")
	}
	source := `fn same_q(a: i64, direct: i64, ratio: f64) -> void {
  general := ratio as i64
  if direct != general { print("differs"); print(a); print(direct); print(general) }
}
fn check(a: i64) -> void {
` + checks.String() + `}
fn small(a: i32) -> i32 { (a / 2) as i32 }
fn wide(a: i32) -> i64 { (a / 3) as i64 }
fn main() {
  edges: Array i64 := [0, 1, 2, 3, 6, 9, 4503599627370495, 4503599627370496, 4503599627370497, 4503599627370498,
    9007199254740991, 9007199254740992, 9007199254740993, 18014398509481983, 9223372036854775806, 9223372036854775807]
  i := 0
  loop {
    if i >= edges.len() { break }
    check(edges.read_slot(i)); check(0 - edges.read_slot(i)); check(-1 - edges.read_slot(i))
    i = i + 1
  }
  print(small(7)); print(small(-7)); print(small(-2147483648)); print(wide(2147483647)); print(wide(-5))
}`
	jar := compileJar(t, "quotient.able", source)
	if got := runJar(t, graalJava(t), jar); got != "3\n-3\n-1073741824\n715827882\n-1\n" {
		t.Fatalf("truncated quotients: %q", got)
	}
	if dump := disassemble(t, jar, programClass); !strings.Contains(dump, "truncatedQuotient") {
		t.Fatal("no direct quotient was emitted")
	}
}

func TestIndexAccessStepsKeepOverflow(t *testing.T) {
	source := `fn text(run: () -> i64) -> String { (do { ` + "`${run()}`" + ` }) rescue { case e: Error => e.message() } }
fn up_read(xs: Array i32, start: i64) -> i64 { i := start; x := xs.read_slot(i); i = i + 1; i }
fn down_read(xs: Array i32, start: i64) -> i64 { i := start; x := xs.read_slot(i); i = i - 1; i }
fn up_get(xs: Array i32, start: i64) -> i64 { i := start; x := xs.get(i)!!; i = i + 1; i }
fn up_short(xs: Array i32, start: i64, skip: bool) -> i64 { i := start; if skip || xs.get(i)!! > 0 { skip = true }; i = i + 1; i }
fn up_between(xs: Array i32, start: i64) -> i64 { i := 0_i64; x := xs.get(i)!!; if x > 0 { i = start }; i = i + 1; i }
fn up_closure(xs: Array i32, start: i64) -> i64 { i := 0_i64; move := fn() -> void { i = start }; x := xs.get(i)!!; move(); i = i + 1; i }
fn up_narrow(xs: Array i32, start: i32) -> i32 { i := start; x := xs.get(i)!!; i = i + 1; i }
fn main() {
  xs: Array i32 := [5, 6]
  top := 9223372036854775807_i64
  print(text({ => up_read(xs, top) })); print(text({ => up_read(xs, 1) }))
  print(text({ => down_read(xs, -9223372036854775808_i64) })); print(text({ => down_read(xs, 0) }))
  print(text({ => up_get(xs, top) })); print(text({ => up_get(xs, 1) }))
  print(text({ => up_short(xs, top, true) }))
  print(text({ => up_between(xs, top) }))
  print(text({ => up_closure(xs, top) }))
  print(up_narrow(xs, 1))
}`
	jar := compileJar(t, "index_steps.able", source)
	lines := strings.Split(strings.TrimSpace(runJar(t, graalJava(t), jar)), "\n")
	overflow := "integer overflow"
	want := []string{overflow, "2", "", "-1", "", "2", overflow, overflow, overflow, "2"}
	if len(lines) != len(want) {
		t.Fatalf("index steps: %q", lines)
	}
	for i, line := range lines {
		if want[i] == "" { // an index or unwrap error, whose text is not the point
			if line == overflow || strings.HasPrefix(line, "-") || line == "" {
				t.Fatalf("case %d: %q", i, line)
			}
		} else if line != want[i] {
			t.Fatalf("case %d: got %q, want %q", i, line, want[i])
		}
	}
	for name, checked := range map[string]bool{"up_read": true, "down_read": false, "up_get": false, "up_short": true, "up_between": true, "up_narrow": false} {
		body := disassemble(t, jar, programClass)
		body = body[strings.Index(body, " "+name+"("):]
		body = body[:strings.Index(body, "\n\n")]
		if got := strings.Contains(body, "Exact") || strings.Contains(body, "Numerics.add"); got != checked {
			t.Fatalf("%s: overflow check %v, want %v\n%s", name, got, checked, body)
		}
	}
}
