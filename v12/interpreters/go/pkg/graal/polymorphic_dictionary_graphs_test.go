package graal

import "testing"

func TestCapturedDictionaryDependency(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.dependency\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};interface Counted{fn number(self:Self)->i64};impl<T:Valued> Counted for T{fn number(self:Self)->i64{self.value()}};fn factory<T:Counted>(seed:T){Box{item:seed,call:fn<U>(unused:U)->i64{seed.number()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.graph.dependency.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryNestedDependency(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.nested_dependency\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Wrap T{item:T};interface Counted{fn number(self:Self)->i64};impl<T:Valued> Counted for Wrap T{fn number(self:Self)->i64{self.item.value()}};fn factory<T:Counted>(state:T,seed:Item){Box{item:seed,call:fn<U>(unused:U)->i64{state.number()}}};fn make(){seed:=Item{n:7_i64};factory(Wrap{item:seed},seed)}\")or{e=>raise e};dynimport dictionary.graph.nested_dependency.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryComposite(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.composite\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};interface Tagged{fn tag(self:Self)->i64};private impl Tagged for Item{fn tag(self:Self)->i64{20_i64}};interface Both=Valued+Tagged\\nfn factory<T:Both>(seed:T){Box{item:seed,call:fn<U>(unused:U)->i64{seed.value()+seed.tag()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.graph.composite.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "27\n31\n11\n", true)
}

func TestCapturedDictionaryRecursiveNominal(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.recursive_nominal\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Node T{item:T,next:?Node T};fn factory<T:Valued>(seed:T){state:=Node{item:seed,next:Node{item:seed,next:nil}};Box{item:seed,call:fn<U>(unused:U)->i64{tail:=state.next or{state};tail.item.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.graph.recursive_nominal.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryMethodSelf(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.method_self\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Wrap T:Valued{item:T};methods Wrap T{fn build(self:Self){Box{item:self.item,call:fn<U>(unused:U)->i64{self.item.value()}}}};fn make(){state:=Wrap{item:Item{n:7_i64}};state.build()}\")or{e=>raise e};dynimport dictionary.graph.method_self.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryUnionTarget(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.union_target\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item | i64{fn value(self:Self)->i64{self match{case item:Item=>item.n,case n:i64=>n}}};struct Box F{call:F};fn factory<T:Valued>(seed:T){Box{call:fn<U>(unused:U)->i64{seed.value()}}};item:=Item{n:7_i64};fn change()->void{item.n=11_i64};fn make(){either:Item | i64:=item;factory(either)}\")or{e=>raise e};dynimport dictionary.graph.union_target.{make,change};box:=make();print(box.call(7_i64));change();print(box.call(\"other\"))}\n", "7\n11\n", true)
}

func TestCapturedDictionaryErrorResult(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.graph.error_result\")or{e=>raise e};p.def(\"struct Problem{code:i32};impl Error for Problem{fn message(self:Self)->String{`code ${self.code}`};fn cause(self:Self)->?Error{nil}};interface Valued{fn value(self:Self)->i64};impl Valued for Problem{fn value(self:Self)->i64{self.code as i64}};struct Box F{call:F,item:Problem};fn factory<T:Error+Valued>(seed:T){Box{item:seed,call:fn<U>(value:U)->!void{seed}}};fn make(){factory(Problem{code:17})}\")or{e=>raise e};dynimport dictionary.graph.error_result.{make};box:=make();result:=box.call(7_i64);print(result or{e=>e.message()});box.item.code=19;print(result or{e=>e.message()});print(box.call(\"other\")or{e=>e.message()})}\n", "code 17\ncode 19\ncode 19\n", true)
}
