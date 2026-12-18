package graal

import (
	"strings"
	"testing"
)

func TestSharedLocalAssignmentValue(t *testing.T) {
	source := `struct Stop {};impl Error for Stop {fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}};fn take(value:i32)->i32{value+1};fn main(){value:=Stop {};read:=fn()->bool{!value};assigned:=(value=11);print(take(assigned));print(read());explicit:i32|String:=0;assigned2:=(explicit=13);print(take(assigned2))}`
	if got := runJar(t, graalJava(t), compileJar(t, "shared_assignment_value.able", source)); got != "12\nfalse\n14\n" {
		t.Fatalf("got %q", got)
	}
}

func TestUnionAssignmentValuesKeepRHS(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"once", `fn take(n:i32)->i32{n+1};fn main(){hits:=0;make:=fn()->i32{hits+=1;7};slot:i32|String:=0;print(take((slot=make())));print(hits)}`, "8\n1\n"},
		{"typed", `fn take(n:i32)->i32{n+1};fn main(){slot:i32|String:=0;assigned:=(slot:i32|String=17);print(take(assigned))}`, "18\n"},
		{"width", `fn main(){slot:i64|String:=0;assigned:=(slot=13);print(assigned match {case _:i64=>"i64",case _=>"wrong"})}`, "i64\n"},
		{"explicit_width", `fn main(){slot:i64|String:=0;assigned:=(slot=13_i32);print(assigned match {case _:i64=>"i64",case _=>"wrong"});print(slot match {case _:i64=>"i64",case _=>"wrong"})}`, "i64\ni64\n"},
		{"alias", `struct Box{value:i32};fn main(){box:=Box{value:1};slot:Box|String:=box;assigned:=(slot=box);assigned.value=3;print(box.value)}`, "3\n"},
		{"float", `fn take(n:f32)->f32{n+0.5_f32};fn main(){slot:f32|String:=0.0_f32;assigned:=(slot=1.5_f32);print(take(assigned))}`, "2.0\n"},
		{"callable_context", `fn use(f:bool -> bool)->bool{f(false)};fn main(){read:=!@;print(use(read))}`, "true\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "union_rhs.able", test.source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestUnionAssignmentRejectsVoidRHS(t *testing.T) {
	source := `fn empty()->void{};fn main(){slot:i32|String:=0;assigned:=(slot=empty());print(assigned)}`
	if _, err := compileSource("union_void_rhs.able", []byte(source)); err == nil || strings.Contains(err.Error(), "panic") {
		t.Fatalf("expected assignment diagnostic, got %v", err)
	}
}
