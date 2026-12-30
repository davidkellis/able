package graal

import (
	"bytes"
	"testing"
)

func TestDynamicEvalParseErrorMetadata(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.core.errors.{ParseError,Span}
fn main(){
 print(dyn.eval("fn broken(") match{
  case p:ParseError=>{print(p.is_incomplete);print(p.span.start);print(p.span.end);p.cause()==nil},
  case _=>false})
 print(dyn.eval("π := 1\n]\n7_i64") or{err=>err.value match{
  case p:ParseError=>{print(p.is_incomplete);print(p.span.start);print(p.span.end);print(p.message==err.message());p.span match{case _:Span=>true,case _=>false}},
  case _=>false}})
 print(dyn.eval("19_i64")!)
}`
	want := "true\n0\n10\ntrue\nfalse\n8\n9\ntrue\ntrue\n19\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("parse metadata: %q", got)
	}
}

func TestDynamicDefinitionParseFailureKeepsNamespace(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.core.errors.{ParseError}
fn main(){
 p:=dyn.def_package("parse.state")!
 p.def("counter:i64:=11_i64;fn value()->i64{counter}")!
 print(p.def("counter=99_i64;fn broken(") match{case e:ParseError=>e.is_incomplete,case _=>false})
 print(p.eval("value()")!)
 print(p.eval("counter=99_i64;fn broken(") match{case e:ParseError=>e.is_incomplete,case _=>false})
 print(p.eval("value()")!)
 print(p.eval("unknown_name") match{case _:ParseError=>"wrong",case _:Error=>"semantic-error",case _=>"wrong"})
 p.def("fn value()->i64{counter+2_i64}")!
 print(p.eval("value()")!)
}`
	want := "true\n11\ntrue\n11\nsemantic-error\n13\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("parse recovery: %q", got)
	}
}

func TestDynamicParseErrorUserNamesStayNominal(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.core.errors.{ParseError::CoreParse,Span::CoreSpan}
struct ParseError{label:String}
struct Span{label:String}
fn main(){
 print(ParseError{label:"local-error"}.label);print(Span{label:"local-span"}.label)
 print(dyn.eval("x :=") or{err=>err.value match{
  case _:ParseError=>"wrong",
  case e:CoreParse=>{print(e.span match{case _:Span=>"wrong",case _:CoreSpan=>"canonical-span",case _=>"wrong"});e.is_incomplete},
  case _=>false}})
}`
	want := "local-error\nlocal-span\ncanonical-span\ntrue\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("parse identity: %q", got)
	}
}

func TestParseErrorCanonicalRuntimeClassABI(t *testing.T) {
	t.Setenv("ABLE_GRAAL_PRUNE", "open")
	bootstrap := compileJar(t, "parse_bootstrap.able", `fn main(){}`)
	canonical := hashKernelJar(t, `import able.core.errors.{ParseError,Span};fn main(){}`)
	for _, class := range []string{parseErrorClass, parseSpanClass} {
		if !bytes.Equal(errorClassBytes(t, bootstrap, class), errorClassBytes(t, canonical, class)) {
			t.Fatalf("canonical provider changed shared class %s", class)
		}
	}
}

func TestDynamicParseErrorsKeepCallerOperandsAndPropagation(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.core.errors.{ParseError}
fn broken()->!i64{dyn.eval("x :=")!}
fn main(){
 print(7_i64 + do{dyn.eval("fn broken(") or{e=>print(e.value match{case _:ParseError=>"parse",case _=>"wrong"})};3_i64})
 print(broken() or{e=>e.value match{case p:ParseError=>p.span.end as i64,case _=>-1_i64}})
 print(dyn.eval("x := )") match{case e:ParseError=>e.is_incomplete,case _=>true})
 print(dyn.eval("\u{FEFF}fn main(){}") match{case e:ParseError=>{print(e.span.end);e.is_incomplete},case _=>true})
 print(dyn.eval("23_i64")!)
}`
	want := "parse\n10\n4\nfalse\n3\nfalse\n23\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("parse failure control flow: %q", got)
	}
}

func TestDynamicParseErrorAcrossLoaders(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `import able.core.errors.{ParseError,Span}
fn main(){
 p:=dyn.def_package("parse.loaders")!
 p.def("import able.core.errors.{ParseError};fn check()->bool{dyn.eval(\"x :=\") match{case e:ParseError=>e.is_incomplete,case _=>false}}")!
 print(p.eval("check()")!)
 print(p.eval("dyn.eval(\"π := 1\\n]\\n7_i64\")") or{err=>err.value match{
  case p:ParseError=>{print(p.span.start);print(p.span.end);p.span match{case _:Span=>true,case _=>false}},
  case _=>false}})
}`
	want := "true\n8\n9\ntrue\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("parse error loaders: %q", got)
	}
}
