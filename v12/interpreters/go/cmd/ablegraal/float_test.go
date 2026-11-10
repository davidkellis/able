package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrimitiveFloats(t *testing.T) {
	java := graalJava(t)
	tests := []struct{ name, src, want string }{
		{"arithmetic", `
fn single(x: f32, y: f32) -> f32 { -(x + y) * 2.0_f32 }
fn double(x: f64) -> f64 { x ^ (-2.0) + 7 / 2 }
fn main() {
  print(single(1.25_f32, 0.25_f32))
  print(double(2.0))
  print(2_i64 + 0.5)
  print(1.0_f32 + 0.25)
  print(1.00000011920928955078125_f32 - 1.0_f32)
  print(-0.0)
  print(` + "`float ${1.25} ${2.5_f32}`" + `)
}`, "-3\n3.75\n2.5\n1.25\n0.00000011920929\n-0\nfloat 1.25 2.5\n"},
		{"comparisons", `
fn before(x: f64, value: bool) -> bool { value }
fn main() {
  nan := (-1.0) ^ 0.5
  print(before(1.0, 1.25 < 1.5))
  print(before(1.0, true == false))
  print(before(1.0, nan == nan))
  print(before(1.0, nan != nan))
  print(nan < 1.0)
  print(nan <= 1.0)
  print(nan > 1.0)
  print(nan >= 1.0)
  print(1.0 == 1_i64)
  print(-0.0 == 0.0)
  print(2.0_f32 > 1_i64)
}`, "true\nfalse\nfalse\ntrue\nfalse\nfalse\nfalse\nfalse\ntrue\ntrue\ntrue\n"},
		{"zero_division_and_cast", `
fn quotient(x: f64, y: f64) -> f64 { x / y }
fn main() {
  print(10.0 + quotient(1.0, -0.0) rescue { case DivisionByZeroError {} => 7.5 })
  print((2 / 0) rescue { case DivisionByZeroError {} => 9.0 })
  print((2.0_f32 / 0.0_f32) rescue { case DivisionByZeroError {} => 4.0_f32 })
  print(3.75 as i64)
  print(-3.75 as i64)
  print(7_i64 as f64)
  print(1.25 as f32)
  print((9223372036854775808.0 as i64) rescue { case OverflowError {} => 1 })
  print((((-1.0) ^ 0.5) as i64) rescue { case OverflowError {} => 2 })
}`, "7.5\n9\n4\n3\n-3\n7\n1.25\n1\n2\n"},
		{"fields_captures_and_results", `
struct Point { x: f64, y: f32 }
fn some(x: f64) -> ?f64 { x }
fn result(x: f32) -> !f32 { x }
fn invoke(f: () -> f64) -> f64 { f() }
fn main() {
  p := Point { x: 1.25, y: 0.5_f32 }
  p.x = 2.75
  p.y = 1.25_f32
  print(p.x)
  print(p.y)
  x := 1.5
  f := fn() -> f64 { x = x + 0.25; x }
  x = 2.0
  print(invoke(f))
  print(x)
  y := 2.0_f32
  g := fn() -> f32 { y = y + 0.5_f32; y }
  print(g())
  print(some(1.25)!)
  print(result(0.75_f32)!)
}`, "2.75\n1.25\n2.25\n2.25\n2.5\n1.25\n0.75\n"},
		{"arrays", `
fn scalar(n: i64) -> f64 {
  xs := [1.25, 2.5, 3.75]
  xs[1] = 5.5
  ;(xs[n] or {err=>raise err})
}
fn main() {
  print(scalar(1))
  xs := [1.5, 2.5]
  alias := xs
  xs.push(3.75)
  xs[0] = 4.25
  print((alias[0] or {err=>raise err}))
  print(xs.pop()!)
  print(xs.get(1)!)
  print(xs.clone_shallow()[0])
  ys := [1.25_f32, 2.5_f32]
  ys.push(3.75_f32)
  print(ys.pop()!)
  print((ys[1] or {err=>raise err}))
}`, "5.5\n4.25\n3.75\n2.5\n4.25\n3.75\n2.5\n"},
		{"compound", `
struct Point { x: f64, y: f32 }
fn main() {
  x := 1.5
  i := 0
  while i < 3 { x += 0.25; x *= 2.0; x /= 2.0; i = i + 1 }
  print(x)
  p := Point { x: 1.5, y: 0.5_f32 }
  p.x += 0.25
  p.y *= 2.0_f32
  print(p.x)
  print(p.y)
  xs := [1.5, 2.5]
  xs[0] *= 2.0
  print((xs[0] or {err=>raise err}))
  ys := [0.5_f32, 0.75_f32]
  ys[1] += 0.25_f32
  print((ys[1] or {err=>raise err}))
}`, "2.25\n1.75\n1\n3\n1\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, "float_"+test.name+".able", test.src)
			if got := runJar(t, java, jar); got != test.want {
				t.Fatalf("output %q, want %q", got, test.want)
			}
			if test.name == "arithmetic" {
				javap := filepath.Join(filepath.Dir(java), "javap")
				body, err := exec.Command(javap, "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
				if err != nil {
					t.Fatal(err)
				}
				for _, instruction := range []string{"fadd", "fmul", "dadd", "ddiv"} {
					if !strings.Contains(string(body), instruction) {
						t.Errorf("missing primitive instruction %s", instruction)
					}
				}
			}
		})
	}
}
