package graal

import (
	"strings"
	"testing"
)

func TestKernelArrayConstructorCallableContexts(t *testing.T) {
	source := `import able.kernel.{Array}
 fn allocator<T>()->(i64)->Array T{Array.with_capacity}
 fn main()->void{
  allocate:(i64)->Array i32:=Array.with_capacity;copy:=allocate
  a:=copy(3);a.push(7);b:=allocate(1);print(a.allocated);print(a.len());print(b.len())
  empty:()->Array i32:=Array.new;c:=empty();print(c.allocated);print(c.len())
  bytes:(i64)->Array u8:=allocator();d:=bytes(2);d.push(255);print(d.read_slot(0))
 }`
	runScopedSource(t, source, "3\n1\n0\n0\n0\n255\n", false)
}

func TestKernelArrayConstructorSpawnContextAndFailures(t *testing.T) {
	source := `import able.kernel.{Array}
 fn count()->i32{print("count");3}
 fn main()->void{
  task:Future(Array i32):=spawn Array.with_capacity(count());a:=task.value()or{e=>raise e}
  print(a.allocated);print(a.len())
  empty:Future(Array i32):=spawn Array.new();print((empty.value()or{e=>raise e}).len())
  failed:Future(Array i32):=spawn Array.with_capacity(-1);print(failed.value()or{e=>text:String:=e.message();text.contains("capacity")})
  do{bad:Future(Array i32):=spawn Array.with_capacity(do{raise "argument";0});print("wrong")}rescue{case e:Error=>print(e.message())}
 }`
	runScopedSource(t, source, "count\n3\n0\n0\ntrue\nargument\n", false)
}

func TestKernelArrayConstructorOperandTransfers(t *testing.T) {
	source := `import able.kernel.{Array}
 fn make()->Array i32{Array.with_capacity(do{return [7];0})}
 fn done(a:Array i32)->i32{a.reserve(do{return 11;0});99}
 fn cleaned()->Array i32{do{Array.with_capacity(do{return [13];0})}ensure{print("cleanup")}}
	fn caller()->Array i32{task:Future(Array i32):=spawn Array.with_capacity(do{return [29];0});[0]}
	fn main()->void{
      print(make().read_slot(0));print(done([1]));print(cleaned().read_slot(0));print(caller().read_slot(0))
      escaped:=breakpoint 'done{a:Array i32:=Array.with_capacity(do{break 'done 23});99};print(escaped)
      n:=0;while n<2{n+=1;a:Array i32:=Array.with_capacity(do{continue});print("wrong")};print(n)
    }
 `
	runScopedSource(t, source, "7\n11\ncleanup\n13\n29\n23\n2\n", false)
}

func TestDynamicKernelArrayConstructorCallables(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"constructor_value", "", "import able.kernel.{Array}\nfn make()->(i64)->Array i64{Array.with_capacity}", `b:=a(3);b.push(7_i64);print(b.allocated);print(b.read_slot(0))`, "3\n7\n"},
		{"constructor_transfer", "", "import able.kernel.{Array}\nfn make()->Array i64{Array.with_capacity(do{return [11_i64];0})}", `print(a.read_slot(0))`, "11\n"},
	})
}

func TestKernelArrayConstructorSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_12_kernel_array_constructors/main.able", "3\n1\n7\n0\ncount\n3\n0\ntrue\n17\n")
}

func TestKernelArrayConstructorsPreserveCapturedStaticDictionaries(t *testing.T) {
	source := `import able.kernel.{Array}
 interface Factory{fn new()->Self;fn with_capacity(n:i32)->Self}
 impl Factory for Array i32{
  fn new()->Self{[41]}
  fn with_capacity(n:i32)->Self{[n+40]}
 }
 fn empty<T:Factory>()->T{T.new()}
 fn allocated<T:Factory>()->T{T.with_capacity(3)}
 fn main()->void{
  direct:Array i32:=Array.new();print(direct.len())
  print(empty<Array i32>().read_slot(0));print(allocated<Array i32>().read_slot(0))
 }`
	runScopedSource(t, source, "0\n41\n43\n", false)
}

func TestStaticFactoryCallableValuesUseNominalTargets(t *testing.T) {
	source := `struct Vessel T{value:T}
 methods Vessel T{fn make(value:T)->Vessel T{Vessel{value}}}
 type ByteVessel=Vessel u8
 fn factory<T>()->T->Vessel T{Vessel.make}
 fn main()->void{
  make:(u8)->Vessel u8:=Vessel.make;print(make(255).value)
  alias:(u8)->ByteVessel:=ByteVessel.make;print(alias(254).value)
  generic:(i64)->Vessel i64:=factory();print(generic(7_i64).value)
 }`
	runScopedSource(t, source, "255\n254\n7\n", false)
}

func TestKernelArrayConstructorCallableDiagnostics(t *testing.T) {
	for _, source := range []string{
		`import able.kernel.{Array};fn main()->void{f:(i32)->Array i32:=Array.with_capacity}`,
		`import able.kernel.{Array};fn main()->void{task:Future(Array i32):=spawn Array.with_capacity(0_u64)}`,
		`import able.kernel.{Array};fn main()->void{f:()->i32:=Array.new}`,
	} {
		_, err := compileSource("constructor_diagnostic.able", []byte(source))
		if err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid constructor context: %v", err)
		}
	}
}

func TestStaticFactoryCallablesPreserveCompleteCalls(t *testing.T) {
	source := `struct Factory
 methods Factory{fn make(n:i32)->(i32)->i32{fn(x:i32)->i32{n+x}}}
 fn main()->void{f:(i32)->i32:=Factory.make(3);print(f(4))}`
	runScopedSource(t, source, "7\n", false)
}

func TestKernelArrayConstructorFixedAliasesAndPartials(t *testing.T) {
	source := `import able.kernel.{Array}
 type Bytes=Array u8
 struct Vessel T{first:T,second:T}
 methods Vessel T{fn pair(first:T,second:T)->Self{Vessel{first,second}}}
 type ByteVessel=Vessel u8
 fn main()->void{
  allocate:=Bytes.with_capacity;a:=allocate(3);a.push(255);print(a.read_slot(0))
  empty:=Bytes.new;print(empty().len())
  deferred:(i64)->Array i32:=Array.with_capacity();print(deferred(4).allocated)
  pair:(u8)->ByteVessel:=ByteVessel.pair(7_u8);print(pair(9_u8).first);print(pair(9_u8).second)
 }`
	runScopedSource(t, source, "255\n0\n4\n7\n9\n", false)
}
