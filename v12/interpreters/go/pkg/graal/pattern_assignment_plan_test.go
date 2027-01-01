package graal

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestStaticStructAssignmentMismatchExecutesRHSAndPreservesBindings(t *testing.T) {
	source := `
struct Point { x:i32, y:i32 }
struct Other { x:i32 }
struct Pair { i32, i32 }
struct Envelope { item:Other, tail:i32 }
fn event()->Other {print("rhs");Other{x:7}}
fn main() {
  x:=11
  print(!(Point{x,y}:=event()))
  print(x)
  read:=fn()->i32 {y}
  print(read() rescue {case _:Error=>-1})
  y=13
  print(read())
  print(!(Pair{first,second,third}:=Pair{1,2}))
  print(first rescue {case _:Error=>-2})
  extra:=fn()->i32 {third}
  print(extra() rescue {case _:Error=>-5})
  third=17_i32
  print(extra())
  print(!(Envelope{item:Point {x::new_x,y::new_y},tail}:=Envelope{item:Other{x:19},tail:23}))
  print(new_x rescue {case _:Error=>-3})
  print(tail rescue {case _:Error=>-4})
  new_y:i32=29
  print(new_y)
}`
	want := "rhs\ntrue\n11\n-1\n13\ntrue\n-2\n-5\n17\ntrue\n-3\n-4\n29\n"
	if got := runJar(t, graalJava(t), compileJar(t, "static_struct_assignment.able", source)); got != want {
		t.Fatalf("static mismatch output %q, want %q", got, want)
	}
}

func TestFailedPatternWriteKeepsContextualLiteralTypes(t *testing.T) {
	source := `
struct Pair {i32,i32}
fn wide()->i64 {
  (Pair{first,second,third}:=Pair{1,2}) rescue {case _:Error=>nil}
  third=4294967296
}
fn single()->f32 {
  (Pair{first,second,third}:=Pair{1,2}) rescue {case _:Error=>nil}
  third=1
}
fn ordinary_wide()->i64 {third=4294967296}
fn ordinary_single()->f32 {third=1}
fn main() {print(wide());print(single());print(ordinary_wide());print(ordinary_single())}`
	if got := runJar(t, graalJava(t), compileJar(t, "failed_pattern_literal_context.able", source)); got != "4294967296\n1.0\n4294967296\n1.0\n" {
		t.Fatalf("contextual failed-pattern write: %q", got)
	}
}

func TestRefutableDestructuringLeavesFreshNamesUndefined(t *testing.T) {
	source := `
struct Point { x:i32, y:i32 }
struct Row { values:Array i32, tail:i32 }
union Value=i32|String
struct Tagged { value:Value, tail:i32 }
fn main() {
  existing:=31
  print(!([existing,fresh]:=[37]))
  print(existing)
  read:=fn()->i32 {fresh}
  print(read() rescue {case _:Error=>-1})
  [existing,fresh]=[41,43]
  print(existing);print(read())
  print(!(Row{values:Array i32 [a,b],tail}:=Row{values:[47],tail:53}))
  print(a rescue {case _:Error=>-2})
  print(tail rescue {case _:Error=>-3})
  print(!(Tagged{value::number:i32,tail::other}:=Tagged{value:"wrong",tail:59}))
  print(number rescue {case _:Error=>-4})
  print(other rescue {case _:Error=>-5})
  print(!(Point{x::bool_value:bool,y}:=Point{x:61,y:67}))
  print(bool_value rescue {case _:Error=>false})
  print(y rescue {case _:Error=>-6})
}`
	want := "true\n31\n-1\n41\n43\ntrue\n-2\n-3\ntrue\n-4\n-5\ntrue\nfalse\n-6\n"
	if got := runJar(t, graalJava(t), compileJar(t, "undefined_destructuring.able", source)); got != want {
		t.Fatalf("undefined pattern output %q, want %q", got, want)
	}
}

func TestRefutableDestructuringCreatesFreshCellsOnLoopEntry(t *testing.T) {
	source := `
fn main() {
  callbacks:Array (i32->i32):=[]
  index:=0
  while index < 3 {
    input:=if index == 1 {[index]} else {[index,index+10]}
    ([first,second]:=input) rescue {case _:Error=>input}
    callbacks.push(fn(unused:i32)->i32 {second})
    index=index + 1
  }
  print((callbacks[0] or {err=>raise err})(0))
  print((callbacks[1] or {err=>raise err})(0) rescue {case _:Error=>-1})
  print((callbacks[2] or {err=>raise err})(0))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "pattern_loop_cells.able", source)); got != "10\n-1\n12\n" {
		t.Fatalf("loop pattern bindings: %q", got)
	}
}

func TestFailedPatternStillChecksDuplicateAndNewNames(t *testing.T) {
	for _, source := range []string{
		`struct Pair {i32,i32} fn main(){Pair{x,x,extra}:=Pair{1,2}}`,
		`struct Point {x:i32,y:i32} struct Other{x:i32} fn main(){x:=1;y:=2;Point{x,y}:=Other{x:3}}`,
		`struct Pair {i32,i32} fn main(){Pair{x,y,extra}:=Pair{1,2};extra:=3}`,
		`struct Point {x:i32,y:i32} struct Other{x:i32} fn main(){Point{x::a,x::b}:=Other{x:3}}`,
	} {
		if _, err := compileSource("invalid_failed_pattern.able", []byte(source)); err == nil {
			t.Fatalf("accepted invalid failed pattern: %s", source)
		}
	}
}

func TestAssignmentPatternProofRequiresSupportedSubjectDomain(t *testing.T) {
	g := &gen{file: "pattern_domain.able"}
	for _, typ := range []valType{stringType(), arrayType(longType()), {kind: kindUnion, class: "example/Choice"}} {
		pattern := ast.NewStructPattern(nil, false, nil)
		if impossible, _, err := g.assignmentPatternFacts(pattern, typ); err == nil || impossible {
			t.Fatalf("unsupported struct domain %v treated as a mismatch: %v, %v", typ, impossible, err)
		}
	}
	choice := valType{kind: kindUnion, class: "example/Choice"}
	if impossible, _, err := g.assignmentPatternFacts(ast.NewArrayPattern(nil, nil), choice); err == nil || impossible {
		t.Fatalf("unsupported array domain %v treated as a mismatch: %v, %v", choice, impossible, err)
	}
	// An interface value may hold any array or struct: tested when the code runs.
	if impossible, _, err := g.assignmentPatternFacts(ast.NewArrayPattern(nil, nil), valType{kind: kindInterface, class: "example/View"}); err != nil || impossible {
		t.Fatalf("open array domain classified as impossible: %v, %v", impossible, err)
	}
	if impossible, _, err := g.assignmentPatternFacts(ast.NewStructPattern(nil, false, nil), valType{kind: kindInterface, class: "example/View"}); err != nil || impossible {
		t.Fatalf("open struct domain classified as impossible: %v, %v", impossible, err)
	}
	if impossible, _, err := g.assignmentPatternFacts(ast.NewLiteralPattern(ast.Int(1)), valType{kind: kindInterface, class: "example/View"}); err != nil || impossible {
		t.Fatalf("open literal domain classified as impossible: %v, %v", impossible, err)
	}
}
