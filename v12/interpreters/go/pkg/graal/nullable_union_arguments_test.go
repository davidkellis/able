package graal

import "testing"

func TestNullableUnionFinalArguments(t *testing.T) {
	source := `type Tail = !nil
union Choice = Error | nil
type Nested = !(?String)
fn bare(tail:nil)->i32{1}
fn result(tail:!nil)->i32{2}
fn alias(tail:Tail)->i32{3}
fn explicit(tail:Error|nil)->i32{4}
fn named(tail:Choice)->i32{5}
fn nested(tail:Nested)->i32{6}
fn generic<T>(value:T,tail:!nil)->T{value}
fn main(){print(bare());print(result());print(alias());print(explicit());print(named());print(nested());print(generic(7))}`
	runScopedSource(t, source, "1\n2\n3\n4\n5\n6\n7\n", false)
}

func TestNullableUnionCallableAndSpawnArguments(t *testing.T) {
	source := `type Tail = !nil
struct Box
methods Box{fn check(self:Self,tail:Tail)->i32{7}}
fn value(n:i32,tail:Tail)->i32{n}
fn make()->(Tail)->i32{fn(tail:Tail)->i32{9}}
fn main(){b:=Box;print(b.check());bound:=b.check;print(bound())
print(make()());saved:=value;print(saved(11))
first:=spawn b.check();print(first.value()or{e=>raise e})
second:=spawn value(13);print(second.value()or{e=>raise e})
}`
	runScopedSource(t, source, "7\n7\n9\n11\n7\n13\n", false)
}

func TestNullableUnionDynamicArguments(t *testing.T) {
	source := `fn main(){p:=dyn.def_package("nullable.unions")or{e=>raise e}
p.def("type Tail=!nil;fn value(n:i32,tail:Tail)->i32{n};fn required(n:i32,tail:!i32)->i32{n}")or{e=>raise e}
dynimport nullable.unions.{value,required}
print(value(7));f:=spawn value(9);print(f.value()or{e=>raise e})
partial:=value();print(partial(11))
needed:=required(13);print(needed(15))
}`
	runScopedSource(t, source, "7\n9\n11\n13\n", false)
}

func TestNullableOwnerBoundArguments(t *testing.T) {
	source := `import able.kernel.{Array}
type Tail = !nil
struct Holder T{seed:T}
methods Holder T{fn check(self:Self,tail:T)->bool{tail==nil}}
fn main(){holder:=Holder Tail{seed:nil};print(holder.check())
a:Array ?String:=["kept"]
do{a.write_slot(-1);print("wrong")}rescue{case e:Error=>print(e.message())}
print(a.read_slot(0));print(a.write_slot(0)==void);print(a.read_slot(0)==nil)
a.push();print(a.len());print(a.read_slot(1)==nil)
}`
	runScopedSource(t, source, "true\narray index must be non-negative\nkept\ntrue\ntrue\n2\ntrue\n", false)
}

func TestNullableUnionDefaultValues(t *testing.T) {
	source := `type Tail = !nil
union Choice = Error | nil
fn bare(value:nil)->bool{value==nil}
fn result(value:!nil)->bool{value==nil}
fn named(value:Choice)->bool{value==nil}
fn callback()->Tail->bool{fn(value:Tail)->bool{value==nil}}
fn main(){print(bare());print(result());print(named());print(callback()())
p:=dyn.def_package("nullable.actual_values")or{e=>raise e}
p.def("fn check(value:!nil)->bool{value==nil}")or{e=>raise e}
dynimport nullable.actual_values.{check}
print(check());task:=spawn check();print(task.value()or{e=>raise e})
}`
	runScopedSource(t, source, "true\ntrue\ntrue\ntrue\ntrue\ntrue\n", false)
}
