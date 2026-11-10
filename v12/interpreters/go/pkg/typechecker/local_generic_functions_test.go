package typechecker

import (
	"able/interpreter-go/pkg/parser"
	"strings"
	"testing"
)

func TestLocalGenericFunctionAliasesRetainTheirBinders(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"independent arguments", `fn main(){count:=0;fn identity<T>(value:T)->T {count+=1;value};copy:=identity;first:i32:=copy(7);second:String:=copy("text")}`, ""},
		{"bounds", `interface Mark {fn mark(self:Self)->String}
impl Mark for i32 {fn mark(self:Self)->String {"marked"}}
fn main(){fn render<T:Mark>(value:T)->String {value.mark()};copy:=render;copy("bad")}`, "does not implement"},
		{"where bounds", `interface Mark {fn mark(self:Self)->String}
impl Mark for i32 {fn mark(self:Self)->String {"marked"}}
fn main(){fn render<T>(value:T)->String where T:Mark {value.mark()};copy:=render;copy(7_i32)}`, ""},
		{"outer parameter", `fn outer<T>(seed:T)->T {fn identity<U>(value:U)->U {value};copy:=identity;copy(seed)}`, ""},
		{"recursive", `fn main(){fn repeat<T>(n:i32,value:T)->T {if n==0 {value}else{repeat(n-1,value)}};copy:=repeat;first:i32:=copy(2,7);second:String:=copy(1,"word")}`, ""},
		{"ufcs receiver", `fn main(){fn choose<T>(first:T,second:T)->T{second};first:i32:=3.choose(4);second:String:="a".choose("b")}`, ""},
		{"ufcs nullary", `fn main(){fn identity<T>(value:T)->T{value};first:i32:=3.identity();second:String:="a".identity<String>()}`, ""},
		{"ufcs alias", `fn choose<T>(first:T,second:T)->T{second};fn main(){copy:=choose;first:i32:=3.copy(4);second:String:="a".copy("b")}`, ""},
		{"ufcs bound receiver", `fn main(){fn identity<T>(value:T)->T{value};held:=3.identity;first:i32:=held()}`, ""},
		{"ufcs bound receiver conflict", `fn main(){fn choose<T>(first:T,second:T)->T{second};held:=3.choose;held("bad")}`, "type parameter T inferred as i32"},
		{"ufcs explicit conflict", `fn main(){fn identity<T>(value:T)->T{value};3.identity<String>()}`, "type parameter T inferred as String"},
		{"ufcs bound obligation", `interface Mark{fn mark(self:Self)->String};impl Mark for i32{fn mark(self:Self)->String{"marked"}};fn main(){fn render<T:Mark>(value:T)->String{value.mark()};"bad".render()}`, "does not implement"},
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
