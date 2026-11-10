package main

import (
	"strconv"
	"testing"
)

type dynamicArrayTest struct{ name, head, declaration, body, want string }

func runDynamicArrayTests(t *testing.T, cases []dynamicArrayTest) {
	t.Helper()
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			declaration := tc.declaration
			if declaration == "" {
				declaration = `fn make()->Array i64{[7_i64]}`
			}
			source := tc.head + `
fn main()->void{
 p:=dyn.def_package("array.members.tests")or{e=>raise e}
 p.def(` + strconv.Quote(declaration) + `)or{e=>raise e}
 dynimport array.members.tests.{make}
 a:=make()
 ` + tc.body + `
}`
			if got := runJar(t, graalJava(t), compileJar(t, "array_member_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("output %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDynamicArrayMembers(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"direct", "", "", `print(a.size());a.push(8);print(a.pop()or{e=>raise e});print(a.is_empty());a.clear();print(a.is_empty());print(a.pop()or{"empty"})`, "1\n8\nfalse\ntrue\nempty\n"},
		{"bound", "", "", `count:=a.size;append:=a.push;take:=a.pop;print(count());append(8);print(count());print(take()or{e=>raise e})`, "1\n2\n8\n"},
		{"aliases", "", "", `same:=a;copy:=a.clone_shallow();a.push(8);print(same.size());print(copy.size());copy[0]=9_i64;print(a[0]or{e=>raise e});print(copy[0]or{e=>raise e})`, "2\n1\n7\n9\n"},
		{"widths", "", "", `print(a.size()match{case _:u64=>true,case _=>false});print(a.len()match{case _:i32=>true,case _=>false})`, "true\ntrue\n"},
	})
}

func TestDynamicArrayCompletionValues(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"nil", "", `fn make()->Array ?bool{[]}`, `a.push(nil)or{raise "wrong"};print("after");a.push(false);print(a.pop()or{true});print(a.pop()or{"nil"});print(a.size())`, "after\nfalse\nnil\n0\n"},
		{"error", `struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"payload"};fn cause(self:Self)->?Error{nil}}`, `fn make()->Array Error{[]}`, `e:=Issue{code:47_i64};a.push(e)or{raise "write failed"};print(a.size());print(a.pop()or{e=>e.message()})`, "1\npayload\n"},
		{"future", "", `fn make()->Array(Future i64){[]}`, `inner:=spawn do{7_i64};a.push(inner);saved:Future i64:=a.pop()or{e=>raise e};print(saved.value()or{e=>raise e});print(saved.status()match{case Resolved=>true,case _=>false})`, "7\ntrue\n"},
	})
}

func TestDynamicArrayCallableBoundaries(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"typed_bound", "", "", `typed:Array i64:=a;append:=typed.push;count:=typed.size;append(8_i64);print(count());partial:=typed.push();partial(9_i64);print(count())`, "2\n3\n"},
		{"partial", "", "", `append:=a.push();append(8);print(a.size())`, "2\n"},
		{"safe", "", "", `missing:=dyn.eval("nil")or{nil};missing?.push(do{print("wrong");8});append:=a?.push;append(8);print(a.size())`, "2\n"},
		{"scoped", `fn size(a:Array i64)->i64{99_i64}`, "", `print(a.size());saved:=a.size;print(saved());task:=spawn a.size();print(task.value()or{e=>raise e})`, "99\n99\n99\n"},
	})
}

func TestDynamicArrayTaskPreparation(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"spawn", "", "", `task:=spawn a.push(do{print("argument");8});task.value()or{e=>raise e};print(a.size());take:=a.pop;result:=spawn take();print(result.value()or{e=>raise e})`, "argument\n2\n8\n"},
		{"receiver_capture", "", "", `original:=a;append:=a.push;a=make();append(8);print(original.size());print(a.size())`, "2\n1\n"},
		{"wrong_argument", "", "", `do{task:=spawn a.push("wrong");print("submitted")}rescue{case _:Error=>print("caller")};print(a.size())`, "caller\n1\n"},
	})
}

func TestDynamicArrayNativeScope(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"unimported", "", "", `do{a.first()}rescue{case _:Error=>print("first needs import")};do{a.push_all([9_i64])}rescue{case _:Error=>print("push_all needs import")};print(a.size())`, "first needs import\npush_all needs import\n1\n"},
		{"nominal", "", `struct Array F{size:F};fn make(){Array{size:fn()->String{"field"}}}`, `print(a.size())`, "field\n"},
		{"narrow", "", `fn make()->Array u8{[]}`, `a.push(2);print((a.pop()or{e=>raise e})match{case _:u8=>true,case _=>false});do{a.push(300);print("wrong")}rescue{case _:Error=>print("overflow")};print(a.size())`, "true\noverflow\n0\n"},
	})
}

func TestDynamicArrayMembersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_41_dynamic_array_members/main.able", "1\n2\n8\n1\n7\n9\nargument\n2\nfalse\n0\n")
}

func TestDynamicArrayMemberCache(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"field_collision", "", "", `for source in ["[7_i64]","struct Holder F{size:F};Holder{size:fn()->i64{99_i64}}","[8_i64]"]{a=dyn.eval(source)or{e=>raise e};count:=a.size;print(count())}`, "1\n99\n1\n"},
		{"nil", "", "", `for source in ["[7_i64]","nil","[8_i64]"]{a=dyn.eval(source)or{nil};print(a?.size()or{"nil"})}`, "1\nnil\n1\n"},
		{"many_views", "", "", `for source in ["[1_i8]","[1_u8]","[1_i16]","[1_u16]","[1_i32]","[1_u32]","[1_i64]","[1_u64]","[1.0_f32]","[1.0_f64]","[1_i8]"]{a=dyn.eval(source)or{e=>raise e};count:=a.size;print(count())}`, "1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n1\n"},
	})
}

func TestDynamicArrayOriginGuards(t *testing.T) {
	runDynamicArrayTests(t, []dynamicArrayTest{
		{"callback", "", "", `count:=a.size;for unused in [true]{count=fn()->i64{99_i64}};print(count())`, "99\n"},
		{"other_receiver", "", "", `count:=a.size;other:=a.clone_shallow();other.push(8);for unused in [true]{count=other.size};print(count())`, "2\n"},
		{"other_method", "", "", `count:=a.size;for unused in [true]{count=a.len};print(count()match{case _:i32=>true,case _=>false})`, "true\n"},
		{"receiver_once", "", "", `seen:=0_i64;source:=fn(){seen+=1_i64;a};count:=source().size;print(seen);print(count());print(seen)`, "1\n1\n1\n"},
		{"argument_replaces_callee", "", "", `append:=a.push;append(do{append=fn(value:i64)->void{print("callback")};8});print(a.size());append(9);print(a.size())`, "2\ncallback\n2\n"},
		{"nested_capture", "", "", `count:=a.size;callback:=fn(){count()};print(callback());a.push(8);print(callback())`, "1\n2\n"},
	})
}
