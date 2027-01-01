package graal

import "testing"

func TestAssignmentResultsAndNestedAddresses(t *testing.T) {
	source := `
struct Item { value:i64 }
fn event(n:i64)->i64 {print(n);n}
fn main() {
  x:i64:=1
  print(x = (y:i64 = 7))
  print(y)
  x:i64 = 8
  print(x += (x = 4))
  print(x)
  item:=Item {value:1}
  print(item.value = event(9))
  print(item.value += 3)
  xs:Array i64 := [1,2]
  ys:Array i64 := [10,20]
  print(xs[event(0)] += ((ys[event(1)] += event(3)) or {err=>raise err}))
  print((xs[0] or {err=>raise err}))
  print((ys[1] or {err=>raise err}))
  print(xs[event(1)] = event(33))
  print((xs[1] or {err=>raise err}))
  value := do { result:i64:=1; result = 9 }
  print(value)
  flag:=true
  if flag = false { print("bad") } else {print(flag)}
}`
	want := "7\n7\n12\n12\n9\n9\n12\n0\n1\n3\n24\n24\n23\n33\n1\n33\n33\n9\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "assignment_value.able", source)); got != want {
		t.Fatalf("assignment output %q, want %q", got, want)
	}
}

// Spec 5.3: a destructuring yields its right-hand side; a failed match raises
// at its statement, or fails its condition, and changes no binding.
func TestDestructuringReturnsRHSOrRaises(t *testing.T) {
	source := `
fn main() {
  xs := [3,4]
  a:=0
  b:=0
  selected := ([a,b] = xs)
  selected match {case value:Array i32 => {value[0]=9;print((value[0] or {err=>raise err}))},case _=>print("bad")}
  print((xs[0] or {err=>raise err}))
  print(a)
  print(do {[a,b] = [7];"matched"} rescue {case _:Error=>"raised"})
  print(a)
  print(b)
  if [a,b] = [8] {print("matched")}
  print(a)
  print(b)
}`
	want := "9\n9\n3\nraised\n3\n4\n3\n4\n"
	if got := runJar(t, graalJava(t), compileJar(t, "destructure_value.able", source)); got != want {
		t.Fatalf("destructuring output %q, want %q", got, want)
	}
}
