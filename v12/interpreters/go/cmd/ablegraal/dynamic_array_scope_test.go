package main

import "testing"

const ambiguousArraySize = `methods Array i64{fn size(self:Self)->i64{11_i64}};fn size(a:Array i64)->i64{22_i64}`
const ambiguousArraySizeArgument = `methods Array i64{fn size(self:Self,value:i64)->i64{value}};fn size(a:Array i64,value:i64)->i64{value}`

func TestDynamicArrayScopedAmbiguity(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"ordinary", ambiguousArraySize, "", `do{a.size();print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "true\n"},
		{"bound", ambiguousArraySize, "", `do{saved:=a.size;print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "true\n"},
		{"safe", ambiguousArraySize, "", `do{a?.size();print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "true\n"},
		{"safe_nil", ambiguousArraySize, "", `a=dyn.eval("nil")or{nil};print(a?.size()or{"nil"})`, "nil\n"},
		{"spawn", ambiguousArraySize, "", `do{task:=spawn a.size();print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "true\n"},
		{"spawn_safe", ambiguousArraySize, "", `do{task:=spawn a?.size();print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "true\n"},
		{"spawn_safe_nil", ambiguousArraySize, "", `a=dyn.eval("nil")or{nil};task:=spawn a?.size();print(task.value()or{"nil"})`, "nil\n"},
		{"argument", ambiguousArraySizeArgument, "", `do{a.size(do{print("argument");7});print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "argument\ntrue\n"},
		{"spawn_argument", ambiguousArraySizeArgument, "", `do{task:=spawn a.size(do{print("argument");7});print("wrong")}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "argument\ntrue\n"},
		{"argument_raise", ambiguousArraySizeArgument, "", `do{a.size(do{raise "argument failure";7});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument failure\n"},
		{"spawn_argument_raise", ambiguousArraySizeArgument, "", `do{task:=spawn a.size(do{raise "argument failure";7});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument failure\n"},
		{"argument_return", ambiguousArraySizeArgument, "", `a.size(do{print("return");return;7});print("wrong")`, "return\n"},
		{"operand_prefix", ambiguousArraySizeArgument, "", `do{print(100_i64+a.size(do{print("argument");7}))}rescue{case e:Error=>print(e.message().contains("ambiguous"))}`, "argument\ntrue\n"},
		{"stored_field", ambiguousArraySize, `struct Holder F{size:F};fn make(){Holder{size:fn()->i64{99_i64}}}`, `print(a.size());saved:=a.size;print(saved());task:=spawn a.size();print(task.value()or{e=>raise e})`, "99\n99\n99\n"},
		{"other_receiver", ambiguousArraySize, `fn make()->Array String{["text"]}`, `print(a.size());saved:=a.size;print(saved());task:=spawn a.size();print(task.value()or{e=>raise e})`, "1\n1\n1\n"},
	})
}
