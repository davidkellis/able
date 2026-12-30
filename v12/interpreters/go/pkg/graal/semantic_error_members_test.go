package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

const openErrorProducer = `
struct Problem {code:i64}
impl Error for Problem {
 fn message(self:Self)->String{if self.code==43_i64{"changed"}else{"original"}}
 fn cause(self:Self)->?Error{nil}
}
problem:=Problem{code:41_i64}
fn make()->(()->!i64){fn()->!i64{problem}}
fn okay()->(()->!i64){fn()->!i64{7_i64}}
fn change()->void{problem.code=43_i64}
`

func TestSemanticErrorMembersAcrossOpenResults(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"retained", `f:=make();failure:=f()or{e=>e};print(failure.message());print(failure.cause()==nil);print(failure.value.code)`, "original\ntrue\n41\n"},
		{"bound", `dynimport index.error_members_bound.producer.{change};f:=make();failure:=f()or{e=>e};message:=failure.message;cause:=failure.cause;change();print(message());print(cause()==nil);print(failure.message());print(failure.value.code)`, "changed\ntrue\nchanged\n43\n"},
		{"safe", `f:=make();failure:=f()or{e=>e};print(failure?.message());print(failure.cause()?.message()or{"no cause"});print(failure?.value.code)`, "original\nno cause\n41\n"},
		{"spawned_bound", `f:=make();failure:=f()or{e=>e};message:=failure.message;task:=spawn message();print(task.value()or{e=>raise e})`, "original\n"},
		{"future_result", `f:=make();task:=spawn f();failure:=task.value()or{e=>e};print(failure.message());print(failure.value.code);print(task.status()match{case Resolved=>true,case _=>false})`, "original\n41\ntrue\n"},
		{"arity", `f:=make();failure:=f()or{e=>e};do{failure.message(do{print("argument");1_i64})}rescue{case _:Error=>print("arity")}`, "argument\narity\n"},
		{"missing", `f:=make();failure:=f()or{e=>e};do{failure.missing(do{print("wrong");1_i64})}rescue{case _:Error=>print("missing")}`, "missing\n"},
		{"success", `dynimport index.error_members_success.producer.{okay};f:=okay();value:=f()or{e=>e};print(value);do{value.message()}rescue{case _:Error=>print("not error")}`, "7\nnot error\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("error_members_"+tc.name, openErrorProducer, tc.body)
			if got := runJar(t, graalJava(t), compileJar(t, "error_members_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSemanticErrorMembersPreservePayloadFieldsAndCauses(t *testing.T) {
	for _, tc := range []struct{ name, producer, body, want string }{
		{"fields", `struct Problem{message:String,value:i64};impl Error for Problem{fn message(self:Self)->String{self.message};fn cause(self:Self)->?Error{nil}};struct Holder{error:Error,plain:Problem};fn make()->Holder{p:=Problem{message:"original",value:41_i64};Holder{error:p,plain:p}}`, `fn render(e:Error)->String{e.message()};box:=make();print(render(box.error));print(box.error.message);print(box.error.value);print(box.plain.message);print(box.plain.value)`, "original\noriginal\n41\noriginal\n41\n"},
		{"causes", openErrorProducer + `struct Wrapped{inner:Error};impl Error for Wrapped{fn message(self:Self)->String{"outer"};fn cause(self:Self)->?Error{self.inner}};fn wrapper()->(()->!i64){fn()->!i64{Wrapped{inner:problem}}}`, `dynimport index.error_causes.producer.{wrapper};f:=wrapper();failure:=f()or{e=>e};cause:=failure.cause();print(failure.message());print(cause.message());print(cause.cause()==nil);print(failure.value.inner.message())`, "outer\noriginal\ntrue\noriginal\n"},
		{"indices", openErrorProducer + `fn errors()->Array Error{[problem]}`, `dynimport index.error_indices.producer.{errors};items:=errors();stored:=items[0];bounds:=items[2];print(stored.message());print(bounds.message());print(bounds.value.index);print(bounds.value.length)`, "original\nindex 2 out of bounds for length 1\n2\n1\n"},
		{"completion", openErrorProducer + `fn complete(fail:bool)->!void{if fail{problem}else{void}};fn completion()->(bool->!void){complete}`, `dynimport index.error_completion.producer.{completion};f:=completion();failure:=f(true)or{e=>e};print(failure.message());success:=f(false)or{e=>raise e};print(success==void)`, "original\ntrue\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("error_"+tc.name, tc.producer, tc.body)
			if got := runJar(t, graalJava(t), compileJar(t, "error_context_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSemanticErrorMembersKeepBuiltinPayloads(t *testing.T) {
	for _, tc := range []struct{ name, producer, body, want string }{
		{"index", `fn make()->(()->!i64){fn()->!i64{IndexError{index:5,length:2}}}`, `f:=make();failure:=f()or{e=>e};print(failure.message());print(failure.value.index);print(failure.value.length)`, "index 5 out of bounds for length 2\n5\n2\n"},
		{"range", `fn make()->(()->!i64){fn()->!i64{RangeError{message:"range"}}}`, `f:=make();failure:=f()or{e=>e};fn render(e:Error)->String{e.message()};print(render(failure));print(failure.message)`, "range\nrange\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("builtin_error_"+tc.name, tc.producer, tc.body)
			if got := runJar(t, graalJava(t), compileJar(t, "builtin_error_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSemanticErrorMembersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_28_open_error_members/main.able", "original\n41\nchanged\n43\ntrue\nchanged\n")
}

func TestSemanticErrorMembersRuntimeBoundaryOwnership(t *testing.T) {
	classes, err := ensureDynClasses()
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{errorClass, outcomeClass} {
		if _, exists := classes[class+".class"]; exists {
			t.Fatalf("compile-only declaration replaced Go-emitted %s", class)
		}
	}
	for _, name := range []string{"ErrorMembers", "ErrorMembers$Bound", "ErrorMembers$Calls", "ErrorMembers$Task"} {
		if _, exists := classes["able/prog/"+name+".class"]; !exists {
			t.Fatalf("missing shared runtime helper %s", name)
		}
	}
	t.Setenv("ABLE_GRAAL_PRUNE", "off") // neither program reads fields by name
	first := compileJar(t, "error_ownership_one.able", `struct Box{value:i64,failure:Error};fn main(){}`)
	second := compileJar(t, "error_ownership_two.able", `struct Other{message:String,failure:Error};fn main(){}`)
	view := errorClassBytes(t, first, semanticErrorViewClass)
	if !bytes.Equal(view, errorClassBytes(t, second, semanticErrorViewClass)) || bytes.Contains(view, []byte(programClass)) {
		t.Fatal("Error capability acquired a per-module implementation dependency")
	}
	data, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range archive.File {
		if file.Name != runtimeABIPath {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		metadata, err := io.ReadAll(reader)
		reader.Close()
		if err != nil || !strings.Contains(string(metadata), "\nable.prog.ErrorValueView\t") {
			t.Fatal("Error capability is absent from checked runtime ABI ownership")
		}
		return
	}
	t.Fatal("missing runtime ABI metadata")
}
