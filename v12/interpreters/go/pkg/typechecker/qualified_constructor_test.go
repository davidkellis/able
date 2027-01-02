package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestQualifiedConstructorInterfaceContracts(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		valid        bool
	}{
		{"inherited_plain_self", `interface Visit A{fn visit(self:Self,f:fn(A)->void)->void};interface Tag A for M _:Visit A{fn tag(self:Self A)->String};struct Box T{value:T};impl Visit A for Box A{fn visit(self:Self,f:fn(A)->void)->void{f(self.value)}};impl Tag A for Box{fn visit(self:Self,f:fn(A)->void)->void{f(self.value)};fn tag(self:Box A)->String{"box"}};fn main(){x:Box i64:=Box{value:601_i64};print(Tag.tag(x))}`, true},
		{"self", `interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};fn main(){x:Box i64:=Box{value:601_i64};print(Tag.tag(x))}`, true},
		{"pattern_name", `interface Tag A for M _{fn tag(self:M A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};fn main(){x:Box i64:=Box{value:601_i64};print(Tag.tag(x))}`, true},
		{"bound_prefix", `interface Tag A for M _{fn tag(self:Self A)->String};struct Pair K V{key:K,value:V};impl Tag A for Pair String{fn tag(self:Pair String A)->String{self.key}};fn main(){x:Pair String i64:=Pair{key:"pair",value:601_i64};print(Tag.tag(x))}`, true},
		{"generic_map", `interface Mapper A for M _{fn map<B>(self:Self A,f:fn(A)->B)->Self B};struct Box T{value:T};impl Mapper A for Box{fn map<B>(self:Box A,f:fn(A)->B)->Box B{Box B{value:f(self.value)}}};fn main(){x:Box i64:=Box{value:601_i64};y:Box String:=Mapper.map<String>(x,fn(n){"mapped"});print(y.value)}`, true},
		{"method_value", `interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};fn main(){tag:fn(Box i64)->String:=Tag.tag;print(tag(Box i64{value:601_i64}))}`, true},
		{"ordinary_owner", `interface Feed A{fn feed(self:Self,value:A)->A};struct Box;impl Feed i64 for Box{fn feed(self:Self,value:i64)->i64{value}};fn main(){print(Feed.feed(Box,601_i64))}`, true},
		{"missing_impl", `interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};fn main(){x:Box i64:=Box{value:601_i64};print(Tag.tag(x))}`, false},
		{"extra_method_argument", `interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};fn main(){x:Box i64:=Box{value:601_i64};print(Tag.tag<i64>(x))}`, false},
		{"ordinary_constructor", `fn apply<F,A>(value:F A)->F A{value};fn main(){}`, true},
		{"struct_constructor", `struct Wrap F{value:F i64};fn main(){}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(tc.source))
			if err != nil {
				t.Fatal(err)
			}
			diags, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if tc.valid && len(diags) != 0 {
				t.Fatalf("qualified constructor rejected: %v", diags)
			}
			if !tc.valid && len(diags) == 0 {
				t.Fatal("invalid constructor contract accepted")
			}
			for _, diagnostic := range diags {
				if strings.Contains(diagnostic.Message, "$Self") || strings.Contains(diagnostic.Message, "$Interface.") {
					t.Fatalf("internal binder exposed: %v", diags)
				}
			}
			ast.Walk(module, func(node ast.Node) bool {
				if call, ok := node.(*ast.FunctionCall); ok {
					for _, argument := range call.TypeArguments {
						if strings.Contains(formatTypeExpressionNode(argument), "$") {
							t.Fatal("namespace binder leaked into AST")
						}
					}
				}
				return true
			})
		})
	}
}
