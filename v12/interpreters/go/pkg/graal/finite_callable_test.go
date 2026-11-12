package graal

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFiniteCallableDirectDispatch(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"named", `fn doubled<T>(marker:T,value:i64)->i64 {value.wrapping_add(value)}
fn unchanged<U>(marker:U,value:i64)->i64 {value}
fn negative<V>(marker:V,value:i64)->i64 {-value}
fn step(n:i64)->i64 {
 selected:=doubled
 if n%3_i64==1_i64 {selected=unchanged}
 if n%3_i64==2_i64 {selected=negative}
 if n==0_i64 {print(selected("x",3_i64))}
 selected(n,n)
}
fn main(){print(step(0_i64));print(step(1_i64));print(step(2_i64));print(step(3_i64))}`, "6\n0\n1\n-2\n6\n"},
		{"method", `struct Item T {marker:T,value:i64}
methods Item T {
 fn doubled(self:Self)->i64 {self.value.wrapping_add(self.value)}
 fn unchanged(self:Self)->i64 {self.value}
}
fn step(n:i64)->i64 {
 selected:=doubled
 if n%2_i64!=0_i64 {selected=unchanged}
 if n==0_i64 {print(selected(Item {marker:"x",value:3_i64}))}
 selected(Item {marker:n,value:n})
}
fn main(){print(step(0_i64));print(step(1_i64));print(step(2_i64))}`, "6\n0\n1\n4\n"},
		{"carriers", `fn first<T>(value:T)->T {print("first");value}
fn second<U>(value:U)->U {print("second");value}
fn main(){
 selected:=first;print(selected(1_i32));selected=second
 print(selected(2_i64));print(selected(3.5_f32));print(selected(4.5_f64))
 print(selected(true));print(selected("text"))
}`, "first\n1\nsecond\n2\nsecond\n3.5\nsecond\n4.5\nsecond\ntrue\nsecond\ntext\n"},
		{"order", `fn first<T>(a:T,b:i64)->i64 {print("first");b}
fn second<U>(a:U,b:i64)->i64 {print("second");b}
fn event(n:i64)->i64 {print(n);n}
fn main(){selected:=first;selected=second;print(selected(event(1_i64),event(2_i64)))}`, "1\n2\nsecond\n2\n"},
		{"optional", `fn first<T>(value:T,extra:?i64)->T {print(extra);value}
fn second<U>(value:U,extra:?i64)->U {print(extra);value}
fn main(){selected:=first;print(selected("x"));selected=second;print(selected(7_i64,3_i64))}`, "nil\nx\n3\n7\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			java := graalJava(t)
			jar := compileJar(t, "finite_"+test.name+".able", test.source)
			if got := runJar(t, java, jar); got != test.want {
				t.Fatalf("output %q, want %q", got, test.want)
			}
			dump, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
			if err != nil {
				t.Fatalf("javap: %v\n%s", err, dump)
			}
			if strings.Contains(string(dump), "invokeinterface") || strings.Contains(string(dump), "// class able/prog/named_poly_") || strings.Contains(string(dump), "// class able/prog/MethodValue_") {
				t.Fatalf("finite callable still allocates or dispatches indirectly:\n%s", dump)
			}
		})
	}
}

func TestFiniteCallableEscapeFallback(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"alias", `fn first<T>(value:T)->T {print("first");value}
fn second<U>(value:U)->U {print("second");value}
fn main(){selected:=first;alias:=selected;selected=second;print(alias(1));print(selected(2))}`, "first\n1\nsecond\n2\n"},
		{"capture", `fn first<T>(value:T)->T {print("first");value}
fn second<U>(value:U)->U {print("second");value}
fn main(){selected:=first;read:=fn()->i32 {selected(1)};selected=second;print(read())}`, "second\n1\n"},
		{"assignment_value", `fn first<T>(value:T)->T {print("first");value}
fn second<U>(value:U)->U {print("second");value}
fn main(){selected:=first;held:=(selected=second);print(held(1));print(selected(2))}`, "second\n1\nsecond\n2\n"},
		{"partial", `fn first<T>(a:T,b:i32)->i32 {print("first");b}
fn second<U>(a:U,b:i32)->i32 {print("second");b}
fn main(){selected:=first;held:=selected("x");selected=second;print(held(1));print(selected(true,2))}`, "first\n1\nsecond\n2\n"},
		{"pipe", `fn first<T>(value:T)->T {print("first");value}
fn second<U>(value:U)->U {print("second");value}
fn main(){selected:=first;print(1 |> selected);selected=second;print(2 |> selected)}`, "first\n1\nsecond\n2\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			jar := compileJar(t, "finite_fallback_"+test.name+".able", test.source)
			if got := runJar(t, graalJava(t), jar); got != test.want {
				t.Fatalf("output %q, want %q", got, test.want)
			}
		})
	}
}
