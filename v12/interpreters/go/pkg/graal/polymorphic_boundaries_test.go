package graal

import "testing"

func TestPolymorphicValueOpenArgumentProfiles(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_profiles", "", `struct Holder F{call:F};fn identity<T>(value:T)->T{value};fn make(){Holder{call:identity}}`,
		"make", `for source in ["7_i8","false","7_i8","void","nil"] {value:=dyn.eval(source)or{nil};print(box.call(value))}`,
		"7\nfalse\n7\nvoid\nnil\n",
	}})
}

func TestPolymorphicValueRetainsProducerGeneration(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_generations", "", `struct Holder F{call:F};fn identity<T>(value:T)->String{"old"};fn make(){Holder{call:identity}}`,
		"make", `saved:=box.call;print(saved(7_i64));p.def("fn identity<T>(value:T)->String{\"new\"};fn make(){Holder{call:identity}}")or{e=>raise e};fresh:=make();print(fresh.call(7_i64));print(saved("text"));print(box.call(false))`,
		"old\nnew\nold\nold\n",
	}})
}

func TestPolymorphicValueOptionalTailAndConstraints(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"polymorphic_optional", "", `struct Holder F{call:F};fn choose<T>(value:T,other:?T)->T{other or{value}};fn make(){Holder{call:choose}}`,
			"make", `print(box.call<i64>(7));print(box.call<i64>(7,9));saved:=box.call;print(saved<String>("first"));print(saved<String>("first","second"))`, "7\n9\nfirst\nsecond\n"},
		{"polymorphic_constraint", "", `interface View{fn view(self:Self)->i64};struct Item{n:i64};impl View for Item{fn view(self:Self)->i64{self.n}};struct Holder F{call:F};fn consume<T:View>(value:T)->i64{value.view()};fn make(){Holder{call:consume}};fn item()->Item{Item{n:7_i64}}`,
			"make,item", `print(box.call(item()));do{print(box.call(7_i64))}rescue{case _:Error=>print("rejected")}`, "7\nrejected\n"},
	})
}

func TestPolymorphicValueSpawnBodyFailureAndHandle(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{
		{"polymorphic_raised", "", `struct Holder F{call:F};fn make(){Holder{call:fn<T>(value:T)->T{raise "body"}}}`, "make", `task:=spawn box.call<i64>(7);print("submitted");print(task.value()or{e=>text:String:=e.message();text.contains("body")})`, "submitted\ntrue\n"},
		{"polymorphic_handle", `import able.kernel.{Channel}`, `struct Holder F{call:F};fn identity<T>(value:T)->T{value};fn make(){Holder{call:identity}}`, "make", `gate:Channel i32:=Channel.new(1);task:Future i64:=spawn do{gate.receive();23_i64};copy:Future i64:=box.call<Future i64>(task);print("stored");gate.send(1);print(copy.value())`, "stored\n23\n"},
	})
}

func TestPolymorphicValueManySignaturesKeepCapturedState(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_many", "", `struct Holder F{call:F};fn make(){count:=0_i64;Holder{call:fn<T>(value:T)->T{count+=1_i64;print(count);value}}}`,
		"make", `for source in ["7_i8","7_i16","7_i32","7_i64","7_u8","7_u16","7_u32","7_u64","false","\"text\"","void","nil","7_i8"] {value:=dyn.eval(source)or{nil};print(box.call(value))}`,
		"1\n7\n2\n7\n3\n7\n4\n7\n5\n7\n6\n7\n7\n7\n8\n7\n9\nfalse\n10\ntext\n11\nvoid\n12\nnil\n13\n7\n",
	}})
}
