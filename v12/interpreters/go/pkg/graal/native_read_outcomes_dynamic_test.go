package graal

import (
	"strings"
	"testing"
)

func TestNativeReadOutcomeRuntimeDefinitionsCheckUses(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"lambda", `fn main(){p:=dyn.def_package("outcome.runtime.lambda")!;p.def("fn read(n:i64)->i64 {values:=[n,n+1];f:=fn()->i64 {values[1]+1};f()}")!;dynimport outcome.runtime.lambda.{read};print(read(1_i64))}`, "3\n"},
		{"local", `fn main(){p:=dyn.def_package("outcome.runtime.local")!;p.def("fn read(n:i64)->i64 {values:=[n,n+1];fn inner()->i64 {values[1]+1};inner()}")!;dynimport outcome.runtime.local.{read};print(read(1_i64))}`, "3\n"},
		{"generic", `fn main(){p:=dyn.def_package("outcome.runtime.generic")!;p.def("private fn first<T>(values:Array T)->T {values[0]};fn read(n:i64)->i64 {first([n,n+1])+1}")!;dynimport outcome.runtime.generic.{read};print(read(2_i64))}`, "3\n"},
		{"method", `fn main(){p:=dyn.def_package("outcome.runtime.method")!;p.def("struct Row {values:Array i64};methods Row {fn read(self:Self,n:i64)->i64 {self.values[n]+1}};fn read(n:i64)->i64 {row:=Row {values:[n,n+1]};row.read(1_i64)}")!;dynimport outcome.runtime.method.{read};print(read(1_i64))}`, "3\n"},
		{"arithmetic", `fn main(){p:=dyn.def_package("outcome.runtime.arithmetic")!;p.def("fn read(n:i64)->i64 {values:=[n,n+1];values[n%2]+1}")!;dynimport outcome.runtime.arithmetic.{read};print(read(1_i64))}`, "3\n"},
		{"field", `fn main(){p:=dyn.def_package("outcome.runtime.field")!;p.def("struct Person {name:String};fn read(n:i64)->String {values:=[Person {name:\"Ada\"}];values[n].name}")!;dynimport outcome.runtime.field.{read};print(read(0_i64));print(do {read(1_i64);false} rescue {case _:Error=>true})}`, "Ada\ntrue\n"},
		{"stored", `fn main(){p:=dyn.def_package("outcome.runtime.stored")!;p.def("fn read(n:i64)->String {values:Array i64:=[7_i64];value:=values[n];value or {err=>err.message()}}")!;dynimport outcome.runtime.stored.{read};print(read(99_i64));print(do {read(0_i64);false} rescue {case _:Error=>true})}`, "index 99 out of bounds for length 1\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "runtime_"+test.name+".able", test.source)); got != test.want {
				t.Fatalf("runtime indexed result %q, want %q", got, test.want)
			}
		})
	}
}

func TestNativeReadOutcomeRuntimeRealmDoesNotChangeStaticBodies(t *testing.T) {
	if _, err := compileSource("static_index.able", []byte(`fn read(values:Array i64)->i64 {values[0]};fn main(){}`)); err == nil {
		t.Fatal("static payload return unexpectedly accepted an unhandled indexed Result")
	}
	entry := sourcePackageEntry(t, `import sourced.api
fn main(){}`, map[string]string{"api.able": `package api
fn read(values:Array i64)->i64 {values[0]}`})
	if _, err := compileFileWithContext(entry, entry, true); err == nil || !strings.Contains(err.Error(), "function read returns") {
		t.Fatalf("runtime entry changed imported static body checking: %v", err)
	}
}
