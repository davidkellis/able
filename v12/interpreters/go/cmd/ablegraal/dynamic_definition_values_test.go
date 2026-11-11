package main

import "testing"

func TestDynamicGenericRetainsDefinitionBindings(t *testing.T) {
	runDynamicGenericTests(t, []dynamicGenericTest{
		{"generic_definition", "", `struct Box T{value:T};Factory:=Box;methods Box T{fn from(value:T)->Box T{Box{value}}};fn identity<T>(value:T)->T{copy:=Factory;copy.from(value).value}`, `print(identity(7_i64));print(identity("text"))`, "7\ntext\n"},
		{"concrete_definition", "", `struct Item{value:i64};Factory:=Item;methods Item{fn from(value:i64)->Item{Item{value}}};fn identity<T>(value:T)->i64{copy:=Factory;copy.from(7_i64).value}`, `print(identity(false));print(identity("text"))`, "7\n7\n"},
		{"union_definition", "", `union Choice T = nil | T
Factory:=Choice
methods Choice T{fn some(value:T)->Self{value}}
fn identity<T>(value:T)->T{copy:=Factory;copy.some(value)or{raise "missing"}}`, `print(identity(7_i64));print(identity("text"))`, "7\ntext\n"},
		{"interface_definition", "", `interface View T{fn get(self:Self)->T};Definition:=View;fn identity<T>(value:T)->T{value}`, `print(identity(7_i64));print(identity("text"))`, "7\ntext\n"},
		{"kernel_definition", "", `import able.kernel.{Mutex::KernelMutex};Factory:=KernelMutex;fn identity<T>(value:T)->T{copy:=Factory;lock:=copy.new();lock.lock();lock.unlock();value}`, `print(identity(7_i64));print(identity(false))`, "7\nfalse\n"},
		{"definition_once", "", `struct Box T{value:T};Factory:=do{print("init");Box};methods Box T{fn from(value:T)->Box T{Box{value}}};fn identity<T>(value:T)->T{copy:=Factory;copy.from(value).value}`, `print(identity(7_i64));print(identity("text"));p.def("fn unrelated()->void{}")or{e=>raise e};print(identity(false))`, "init\n7\ntext\nfalse\n"},
	})
}

// get, first and last are kernel Array methods, available on a dynamic
// receiver as calls and as method values.
func TestDynamicCanonicalArrayMethodsRetainDefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void{
 p:=dyn.def_package("array.definition")or{e=>raise e}
 p.def("fn make()->Array i64{[7_i64,8_i64]}")or{e=>raise e}
 dynimport array.definition.{make}
 dynimport able.collections.array.{set,slice,push_all}
 a:=make();read:=a.get;print(read(0)or{0_i64});print(a.first()or{0_i64});print(a.last()or{0_i64})
 print(a.set(0,9_i64)==void);print(a.get(0)or{0_i64});print(a.get(9)==nil)
 print(a.set(9,3_i64)match{case _:Error=>true,case _=>false})
 b:=a.slice(0_u64,1_u64)or{e=>raise e};b[0]=11_i64
 print(a.get(0)or{0_i64});print(b.get(0)or{0_i64});a.push_all([12_i64]);print(a.size())
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "7\n7\n8\ntrue\n9\ntrue\ntrue\n9\n11\n3\n")
}

func TestDynamicCanonicalArrayCompletionValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.core.errors.{IndexError}
struct Problem{code:i64}
impl Error for Problem{fn message(self:Self)->String{"payload"};fn cause(self:Self)->?Error{nil}}
fn main()->void{
 dynimport able.collections.array.{set}
 a:Array ?bool:=[true]
 set(a,0,nil)or{raise "wrong"};print("after nil");print(a.get(0)==nil)
 set(a,0,false)or{raise "wrong"};print(a.get(0)or{true})
 errors:Array Error:=[Problem{code:7_i64}];issue:=Problem{code:19_i64}
 print(set(errors,0,issue)==void);issue.code=23_i64
 print(errors.get(0)or{e=>e match{case p:Problem=>p.code,case _=>0_i64}})
 print(set(a,9,nil)or{e=>e.message()})
 failure: !void := set(a, 9, nil)
 failure or { e => e match {
   case ix: IndexError => { print(ix.index); print(ix.length) },
   case _ => { raise "wrong error" }
 } }
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "after nil\ntrue\nfalse\ntrue\n23\nindex 9 out of bounds for length 1\n9\n1\n")
}

func TestDynamicCanonicalCompletionContinuesAfterPropagation(t *testing.T) {
	source := `fn install(items:Array i64)->!void{
 dynimport able.collections.array.{set}
 set(items,0,9_i64)!
 print("continued")
 void
}
fn main()->void{
 items:Array i64:=[7_i64]
 install(items)or{e=>raise e}
 print(items[0]or{e=>raise e})
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "continued\n9\n")
}

func TestDynamicCanonicalArrayRetainsFutureHandle(t *testing.T) {
	source := `import able.kernel.{Channel}
fn main()->void{
 dynimport able.collections.array.{set}
 gate:Channel i32:=Channel.new(1)
 pending:Future i64:=spawn do{gate.receive();7_i64}
 items:Array(Future i64):=[pending]
 print(set(items,0,pending)==void);print("stored");gate.send(1)
 copy:Future i64:=items.get(0)or{e=>raise e}
 print(copy.value()or{e=>raise e})
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "true\nstored\n7\n")
}

func TestDynamicDefinitionBindingsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_42_dynamic_definition_bindings/main.able", "init\n7\ntext\nfalse\n7\ncontinued\n9\ntrue\nfalse\ntrue\n23\n9\n1\ntrue\nstored\n7\n")
}
