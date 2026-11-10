package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestLocalRecursiveResultsRefineEscapedSignatures(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"factory", `fn factory<T>(seed:T)->i32->i32 {
 count:=0
 fn visit(n:i32) {count+=1;if n==0 {count}else{visit(n-1)}}
 visit
}`, ""},
		{"numeric", `fn main(){fn sum(n:i32){if n==0 {0}else{n+sum(n-1)}};value:i32:=sum(5)}`, ""},
		{"reject wrong argument", `fn main(){fn sum(n:i32){if n==0 {0}else{n+sum(n-1)}};sum("bad")}`, "expected i32"},
		{"reject wrong escape", `fn factory()->i32->String {fn sum(n:i32){if n==0 {0}else{n+sum(n-1)}};sum}`, "expected fn(i32) -> String"},
		{"explicit return", `fn factory()->i32->i32 {fn identity(n:i32){return n};identity}`, ""},
		{"mixed returns", `fn factory()->bool->(i32|String) {fn choose(flag:bool){if flag{return 1};"tail"};choose}`, ""},
		{"reject lost explicit return", `fn factory()->bool->String {fn choose(flag:bool){if flag{return 1};"tail"};choose}`, "expected fn(bool) -> String"},
		{"nested returns stay local", `fn factory()->i32->i32 {fn identity(n:i32){callback:=fn()->String{return "nested"};return n};identity}`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			diagnostics, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if test.want == "" {
				if len(diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diagnostics)
				}
				return
			}
			for _, diagnostic := range diagnostics {
				if strings.Contains(diagnostic.Message, test.want) {
					return
				}
			}
			t.Fatalf("missing %q: %v", test.want, diagnostics)
		})
	}
}
