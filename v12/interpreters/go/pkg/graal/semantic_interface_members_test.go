package graal

import "testing"

const openInterfaceProducer = `
interface Valued {
 fn value(self:Self)->i64
 fn add(self:Self,amount:i64)->i64
 fn twice(self:Self)->i64{self.value()+self.value()}
 fn copy(self:Self)->Self
 fn tag(self:Self,suffix:?String)->String
}
struct Item{n:i64}
private impl Valued for Item {
 fn value(self:Self)->i64{self.n}
 fn add(self:Self,amount:i64)->i64{self.n+=amount;self.n}
 fn copy(self:Self)->Self{Item{n:self.n}}
 fn tag(self:Self,suffix:?String)->String{suffix or {"none"}}
}
shared:=Item{n:7_i64}
fn make()->Valued{shared}
`

func checkOpenInterfaceMember(t *testing.T, name, producer, body, want string) {
	t.Helper()
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("interface_"+name, producer, body)
	got := runJar(t, graalJava(t), compileJar(t, "open_interface_"+name+".able", source))
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestOpenInterfaceMemberCapturedDictionary(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"direct", `view:=make();print(view.value());print(view.twice())`, "7\n14\n"},
		{"bound", `view:=make();read:=view.value;change:=view.add;print(change(4_i64));print(read());print(view.twice())`, "11\n11\n22\n"},
		{"snapshot", `view:=make();read:=view.value;view=view.copy();print(view.add(5_i64));print(read());print(view.value())`, "12\n7\n12\n"},
		{"self", `view:=make();copy:=view.copy;other:=copy();print(other.add(6_i64));print(view.value());print(other.copy().twice())`, "13\n7\n26\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkOpenInterfaceMember(t, tc.name, openInterfaceProducer, tc.body, tc.want) })
	}
}

func TestOpenInterfaceMemberCallContexts(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"nullable", `view:=make();tag:=view.tag;print(view.tag());print(tag());print(tag("tag"))`, "none\nnone\ntag\n"},
		{"safe", `view:=make();print(view?.value());print(view?.copy()?.twice())`, "7\n14\n"},
		{"spawn", `view:=make();task:=spawn view.add(do{print("prepare");3_i64});print(task.value()or{e=>raise e});print(view.value());print(task.value()or{e=>raise e})`, "prepare\n10\n10\n10\n"},
		{"bound_spawn", `view:=make();read:=view.value;task:=spawn read();print(task.value()or{e=>raise e})`, "7\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkOpenInterfaceMember(t, tc.name, openInterfaceProducer, tc.body, tc.want) })
	}
}

func TestOpenInterfaceMemberFailureOrder(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"arity", `view:=make();do{view.value(do{print("argument");1_i64})}rescue{case _:Error=>print("arity")}`, "argument\narity\n"},
		{"conversion", `view:=make();do{view.add(do{print("argument");"wrong"})}rescue{case _:Error=>print("type")};print(view.value())`, "argument\ntype\n7\n"},
		{"missing", `view:=make();do{view.missing(do{print("wrong");1_i64})}rescue{case _:Error=>print("missing")}`, "missing\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkOpenInterfaceMember(t, tc.name, openInterfaceProducer, tc.body, tc.want) })
	}
}

func TestOpenInterfaceMemberShapes(t *testing.T) {
	for _, tc := range []struct{ name, producer, body, want string }{
		{"parameterized", `interface Read T{fn read(self:Self)->T};struct Box T{item:T};private impl Read T for Box T{fn read(self:Self)->T{self.item}};fn make()->Read String{Box{item:"kept"}}`, `view:=make();read:=view.read;print(view.read());print(read())`, "kept\nkept\n"},
		{"inherited", `interface Parent for T{fn value(self:Self)->i64};interface Child for T:Parent{fn twice(self:Self)->i64{self.value()*2_i64}};struct Item{n:i64};private impl Parent for Item{fn value(self:Self)->i64{self.n}};private impl Child for Item{};fn make()->Child{Item{n:7_i64}}`, `view:=make();print(view.value());print(view.twice())`, "7\n14\n"},
		{"composite", `interface Left{fn left(self:Self)->i64};interface Right{fn right(self:Self)->i64};interface Both=Left+Right;struct Item{n:i64};private impl Left for Item{fn left(self:Self)->i64{self.n}};private impl Right for Item{fn right(self:Self)->i64{self.n+1_i64}};fn make()->Both{Item{n:7_i64}}`, `view:=make();print(view.left());print(view.right())`, "7\n8\n"},
		{"static_only", `interface Read{fn value(self:Self)->i64;fn same(self:Self,other:Self)->bool};struct Item;private impl Read for Item{fn value(self:Self)->i64{7_i64};fn same(self:Self,other:Self)->bool{true}};fn make()->Read{Item}`, `view:=make();print(view.value());do{view.same(view)}rescue{case _:Error=>print("static only")}`, "7\nstatic only\n"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkOpenInterfaceMember(t, "shape_"+tc.name, tc.producer, tc.body, tc.want) })
	}
}

func TestOpenInterfaceMemberReturnedValues(t *testing.T) {
	producer := `interface Values{fn complete(self:Self)->!void;fn empty(self:Self)->?i64;fn flag(self:Self)->bool;fn fail(self:Self)->!i64;fn boom(self:Self)->i64};struct Issue{code:i64};impl Error for Issue{fn message(self:Self)->String{"issue"};fn cause(self:Self)->?Error{nil}};struct Item{problem:Issue};private impl Values for Item{fn complete(self:Self)->!void{void};fn empty(self:Self)->?i64{nil};fn flag(self:Self)->bool{false};fn fail(self:Self)->!i64{self.problem};fn boom(self:Self)->i64{raise self.problem}};problem:=Issue{code:41_i64};fn make()->Values{Item{problem:problem}};fn code()->i64{problem.code}`
	body := `dynimport index.interface_results.producer.{code};view:=make();print(view.complete()or{print("wrong");nil});print(view.empty()or{13_i64});print(view.flag()or{true});error:=view.fail()or{e=>e};print(error.message());error.value.code=43_i64;print(code());do{view.boom()or{print("wrong")}}rescue{case e:Error=>print(e.message())}`
	checkOpenInterfaceMember(t, "results", producer, body, "void\n13\nfalse\nissue\n43\nissue\n")
}

func TestOpenInterfaceMemberRetainsReplacedProducer(t *testing.T) {
	body := `view:=make();read:=view.value;p:=dyn.package("index.interface_replace.producer")or{e=>raise e};p.def("fn make()->Valued{Item{n:19_i64}}")or{e=>raise e};print(make().value());print(read());print(view.copy().twice())`
	checkOpenInterfaceMember(t, "replace", openInterfaceProducer, body, "19\n7\n14\n")
}

func TestOpenInterfaceMemberSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_48_open_interface_members/main.able", "7\n11\n11\n22\n13\n11\nnone\ntag\n11\n11\n19\n11\n")
}
