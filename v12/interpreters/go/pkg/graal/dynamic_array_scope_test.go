package graal

import "testing"

// A free function named at the call site wins an equally specific inherent
// method (§9.4 step 3).
const namedArraySize = `methods Array i64{fn size(self:Self)->i64{11_i64}};fn size(a:Array i64)->i64{22_i64}`
const namedArraySizeArgument = `methods Array i64{fn size(self:Self,value:i64)->i64{value}};fn size(a:Array i64,value:i64)->i64{value+100_i64}`

func TestDynamicArrayScopedNamedFunctionTie(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"ordinary", namedArraySize, "", `print(a.size())`, "22\n"},
		{"bound", namedArraySize, "", `saved:=a.size;print(saved())`, "22\n"},
		{"safe", namedArraySize, "", `print(a?.size()or{"nil"})`, "22\n"},
		{"safe_nil", namedArraySize, "", `a=dyn.eval("nil")or{nil};print(a?.size()or{"nil"})`, "nil\n"},
		{"spawn", namedArraySize, "", `task:=spawn a.size();print(task.value()or{e=>raise e})`, "22\n"},
		{"spawn_safe", namedArraySize, "", `task:=spawn a?.size();print(task.value()or{"nil"})`, "22\n"},
		{"spawn_safe_nil", namedArraySize, "", `a=dyn.eval("nil")or{nil};task:=spawn a?.size();print(task.value()or{"nil"})`, "nil\n"},
		{"argument", namedArraySizeArgument, "", `print(a.size(do{print("argument");7}))`, "argument\n107\n"},
		{"spawn_argument", namedArraySizeArgument, "", `task:=spawn a.size(do{print("argument");7});print(task.value()or{e=>raise e})`, "argument\n107\n"},
		{"argument_raise", namedArraySizeArgument, "", `do{a.size(do{raise "argument failure";7});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument failure\n"},
		{"spawn_argument_raise", namedArraySizeArgument, "", `do{task:=spawn a.size(do{raise "argument failure";7});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument failure\n"},
		{"argument_return", namedArraySizeArgument, "", `a.size(do{print("return");return;7});print("wrong")`, "return\n"},
		{"operand_prefix", namedArraySizeArgument, "", `print(100_i64+a.size(do{print("argument");7}))`, "argument\n207\n"},
		{"stored_field", namedArraySize, `struct Holder F{size:F};fn make(){Holder{size:fn()->i64{99_i64}}}`, `print(a.size());saved:=a.size;print(saved());task:=spawn a.size();print(task.value()or{e=>raise e})`, "99\n99\n99\n"},
		{"other_receiver", namedArraySize, `fn make()->Array String{["text"]}`, `print(a.size());saved:=a.size;print(saved());task:=spawn a.size();print(task.value()or{e=>raise e})`, "1\n1\n1\n"},
	})
}
