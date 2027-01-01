package graal

import (
	"strings"
	"testing"
)

func TestKernelArrayCapacityCountWidths(t *testing.T) {
	for _, argument := range []string{"0_u64", "0_i128", "9223372036854775808", "1.5"} {
		for _, expression := range []string{"a.reserve(" + argument + ")", "b:Array i32:=Array.with_capacity(" + argument + ")"} {
			_, err := compileSource("capacity_width.able", []byte(`fn main()->void{a:=[7];`+expression+`}`))
			if err == nil || strings.Contains(err.Error(), "parser:") {
				t.Fatalf("accepted invalid i64 count %s: %v", expression, err)
			}
		}
	}
	runScopedSource(t, `fn main()->void{a:Array i32:=Array.with_capacity(0_u32);a.reserve(4_i32);a.push(7);print(a.read_slot(0));print(a.allocated>=4)}`, "7\ntrue\n", false)
}

func TestKernelArrayCapacityContextsAndValues(t *testing.T) {
	source := `fn zero<T>()->T{0}
fn prepare(a:Array i32)->!void{a.reserve(9)!;print("continued");void}
fn main()->void{
 a:Array i32:=Array.with_capacity(zero());a.push(7);a.push(11);alias:=a
 prepare(a)or{e=>raise e};print(alias.length);print(alias.allocated>=9)
 before:=a.allocated;a.reserve(zero())or{raise "wrong"};print(alias.allocated==before)
 print(alias.read_slot(zero()));print(alias.read_slot(1))
 print(a[0]=19);print(alias.read_slot(0))
 h:=spawn do{3};b:Array i32:=Array.with_capacity(h.value()!!);print(b.allocated);print(b.length)
}`
	runScopedSource(t, source, "continued\n2\ntrue\ntrue\n7\n11\n19\n19\n3\n0\n", false)
}

func TestKernelArrayCapacityNegativeFailures(t *testing.T) {
	source := `fn receiver(a:Array i32)->Array i32{print("receiver");a}
fn count()->i32{print("count");-1}
fn main()->void{
 a:=[7,11];before:=a.allocated
 (do{receiver(a).reserve(count())}or{print("wrong")})rescue{case _:Error=>print("reserve failed")}
 (do{a.reserve(-2147483648_i32)}ensure{print("cleanup")})rescue{case _:Error=>print("minimum failed")}
 do{b:Array i32:=Array.with_capacity(-1);print("wrong")}rescue{case _:Error=>print("construction failed")}
 print(a.length);print(a.allocated==before);print(a.read_slot(0));print(a.read_slot(1))
}`
	runScopedSource(t, source, "receiver\ncount\nreserve failed\ncleanup\nminimum failed\nconstruction failed\n2\ntrue\n7\n11\n", false)
}

func TestKernelArrayCapacityDynamicCallables(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"direct", "", "", `a.reserve(9)or{raise "wrong"};print(a.allocated>=9);print(a.len());print(a.read_slot(0))`, "true\n1\n7\n"},
		{"bound_partial", "", "", `reserve:=a.reserve;copy:=reserve;copy(8);partial:=reserve();partial(9);print(a.allocated>=9);before:=a.allocated;reserve(0);print(a.allocated==before);print(a.len())`, "true\ntrue\n1\n"},
		{"capture", "", "", `original:=a;reserve:=a.reserve;a=make();reserve(9);print(original.allocated>=9);print(a.allocated);print(original.read_slot(0))`, "true\n1\n7\n"},
		{"scoped", `fn reserve(a:Array i64,n:i32)->void{print("source")}`, "", `a.reserve(9);saved:=a.reserve;saved(9);print(a.allocated)`, "source\nsource\n1\n"},
	})
}

func TestKernelArrayCapacityDynamicFailuresAndFutures(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"failures", "", "", `saved:=a.reserve;do{saved(-1)}rescue{case _:Error=>print("negative")};do{saved(0_u64)}rescue{case _:Error=>print("width")};print(a.len());print(a.read_slot(0))`, "negative\nwidth\n1\n7\n"},
		{"safe", "", "", `missing:=dyn.eval("nil")or{nil};missing?.reserve(do{print("wrong");9});saved:=a?.reserve;saved(9);print(a.allocated>=9)`, "true\n"},
		{"spawn", "", "", `task:=spawn a.reserve(do{print("count");-1});print(task.value()or{e=>text:String:=e.message();text.contains("capacity")});do{bad:=spawn a.reserve(0_u64);print("submitted")}rescue{case _:Error=>print("caller")};print(a.len())`, "count\ntrue\ncaller\n1\n"},
		{"future_element", "", `fn make()->Array(Future i64){[]}`, `h:=spawn do{7_i64};a.push(h);a.reserve(9);saved:Future i64:=a.read_slot(0);print(saved.value()or{e=>raise e});print(a.len())`, "7\n1\n"},
	})
}

func TestKernelArrayCapacityKeepsNominalNames(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"nominal", "", `struct Array F{reserve:F};fn make(){Array{reserve:fn(n:i32)->String{"field"}}}`, `print(a.reserve(9));saved:=a.reserve;print(saved(9))`, "field\nfield\n"},
	})
}

func TestKernelArrayCapacitySharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_12_kernel_array_capacity/main.able", "continued\ntrue\n2\n7\n11\ntrue\nreserve failed\nconstruction failed\n2\ntrue\n7\n11\nfalse\ntrue\n19\n19\n")
}
