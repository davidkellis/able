package graal

import (
	"strings"
	"testing"
)

func TestKernelArrayMetadataWrites(t *testing.T) {
	source := `fn width(v:i64)->String {"i64"}
fn width(v:i8)->String {"i8"}
fn source(a:Array i32)->Array i32 {print("receiver");a}
fn value()->i8 {print("rhs");3_i8}
fn main()->void {
 a:=[7,11];alias:=a
 print(width(source(a).length=value()));print(a.length);print(alias.allocated)
 a.write_slot(2,13);print(alias.read_slot(2))
 print(a.allocated=9);print(alias.allocated);print(alias.length)
 print(a.allocated=1);print(alias.allocated);print(alias.length)
 print(a.length=1);print(alias.length);print(alias.read_slot(0))
 a.push(17);print(alias.read_slot(1));print(alias.length)
 a.length=0;print(alias.length);print(alias.allocated)
}`
	runScopedSource(t, source, "rhs\nreceiver\ni64\n3\n4\n13\n9\n16\n3\n1\n16\n3\n1\n1\n7\n17\n2\n0\n16\n", false)
}

func TestKernelArrayMetadataNegativeWritesAreAtomic(t *testing.T) {
	source := `fn receiver(a:Array i32)->Array i32 {print("receiver");a}
fn negative()->i32 {print("rhs");-1}
fn main()->void {
 a:=[7,11];
 (receiver(a).length=negative()) rescue {case e:Error=>print(e.message())}
 print(a.length);print(a.allocated);print(a.read_slot(1));
 (a.allocated=-1) rescue {case e:Error=>print(e.message())}
 print(a.length);print(a.allocated);print(a.read_slot(1));
}`
	runScopedSource(t, source, "rhs\nreceiver\narray length must be a non-negative integer\n2\n2\n11\narray capacity must be a non-negative integer\n2\n2\n11\n", false)
}

func TestKernelArrayMetadataNullableGrowth(t *testing.T) {
	source := `fn main()->void {
 a:Array(?i32):=[7,11];alias:=a;a.length=0;a.length=3
 print(alias.length);print(alias.allocated)
 for item in a {print(item)}
 b:Array(nil|void|bool):=[false,void,nil]
 b.length=1;b.length=4
 for item in b {print(item)}
}`
	runScopedSource(t, source, "3\n4\nnil\nnil\nnil\nfalse\nnil\nnil\nnil\n", false)
}

func TestKernelArrayMetadataWritePreservesNominalFields(t *testing.T) {
	runScopedSource(t, `struct Array{length:String,capacity:bool}
fn main()->void{a:=Array{length:"before",capacity:false};print(a.length="after");print(a.capacity=true);print(a.length)}`, "after\ntrue\nafter\n", false)
}

func TestKernelArrayMetadataWriteRejectsNarrowing(t *testing.T) {
	_, err := compileSource("metadata_narrow.able", []byte(`fn main()->void{a:=[1];n:=2_u64;a.length=n}`))
	if err == nil || !strings.Contains(err.Error(), "u64") {
		t.Fatalf("expected rejected implicit u64-to-i64 write: %v", err)
	}
}

func TestKernelArrayMetadataWriteCleanupAndPrefix(t *testing.T) {
	source := `fn main()->void {
 a:=[7,11];
 print(40+(a.length=1))
 print((a.length=2) ensure {print(a.length)})
 a.length=1 ensure {print(a.length)}
 print(a.length);
 ((a.length=-1) ensure {print("cleanup")}) rescue {case e:Error=>print(e.message())}
 print(a.length)
}`
	runScopedSource(t, source, "41\n2\n2\n2\n1\ncleanup\narray length must be a non-negative integer\n1\n", false)
}

func TestKernelArrayMetadataWritesThroughDynamicArray(t *testing.T) {
	source := `fn main()->void {
 p:=dyn.def_package("array.metadata.writes")or{e=>raise e}
 p.def("fn make()->Array i32{[7,11]};fn shrink(a:Array i32)->i64{a.length=1}")or{e=>raise e}
 dynimport array.metadata.writes.{make,shrink}
 a:=make();alias:=a
 print(a.allocated=9);print(alias.allocated)
 print(shrink(a));print(alias.length);print(alias[0])
}`
	runScopedSource(t, source, "9\n16\n1\n1\n7\n", false)
}

func TestKernelArrayMetadataWriteFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/08_19_array_metadata_writes/main.able", "rhs\nreceiver\n1\n1\n7\n9\n16\n0\n16\n7\n3\n13\n17\n3\n4\nnil\nnil\nnil\narray length must be a non-negative integer\n3\narray capacity must be a non-negative integer\n16\n")
}

func TestKernelArrayMetadataDynamicFailuresAndFuture(t *testing.T) {
	source := `fn main()->void {
 p:=dyn.def_package("array.metadata.failures")or{e=>raise e}
 p.def("fn make()->Array i32{[7,11]}")or{e=>raise e}
 dynimport array.metadata.failures.{make}
 a:=make();alias:=a
 (a.length="wrong")rescue{case e:Error=>print(e.message())}
 (a.allocated=3_u64)rescue{case e:Error=>print(e.message())}
 print(alias.length);print(alias.allocated);
 (a.length=-1)rescue{case e:Error=>print(e.message())}
 h:=spawn do{1};print(a.length=h.value()!!);print(alias.length)
}`
	runScopedSource(t, source, "Typed pattern mismatch in assignment: expected i64, got String\nTyped pattern mismatch in assignment: expected i64, got u64\n2\n2\narray length must be a non-negative integer\n1\n1\n", false)
}
