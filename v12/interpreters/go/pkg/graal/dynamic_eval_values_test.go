package graal

import (
	"strings"
	"testing"
	"time"
)

func TestDynamicEvalUsesActualValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 print(dyn.eval("\"hello\"")!)
 print(dyn.eval("7_i32")! match{case _:i32=>"i32",case _=>"wrong"})
 print(dyn.eval("1.25_f64")!)
 print(dyn.eval("false")!)
 print(dyn.eval("nil") or{"nil"})
 print(dyn.eval("")!)
 values:=dyn.eval("[7_i64,9_i64]")!
 print(values[1] or{err=>raise err})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_eval_values.able", source)); got != "hello\ni32\n1.25\nfalse\nnil\nvoid\n9\n" {
		t.Fatalf("eval values: %q", got)
	}
}

func TestDynamicPackageEvalRetainsNamespace(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("eval.state")!
 p.def("counter:i64:=7_i64;fn bump()->i64{counter+=1_i64;counter}")!
 print(p.eval("bump()")!)
 print(p.eval("counter+=2_i64;counter")!)
 print(p.eval("saved:i64:=17_i64")!)
 print(p.eval("saved+counter")!)
 print(p.eval("fn extra()->String{\"extra\"}")!)
 print(p.eval("extra()")!)
 p.def("fn bump()->i64{counter+=3_i64;counter}")!
 print(p.eval("bump()")!)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_package_eval.able", source)); got != "8\n10\n17\n27\nvoid\nextra\n13\n" {
		t.Fatalf("package eval namespace: %q", got)
	}
}

func TestDynamicEvalCallableAndNominalResults(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("eval.results")!
 p.def("struct Box{value:i64};counter:i64:=7_i64")!
 box:=p.eval("Box{value:counter}")!
 print(box.value)
 callback:=p.eval("fn(n:i64)->i64{counter+n}")!
 print(callback(3_i64))
 p.eval("counter=11_i64")!
 print(callback(3_i64));print(box.value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_eval_carriers.able", source)); got != "7\n10\n14\n7\n" {
		t.Fatalf("eval callable/nominal carriers: %q", got)
	}
}

func TestDynamicEvalErrorsAreInspectable(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("eval.errors")!
 p.def("struct Failed{label:String};impl Error for Failed{fn message(self:Self)->String{self.label};fn cause(self:Self)->?Error{nil}}")!
 print(p.eval("Failed{label:\"returned\"}") or{err=>err.message()})
 print(p.eval("raise Failed{label:\"raised\"}") or{err=>err.message()})
 print(p.eval("fn broken(") match{case _:Error=>true,case _=>false})
 print(p.eval("unknown_name") match{case _:Error=>true,case _=>false})
 print(p.eval("19_i64")!)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_eval_errors.able", source)); got != "returned\nraised\ntrue\ntrue\n19\n" {
		t.Fatalf("eval failures: %q", got)
	}
}

func TestDynamicEvalPreservesPendingFuture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("eval.pending")!
 p.def("import able.kernel.{Channel};gate:Channel i64:=Channel.new(0)")!
 value:=p.eval("spawn{gate.receive() or{raise \"closed\"}}")!
 value match{case task:Future i64=>{
   print(task.status() match{case Pending{}=>"pending",case _=>"wrong"})
   p.eval("gate.send(23_i64)")!
   print(task.value() or{err=>raise err})
 },case _=>print("wrong")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_eval_future.able", source)); got != "pending\n23\n" {
		t.Fatalf("eval future layers: %q", got)
	}
}

func TestDynamicEvalKeepsPrivateBindingsAndSingleExecution(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("eval.private")!
 p.def("value:i64:=do{print(\"initialized\");7_i64};private fn secret()->i64{value}")!
 print(p.eval("secret()")!)
 print(p.eval("print(\"first\");value=11_i64;print(\"second\");secret()")!)
 print(p.eval("secret()")!)
 print(dyn.eval("shared:i64:=29_i64")!)
 print(dyn.eval("shared+2_i64")!)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_eval_private.able", source)); got != "initialized\n7\nfirst\nsecond\n11\n11\n29\n31\n" {
		t.Fatalf("eval private bindings/execution: %q", got)
	}
}

func TestDynamicEvalTypedReturnChecksOnlyActualOpenFailure(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn value(code:String)->!i64{dyn.eval(code)!}
fn main(){
 print(value("7_i64") or{err=>raise err})
 print(value("raise \"failure\"") or{err=>err.message()})
 print(do{value("nil");"wrong"}rescue{case _:Error=>"nil-rejected"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_eval_typed_return.able", source)); got != "7\nfailure\nnil-rejected\n" {
		t.Fatalf("eval typed return contract: %q", got)
	}
	for _, source := range []string{
		`fn value()->i64{dyn.eval("7_i64")!};fn main(){}`,
		`fn value()->!i64{v:?i64:=nil;v!};fn main(){}`,
	} {
		if _, err := compileSource("eval_known_failure.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "must accept propagated") {
			t.Fatalf("known static failure contract: %v", err)
		}
	}
}

func TestDynamicEvalRetainedCallsUseActualValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main(){
 p:=dyn.def_package("eval.retained")!
 p.def("import able.kernel.{Channel};gate:Channel i64:=Channel.new(0);state:i64:=1_i64;fn text()->String{\"text\"};fn flag()->bool{false};fn values()->Array i64{[7_i64,9_i64]};fn empty()->void{};fn pending()->Future i64{spawn{gate.receive() or{raise \"closed\"}}};fn release()->void{gate.send(31_i64)}")!
 print(p.eval("text()")!)
 print(p.eval("flag()")!)
 values:=p.eval("values()")!
 print(values[1] or{err=>raise err})
 print(p.eval("empty()")!)
 print(p.eval("text()+\"!\"")!)
 pending:=p.eval("pending()")!
 pending match{case task:Future i64=>{
   print(task.status() match{case Pending{}=>"pending",case _=>"wrong"})
   p.eval("release()")!
   print(task.value() or{err=>raise err})
 },case _=>print("wrong")}
}`
	// Several independent eval compilations can exceed the default 30s deadline.
	if got := runJarWithTimeout(t, graalJava(t), compileJar(t, "dynamic_eval_retained_values.able", source), 50*time.Second); got != "text\nfalse\n9\nvoid\ntext!\npending\n31\n" {
		t.Fatalf("retained eval result contexts: %q", got)
	}
}
