package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
	"strings"
	"testing"
)

func TestQualifiedInterfaceFunctionContracts(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		valid        bool
	}{
		{"qualified", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(477_i64)}};fn relay(owner:Factory,cb)->i64{Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, true},
		{"qualified_generic", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(485_i64)}};fn relay(owner:Factory,cb){Feed.feed(owner,cb)};fn main(){print(relay(Factory,fn(v){v+2_i64}))}`, true},
		{"explicit_generic", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(531_i64)}};fn main(){print(Feed.feed<i64>(Factory,fn(v){v+2_i64}))}`, true},
		{"self_result", `interface Clone{fn clone(self:Self)->Self};struct Box{value:i64};impl Clone for Box{fn clone(self:Self)->Self{Box{value:self.value}}};fn main(){v:Box:=Clone.clone(Box{value:537_i64});print(v.value)}`, true},
		{"nested_self", `interface Edit{fn edit(self:Self,cb:fn(Self)->Self)->Self};struct Box{value:i64};impl Edit for Box{fn edit(self:Self,cb:fn(Self)->Self)->Self{cb(self)}};fn main(){v:Box:=Edit.edit(Box{value:539_i64},fn(b){b.value+=2_i64;b});print(v.value)}`, true},
		{"callable_context", `interface Clone{fn clone(self:Self)->Self};struct Box{value:i64};impl Clone for Box{fn clone(self:Self)->Self{Box{value:self.value}}};fn main(){copy:fn(Box)->Box:=Clone.clone;print(copy(Box{value:547_i64}).value)}`, true},
		{"view", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(555_i64)}};fn main(){view:Feed:=Factory;print(Feed.feed(view,fn(v){v+2_i64}))}`, true},
		{"missing_receiver", `interface Feed{fn feed(self:Self,value:i64)->i64};struct Box;impl Feed for Box{fn feed(self:Self,value:i64)->i64{value}};fn main(){result:i64:=Feed.feed(1_i64)}`, false},
		{"missing_impl", `interface Clone{fn clone(self:Self)->Self};struct Box;struct Missing;impl Clone for Box{fn clone(self:Self)->Self{self}};fn main(){Clone.clone(Missing)}`, false},
		{"self_result", `interface Clone{fn clone(self:Self)->Self};struct Box;struct Other;impl Clone for Box{fn clone(self:Self)->Self{self}};fn wrong()->Other{Clone.clone(Box)};fn main(){wrong()}`, false},
		{"extra_generic", `interface Clone{fn clone(self:Self)->Self};struct Box;impl Clone for Box{fn clone(self:Self)->Self{self}};fn main(){Clone.clone<Box>(Box)}`, false},
		{"callable_impl", `interface Clone{fn clone(self:Self)->Self};struct Box;struct Missing;impl Clone for Box{fn clone(self:Self)->Self{self}};fn main(){copy:fn(Missing)->Missing:=Clone.clone;copy(Missing)}`, false},
		{"shadowed_namespace", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Box;impl Feed for Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(7_i64)}};fn invoke(Feed:Feed)->i64{Feed.feed(fn(v){v+2_i64})};fn main(){invoke(Box)}`, true},
		{"generic_owner", `interface Feed A{fn feed<R>(self:Self,value:A,cb:fn(A)->R)->R};struct Box;impl Feed i64 for Box{fn feed<R>(self:Self,value:i64,cb:fn(i64)->R)->R{cb(value)}};type IFeed=Feed i64;fn main(){IFeed.feed<i64>(Box,7_i64,fn(v){v+2_i64})}`, true},
		{"concrete_static_only", `struct Pair T{value:T};interface Dup{fn dup(self:Self)->Pair Self};struct Box;impl Dup for Box{fn dup(self:Self)->Pair Self{Pair{value:self}}};fn main(){Dup.dup(Box)}`, true},
		{"view_static_only", `struct Pair T{value:T};interface Dup{fn dup(self:Self)->Pair Self};struct Box;impl Dup for Box{fn dup(self:Self)->Pair Self{Pair{value:self}}};fn main(){v:Dup:=Box;Dup.dup(v)}`, false},
		{"aliased_view_static_only", `struct Pair T{value:T};interface Dup{fn dup(self:Self)->Pair Self};struct Box;impl Dup for Box{fn dup(self:Self)->Pair Self{Pair{value:self}}};type View=Dup;fn main(){v:View:=Box;Dup.dup(v)}`, false},
		{"interface_static", `interface Make{fn make()->Self};struct Box;impl Make for Box{fn make()->Self{Box}};fn wrong()->Box{Make.make()};fn main(){wrong()}`, false},
		{"value_static", `interface Make{fn make()->Self};struct Box;impl Make for Box{fn make()->Self{Box}};fn main(){v:Make:=Box;v.make()}`, false},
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
				t.Fatalf("qualified call rejected: %v", diags)
			}
			if !tc.valid && len(diags) == 0 {
				t.Fatal("invalid interface contract accepted")
			}
			for _, d := range diags {
				if strings.Contains(d.Message, "$Self") {
					t.Fatalf("internal receiver binder exposed: %v", diags)
				}
			}
			if tc.valid {
				ast.Walk(module, func(n ast.Node) bool {
					if call, ok := n.(*ast.FunctionCall); ok {
						if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
							if id, ok := member.Object.(*ast.Identifier); ok && (id.Name == "Feed" || id.Name == "Clone" || id.Name == "Edit") {
								max := 0
								if id.Name == "Feed" && (tc.name == "qualified_generic" || tc.name == "explicit_generic") {
									max = 1
								}
								if len(call.TypeArguments) > max {
									t.Fatalf("receiver leaked into source type arguments: %v", call.TypeArguments)
								}
							}
						}
					}
					return true
				})
			}
		})
	}
}
