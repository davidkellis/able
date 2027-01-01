package graal

import "testing"

func TestCapturedDictionaryPlain(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.plain\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){local:=seed;Box{item:seed,call:fn<U>(unused:U)->i64{local.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.plain.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryNestedNominal(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.nested_nominal\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Pair T{item:T};fn factory<T:Valued>(seed:T){state:=Pair{item:seed};Box{item:seed,call:fn<U>(unused:U)->i64{state.item.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.nested_nominal.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryBoundedNominal(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.bounded_nominal\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};struct Pair T:Valued{item:T};fn factory<T:Valued>(seed:T){state:=Pair{item:seed};Box{item:seed,call:fn<U>(unused:U)->i64{state.item.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.bounded_nominal.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryArray(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.array\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){state:Array T:=[seed];Box{item:seed,call:fn<U>(unused:U)->i64{item:=state[0]or{e=>raise e};item.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.array.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryOption(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.option\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){state:?T:=seed;Box{item:seed,call:fn<U>(unused:U)->i64{state match{case item:T=>item.value(),case nil=>-1_i64}}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.option.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryNamedUnion(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.named_union\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};\\nunion Maybe T = nil | T\\nfn factory<T:Valued>(seed:T){state:Maybe T:=seed;Box{item:seed,call:fn<U>(unused:U)->i64{state match{case item:T=>item.value(),case nil=>-1_i64}}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.named_union.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryCallable(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.callable\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){callback:=fn(value:T)->T{value};Box{item:seed,call:fn<U>(unused:U)->i64{callback(seed).value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.callable.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryFuture(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.future\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){task:Future T:=spawn do{seed};Box{item:seed,call:fn<U>(unused:U)->i64{item:T:=task.value()!!;item.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.future.{make};box:=make();print(box.call(7_i64));box.item.n=11_i64;print(box.call(\"other\"));print(box.item.n)}\n", "7\n11\n11\n", true)
}

func TestCapturedDictionaryGenericImpl(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.generic_impl\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};impl<T> Valued for T{fn value(self:Self)->i64{7_i64}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){local:=seed;Box{item:seed,call:fn<U>(unused:U)->i64{local.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.generic_impl.{make};box:=make();print(box.call(7_i64));print(box.call(\"other\"))}\n", "7\n7\n", true)
}

func TestCapturedDictionaryGenericMethod(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.generic_method\")or{e=>raise e};p.def(\"interface Echo{fn echo<U>(self:Self,value:U)->U};struct Item{n:i64};private impl Echo for Item{fn echo<U>(self:Self,value:U)->U{value}};struct Box F{call:F};fn factory<T:Echo>(seed:T){Box{call:fn<U>(value:U)->U{seed.echo<U>(value)}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.capture.generic_method.{make};box:=make();print(box.call(7_i64));print(box.call(\"other\"));print(box.call(false))}\n", "7\nother\nfalse\n", true)
}

func TestCapturedDictionaryInterfaceResult(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.capture.interface_result\")or{e=>raise e};p.def(\"interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F,item:Item};fn factory<T:Valued>(seed:T){Box{item:seed,call:fn<U>(value:U)->Valued{seed}}};fn make(){factory(Item{n:7_i64})};fn read(view:Valued)->i64{view.value()}\")or{e=>raise e};dynimport dictionary.capture.interface_result.{make,read};box:=make();first:=box.call(7_i64);print(read(first));box.item.n=11_i64;print(read(first));print(read(box.call(\"other\")))}\n", "7\n11\n11\n", true)
}
