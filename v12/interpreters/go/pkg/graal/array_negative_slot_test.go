package graal

import "testing"

func TestKernelArrayNegativeSlots(t *testing.T) {
	for _, tc := range []struct{ name, typ, value string }{
		{"integer", "i64", "7_i64"},
		{"float", "f64", "1.5"},
		{"wide", "u128", "18446744073709551616_u128"},
		{"optional", "?String", `"kept"`},
		{"nominal", "Box", "Box{value:7_i64}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `import able.kernel.{Array}
struct Box{value:i64}
fn main(){a:Array ` + tc.typ + `:=[` + tc.value + `]
do{a.read_slot(-1);print("wrong")}rescue{case e:Error=>print(e.message())}
do{a.write_slot(-2147483648_i32,` + tc.value + `);print("wrong")}rescue{case e:Error=>print(e.message())}
print(a.len());print(a.read_slot(0)==` + tc.value + `)}`
			// Nominal equality requires Eq. Validate the original field instead.
			if tc.name == "nominal" {
				source = `import able.kernel.{Array}
struct Box{value:i64}
fn main(){a:Array Box:=[Box{value:7_i64}]
do{a.read_slot(-1);print("wrong")}rescue{case e:Error=>print(e.message())}
do{a.write_slot(-2147483648_i32,Box{value:9_i64});print("wrong")}rescue{case e:Error=>print(e.message())}
print(a.len());print(a.read_slot(0).value==7_i64)}`
			}
			runScopedSource(t, source, "array index must be non-negative\narray index must be non-negative\n1\ntrue\n", false)
		})
	}
}

func TestKernelArrayNegativeSlotCallableContexts(t *testing.T) {
	source := `import able.kernel.{Array}
fn event(n:i32)->i32{print(n);n}
fn main(){a:Array i64:=[7_i64];reader:=a.read_slot;writer:=a.write_slot(-1)
do{reader(event(-1));print("wrong")}rescue{case _:Error=>print("bound read")}
do{writer(do{print("value");9_i64});print("wrong")}rescue{case _:Error=>print("partial write")}
b:?Array i64:=a
do{b?.write_slot(event(-1),9_i64);print("wrong")}rescue{case _:Error=>print("safe write")}
task:=spawn a.write_slot(event(-1),9_i64)
print(task.value()or{e=>text:String:=e.message();text.contains("non-negative")})
print(a.len());print(a.read_slot(0))
}`
	runScopedSource(t, source, "-1\nbound read\nvalue\npartial write\n-1\nsafe write\n-1\ntrue\n1\n7\n", false)
}

func TestKernelArrayNegativeSlotsDynamic(t *testing.T) {
	source := `import able.kernel.{Array}
fn main(){p:=dyn.def_package("negative.slots")or{e=>raise e}
p.def("import able.kernel.{Array};fn make()->Array ?String{[\"kept\"]}")or{e=>raise e}
dynimport negative.slots.{make};a:=make()
do{a.read_slot(-1);print("wrong")}rescue{case e:Error=>print(e.message())}
do{a.write_slot(-1,"wrong");print("wrong")}rescue{case e:Error=>print(e.message())}
print(a.len());print(a.read_slot(0));print(a.read_slot(1)==nil)
}`
	runScopedSource(t, source, "array index must be non-negative\narray index must be non-negative\n1\nkept\ntrue\n", false)
}
