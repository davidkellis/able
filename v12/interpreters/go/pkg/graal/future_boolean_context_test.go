package graal

import "testing"

func TestFutureBooleanContexts(t *testing.T) {
	source := `import able.kernel.{Channel}
struct Broken {}
impl Error for Broken {fn message(self:Self)->String {"broken"};fn cause(self:Self)->?Error {nil}}
fn failed()->bool {raise Broken {}}
fn task(value:bool)->Future bool {spawn {value}}
fn nested()->Future (Future bool) {spawn {inner:Future bool:=task(false);inner}}
fn main() {
  count:=0_i64
  memo:=spawn {count+=1_i64;false}
  if memo {print("wrong")} else {print("false")}
  if memo {print("wrong")} else {print(count)}
  if task(false) {print("wrong")} elsif task(true) {print("else-if")}
  while task(false) {print("wrong")}
  print(!task(false));print(!task(true))
  print(task(false)&&failed());print(task(true)||failed())
  print(true&&task(false));print(false||task(false))
  print(1 match {case _ if task(false)=>"wrong",case _=>"guard"})
  print(do {raise Broken {}} rescue {case _ if task(false)=>"wrong",case _=>"rescue guard"})
  raised:=spawn failed()
  print(do {if raised {"wrong"} else {"wrong"}} rescue {case _:Broken=>"raised"})
  print(do {if raised {"wrong"} else {"wrong"}} rescue {case _:Broken=>"memoized raise"})
  returned:=spawn {value:!bool:=Broken {};value}
  if returned {print("wrong")} else {print("returned error")}
  if nested() {print("wrong")} else {print("nested false")}
  print(nested()||false)
  gate:Channel bool:=Channel.new(0)
  cancelled:=spawn {gate.receive();false}
  cancelled.cancel()
  print(do {if cancelled {"wrong"} else {"wrong"}} rescue {case _:FutureError=>"cancelled"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "future_boolean_context.able", source)); got != "false\n1\nelse-if\ntrue\nfalse\nfalse\ntrue\nfalse\nfalse\nguard\nrescue guard\nraised\nmemoized raise\nreturned error\nnested false\nfalse\ncancelled\n" {
		t.Fatalf("Future Boolean contexts: %q", got)
	}
}

func TestDynamicFutureResultContexts(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn condition()->bool {dynimport future.results.{fetch};if fetch() {true} else {false}}
fn scalar()->i64 {dynimport future.results.{number};number()}
fn main() {
  p:=dyn.def_package("future.results") or {err=>raise err}
  p.def("fn fetch()->Future bool {spawn {false}};fn number()->Future i32 {spawn {7_i32}}") or {err=>raise err}
  dynimport future.results.{fetch,number}
  if fetch() {print("wrong")} else {print("dynamic false")}
  print(condition());print(scalar())
  value:i64:=number();print(value)
  p.def("fn fetch()->Future bool {spawn {true}};fn number()->Future i32 {spawn {11_i32}}") or {err=>raise err}
  print(condition());print(scalar())
  p.def("fn fail()->bool {raise \"original\"};fn fetch()->Future bool {spawn fail()}") or {err=>raise err}
  print(do {condition();"wrong"} rescue {case err:Error=>err.message()})
  p.def("fn fetch()->Future ?bool {spawn {value:?bool:=false;value}}") or {err=>raise err}
  print(condition())
  p.def("fn fetch()->Future ?bool {spawn {value:?bool:=nil;value}}") or {err=>raise err}
  print(condition())
  p.def("fn fetch()->Future (Future bool) {spawn {inner:Future bool:=spawn {false};inner}}") or {err=>raise err}
  print(condition())
  p.def("fn fetch()->bool {true};fn number()->Future f32 {spawn {2.5_f32}}") or {err=>raise err}
  print(condition());f:f64:=number();print(f)
  p.def("fn number()->Future u64 {spawn {18446744073709551615_u64}}") or {err=>raise err}
  wide:i128:=number();print(wide)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_future_results.able", source)); got != "dynamic false\nfalse\n7\n7\ntrue\n11\noriginal\nfalse\nfalse\nfalse\ntrue\n2.5\n18446744073709551615\n" {
		t.Fatalf("dynamic Future result contexts: %q", got)
	}
}

func TestFutureValueContextsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_22_future_value_contexts/main.able", "pending\npending\nbounds\n17\n17\n17\n17\n17\nfalse\n1\nelse-if\ntrue\nfalse\nfalse\ntrue\nfalse\nfalse\nguard\nrescue guard\nraised\nmemoized raise\nreturned error\nnested false\nfalse\ncancelled\ndynamic false\nfalse\n7\n7\ntrue\n11\noriginal\nfalse\nfalse\nfalse\ntrue\n2.5\n18446744073709551615\n")
}
