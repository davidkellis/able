package graal

import "testing"

const nonNilGuardSource = `fn direct(value:?i32)->i32 {if value!=nil {value+1} else {0}}
fn reversed(value:?i32)->i32 {if nil==value {0} else {value+2}}
fn chain(value:?i32)->i32 {if value == nil {0} elsif value < 0 {-1} else {value+3}}
fn negated(value:?i32)->i32 {if !(value==nil) {value+4} else {0}}
fn nested(value:?i32)->i32 {if value!=nil {if true {value+5} else {value+6}} else {0}}
fn mutation(value:?i32)->i32 {if value!=nil {value=nil;value or {7}} else {0}}
fn captured()->i32 {value:?i32:=1;reset:=fn()->void {value=nil};if value!=nil {reset();value or {8}} else {0}}
fn main() {
 print(direct(1));print(direct(nil));print(reversed(1));print(reversed(nil))
 print(chain(1));print(chain(-1));print(chain(nil));print(negated(1));print(negated(nil))
 print(nested(1));print(mutation(1));print(captured())
}`

func TestStableBindingsNarrowInsideExplicitNonNilGuards(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "non_nil_guards.able", nonNilGuardSource)); got != "2\n0\n3\n0\n4\n-1\n0\n5\n0\n6\n7\n8\n" {
		t.Fatalf("non-nil guards: %q", got)
	}
}

func TestNonNilGuardDoesNotNarrowWrittenOrCapturedBindings(t *testing.T) {
	for _, source := range []string{
		`fn invalid(value:?i32)->i32 {value+1};fn main() {}`,
		`fn invalid(value:?i32)->i32 {if value!=nil {value=nil;value+1} else {0}};fn main() {}`,
		`fn invalid()->i32 {value:?i32:=1;reset:=fn()->void {value=nil};if value!=nil {reset();value+1} else {0}};fn main() {}`,
	} {
		if _, err := compileSource("invalid_non_nil_guard.able", []byte(source)); err == nil {
			t.Fatalf("unsafe non-nil refinement accepted: %s", source)
		}
	}
}

func TestNonNilGuardRefinesFollowingStatementsAfterTransfer(t *testing.T) {
	source := `fn early(value:?i32)->i32 {if value==nil {return -1_i32};value+1_i32}
fn loop_value(value:?i32)->i32 {
 total:=0_i32
 loop {if value==nil {break};total=value+2_i32;break}
 total
}
fn continued()->i32 {
 sum:=0_i32;i:=0_i32
 while i < 3_i32 {
  i+=1_i32
  value:?i32:=if i==2_i32 {nil} else {i}
  if value==nil {continue}
  sum+=value
 }
 sum
}
fn main(){print(early(2_i32));print(early(nil));print(loop_value(2_i32));print(loop_value(nil));print(continued())}`
	if got := runJar(t, graalJava(t), compileJar(t, "guard_fallthrough.able", source)); got != "3\n-1\n4\n0\n4\n" {
		t.Fatalf("fallthrough refinement: %q", got)
	}
	for _, invalid := range []string{
		`fn invalid(value:?i32)->i32 {loop {if value==nil {break};break};value+1_i32};fn main(){}`,
		`fn invalid(value:?i32)->i32 {if value==nil {print("nil")};value+1_i32};fn main(){}`,
	} {
		if _, err := compileSource("guard_scope.able", []byte(invalid)); err == nil {
			t.Fatalf("unsafe fallthrough refinement accepted: %s", invalid)
		}
	}
}
