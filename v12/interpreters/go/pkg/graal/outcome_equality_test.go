package graal

import "testing"

func TestOutcomeEqualityUsesLeafValuesAndEvaluatesOnce(t *testing.T) {
	source := `fn left(value:?String)->?String {print("left");value}
fn right()->String {print("right");"hit"}
union Mixed = ?String | i32 | bool
fn eq(value:Mixed)->bool {value=="hit"}
fn main() {
 print(left("hit")==right());print(left(nil)!=right())
 print(eq("hit"));print(eq("miss"));print(eq(nil));print(eq(7));print(eq(false))
 print("hit"==left("hit"));print(left(nil)==left(nil))
 x:?i8:=7_i8;y:?i64:=7_i64;print(x==y)
 print(100+(if x==y {7} else {9}))
}`
	want := "left\nright\ntrue\nleft\nright\ntrue\ntrue\nfalse\nfalse\nfalse\nfalse\nleft\ntrue\nleft\nleft\ntrue\ntrue\n107\n"
	if got := runJar(t, graalJava(t), compileJar(t, "outcome_equality.able", source)); got != want {
		t.Fatalf("equality: %q, want %q", got, want)
	}
}

func TestOutcomeEqualityUsesVisibleLeafImplementation(t *testing.T) {
	useCanonicalOSLibrary(t)
	source := `import able.core.interfaces.{PartialEq}
struct Item {value:i32}
impl PartialEq String for Item {
 fn eq(self:Self,other:String)->bool {print(self.value);other=="hit"}
}
union Value = Item | ?String
fn equal(value:Value)->bool {value=="hit"}
fn main() {print(equal(Item {value:7}));print(equal("hit"));print(equal(nil))}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "7\ntrue\ntrue\nfalse\n" {
		t.Fatalf("leaf PartialEq: %q", got)
	}
}
