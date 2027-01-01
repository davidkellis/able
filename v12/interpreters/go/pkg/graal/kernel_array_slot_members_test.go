package graal

import (
	"strings"
	"testing"
)

func TestKernelArraySlotIndexContract(t *testing.T) {
	for _, method := range []string{"read_slot", "write_slot"} {
		for _, index := range []string{"0_u64", "0_i128", "9223372036854775808"} {
			args := index
			if method == "write_slot" {
				args += ",7"
			}
			_, err := compileSource("slot_index.able", []byte(`fn main()->void{a:=[7];a.`+method+`(`+args+`)}`))
			if err == nil || strings.Contains(err.Error(), "parser:") {
				t.Fatalf("%s accepted invalid i64 index %s: %v", method, index, err)
			}
		}
	}
	runScopedSource(t, `fn main()->void{a:=[7];print(a.read_slot(0_u32));a.write_slot(0_i16,9);print(a.read_slot(0))}`, "7\n9\n", false)
}

func TestKernelArraySlotDynamicCallables(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"slots", "", "", `reader:=a.read_slot;writer:=a.write_slot;copy:=reader;writer(0_i8,9_i64);print(copy(0));partial:=writer(0);partial(11_i64);print(reader(0));read:=reader();print(read(0))`, "9\n11\n11\n"},
		{"scope", `fn read_slot(a:Array i64,index:i32)->i64{99_i64}`, "", `print(a.read_slot(0));read:=a.read_slot;print(read(0))`, "99\n99\n"},
		{"safe", "", "", `missing:=dyn.eval("nil")or{nil};missing?.write_slot(do{print("wrong");0},7_i64);write:=a?.write_slot;write(0,9_i64);print(a.read_slot(0))`, "9\n"},
		{"capture", "", "", `original:=a;writer:=a.write_slot;a=make();writer(0,11_i64);print(original.read_slot(0));print(a.read_slot(0));typed:Array i64:=original;read:=typed.read_slot;print(read(0))`, "11\n7\n11\n"},
		{"nullable", "", `fn make()->Array ?bool{[false]}`, `write:=a.write_slot;write(0)or{raise "wrong"};print("after");print(a.read_slot(0)==nil);write(0,false);print(a.read_slot(0));write(0,nil)or{raise "wrong"};print("done")`, "after\ntrue\nfalse\ndone\n"},
	})
}

func TestKernelArraySlotDynamicFailures(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"order", "", "", `source:=fn(){print("receiver");a};do{source().write_slot(do{print("index");-1},do{print("value");9_i64})}or{print("wrong")}rescue{case e:Error=>print(e.message())};print(a.read_slot(0));print(a.len())`, "receiver\nindex\nvalue\narray index must be non-negative\n7\n1\n"},
		{"bound_failures", "", "", `read:=a.read_slot;write:=a.write_slot(-1);do{read(-1)}rescue{case e:Error=>print(e.message())};do{write(9_i64)}rescue{case e:Error=>print(e.message())};print(a.read_slot(0));print(a.len())`, "array index must be non-negative\narray index must be non-negative\n7\n1\n"},
		{"width", "", "", `read:=a.read_slot;write:=a.write_slot;do{read(0_u64);print("wrong")}rescue{case _:Error=>print("read width")};do{write(0_u64,9_i64);print("wrong")}rescue{case _:Error=>print("write width")};print(a.read_slot(0))`, "read width\nwrite width\n7\n"},
	})
}

func TestKernelArraySlotFutureElements(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"future", "", `fn make()->Array(Future i64){[]}`, `h:=spawn do{7_i64};write:=a.write_slot;write(0,h);read:=a.read_slot;saved:Future i64:=read(0);print(saved.value()or{e=>raise e});print(saved.status()match{case Resolved=>true,case _=>false})`, "7\ntrue\n"},
		{"spawn", "", "", `task:=spawn a.write_slot(do{print("index");-1},do{print("value");9_i64});print(task.value()or{e=>text:String:=e.message();text.contains("non-negative")});print(a.read_slot(0))`, "index\nvalue\ntrue\n7\n"},
	})
}

func TestKernelArraySlotErrorElements(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"error", `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"payload"};fn cause(self:Self)->?Error{nil}}`, `fn make()->Array Error{[]}`, `e:=Issue{code:47_i64};write:=a.write_slot;write(0,e)or{raise "write failed"};print("after");print(a.read_slot(0)or{err=>err.message()});print(a.read_slot(0)match{case item:Issue=>item.code,case _=>0_i64});print(a.len())`, "after\npayload\n47\n1\n"},
		{"nominal", "", `struct Array F{read_slot:F};fn make(){Array{read_slot:fn(index:i32)->String{"field"}}}`, `print(a.read_slot(0))`, "field\n"},
	})
}

func TestKernelArraySlotSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_12_kernel_array_slots/main.able", "9\n17\nreceiver\nindex\nvalue\narray index must be non-negative\narray index must be non-negative\n2\n9\n17\nafter nil\ntrue\nfalse\n19\n19\n")
}
