package graal

import "testing"

func TestCapturedDictionaryMethodsMany(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.declaration.methods_many\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Pair A B{left:A,right:B};struct Wrap T:Valued{item:T};methods Wrap T{fn first(self:Self){Box{item:self.item,call:fn<U>(value:U)->i64{self.item.value()}}};fn second(self:Self){Box{item:self.item,call:fn<U>(value:U)->i64{self.item.value()+100_i64}}}};fn make(){state:=Wrap{item:Item{n:7_i64}};Pair{left:state.first(),right:state.second()}}\")or{e=>raise e};dynimport dictionary.declaration.methods_many.{make};box:=make();left:=box.left;right:=box.right;print(left.call(7_i64));print(right.call(\"other\"));left.item.n=11_i64;print(right.call(false));print(left.call(true))}\n", "7\n107\n111\n11\n", true)
}

func TestCapturedDictionaryOverloadedFactory(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.declaration.overloaded_factory\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Pair A B{left:A,right:B};fn factory<T:Valued>(seed:T){Box{item:seed,call:fn<U>(value:U)->i64{seed.value()}}};fn factory<T:Valued>(items:Array T){seed:=items[0]or{e=>raise e};Box{item:seed,call:fn<U>(value:U)->i64{seed.value()+100_i64}}};fn make(){Pair{left:factory(Item{n:7_i64}),right:factory([Item{n:8_i64}])}}\")or{e=>raise e};dynimport dictionary.declaration.overloaded_factory.{make};box:=make();print(box.left.call(7_i64));print(box.right.call(\"other\"));box.left.item.n=11_i64;print(box.left.call(false));print(box.right.call(true))}\n", "7\n108\n11\n108\n", true)
}

func TestCapturedDictionaryGeneration(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.declaration.generation\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Pair A B{left:A,right:B};fn factory<T:Valued>(seed:T){Box{item:seed,call:fn<U>(value:U)->i64{seed.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.declaration.generation.{make};box:=make();first:=box;p.def(\"fn factory<T:Valued>(seed:T){Box{item:seed,call:fn<U>(value:U)->i64{seed.value()+100_i64}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};second:=make();print(first.call(7_i64));print(second.call(\"other\"));first.item.n=11_i64;print(first.call(false));second.item.n=13_i64;print(second.call(true))}\n", "7\n107\n11\n113\n", true)
}
