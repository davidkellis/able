package graal

import "testing"

func TestCapturedDictionaryPrivateBare(t *testing.T) {
	runScopedSource(t, "fn main()->void{p:=dyn.def_package(\"dictionary.scope.private_bare\")or{e=>raise e};p.def(\"interface Valued {fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item {fn value(self:Self)->i64{self.n}};struct Box F{call:F};fn factory<T:Valued>(seed:T){Box{call:fn<U>(unused:U)->i64{seed.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.scope.private_bare.{make};box:=make();print(box.call(7_i64));print(box.call(\"other\"))}\n", "7\n7\n", true)
}

func TestCapturedDictionaryPrivateShadow(t *testing.T) {
	runScopedSource(t, "fn value<T>(self:T)->i64{900_i64};fn main()->void{p:=dyn.def_package(\"dictionary.scope.private_shadow\")or{e=>raise e};p.def(\"interface Valued {fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item {fn value(self:Self)->i64{self.n}};struct Box F{call:F};fn factory<T:Valued>(seed:T){Box{call:fn<U>(unused:U)->i64{seed.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.scope.private_shadow.{make};box:=make();print(box.call(7_i64));print(box.call(\"other\"))}\n", "7\n7\n", true)
}

func TestCapturedDictionaryPublicShadow(t *testing.T) {
	runScopedSource(t, "fn value<T>(self:T)->i64{900_i64};fn main()->void{p:=dyn.def_package(\"dictionary.scope.public_shadow\")or{e=>raise e};p.def(\"interface Valued {fn value(self:Self)->i64};struct Item{n:i64};impl Valued for Item {fn value(self:Self)->i64{self.n}};struct Box F{call:F};fn factory<T:Valued>(seed:T){Box{call:fn<U>(unused:U)->i64{seed.value()}}};fn make(){factory(Item{n:7_i64})}\")or{e=>raise e};dynimport dictionary.scope.public_shadow.{make};box:=make();print(box.call(7_i64));print(box.call(\"other\"))}\n", "7\n7\n", true)
}

func TestCapturedDictionaryStaticProducer(t *testing.T) {
	runScopedSource(t, "interface Valued {fn value(self:Self)->i64}\nstruct Item{n:i64}\nprivate impl Valued for Item {fn value(self:Self)->i64{self.n}}\nstruct Box F{call:F}\nfn factory<T:Valued>(seed:T){Box{call:fn<U>(unused:U)->i64{seed.value()}}}\nfn main()->void{\n h:=__able_channel_new(1)\n __able_channel_send(h,factory(Item{n:7_i64}))\n p:=dyn.def_package(\"dictionary.static.consumer\")or{e=>raise e}\n p.def(\"fn consume(h:i64)->void{value:=__able_channel_receive(h)or{e=>raise e};print(value.call(7_i64));print(value.call(\\\"text\\\"));void}\")or{e=>raise e}\n dynimport dictionary.static.consumer.{consume}\n consume(h)\n}\n", "7\n7\n", true)
}

func TestCapturedDictionaryCallerPreparation(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{"captured_preparation", "",
		`interface Valued{fn value(self:Self)->i64};struct Item{n:i64};private impl Valued for Item{fn value(self:Self)->i64{self.n}};struct Box F{call:F};fn factory<T:Valued>(seed:T){Box{call:fn<U>(value:U)->U{print(seed.value());value}}};fn make(){factory(Item{n:7_i64})}`,
		"make", `do{spawn box.call<i64>(do{print("argument");"wrong"});print("wrong")}rescue{case _:Error=>print("caller")};task:=spawn box.call<i64>(7);print(task.value());print(task.value())`, "argument\ncaller\n7\n7\n7\n"}})
}
