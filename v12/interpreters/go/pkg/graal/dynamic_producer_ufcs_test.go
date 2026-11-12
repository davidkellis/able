package graal

import (
	"strconv"
	"testing"
)

func producerUFCSProgram(producer, consumer, tail string) string {
	return `fn main()->void {
 p:=dyn.def_package("ufcs.private.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("ufcs.private.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport ufcs.private.consumer.{read};` + tail + `}`
}

func TestImportedProducerUFCSCallsAndCaptures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `print("initialized")
private fn helper(a:i64,b:i64)->i64 {a+b}
interface Actions {
 fn direct(self:Self)->i64 {(7_i64).helper(3_i64)}
 fn bound(self:Self)->(i64->i64) {(7_i64).helper}
 fn partial(self:Self)->(i64->i64) {(7_i64).helper()}
 fn shadow(self:Self)->i64 {helper:=fn(a:i64,b:i64)->i64 {a*b};(7_i64).helper(3_i64)}
}
struct Item {n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make}
fn helper(a:i64,b:i64)->i64 {999_i64}
impl Actions for Item {}
fn read()->void {
 item:=make();saved:=item.bound();prefix:=item.partial();print(item.direct());print(item.shadow())
 p:=dyn.package("ufcs.private.owner") or{e=>raise e};p.def("private fn helper(a:i64,b:i64)->i64 {a*b}") or{e=>raise e}
 print(saved(3_i64));print(prefix(3_i64));print(item.direct());fresh:=item.bound();print(fresh(3_i64))
}`
	source := producerUFCSProgram(producer, consumer, "read()")
	if got := runJar(t, graalJava(t), compileJar(t, "producer_ufcs_values.able", source)); got != "initialized\n10\n21\n10\n10\n21\n21\n" {
		t.Fatalf("UFCS scope/captures changed: %q", got)
	}
}

func TestImportedProducerUFCSArgumentsSelectTargetInOrder(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn helper(a:i64,b:i64)->i64 {a+b}
private fn receiver()->i64 {print("receiver");7_i64}
private fn change()->i64 {
 print("argument");p:=dyn.package("ufcs.private.owner") or{e=>raise e}
 p.def("private fn helper(a:i64,b:i64)->i64 {a*b}") or{e=>raise e};3_i64
}
interface Actions {fn direct(self:Self)->i64 {receiver().helper(change())}}
struct Item {n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {};fn read()->void {print(make().direct())}`
	source := producerUFCSProgram(producer, consumer, "read();read()")
	if got := runJar(t, graalJava(t), compileJar(t, "producer_ufcs_order.able", source)); got != "receiver\nargument\n10\nreceiver\nargument\n21\n" {
		t.Fatalf("UFCS selection/evaluation order changed: %q", got)
	}
}

func TestImportedProducerUFCSIndependentTask(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `import able.kernel.{Channel}
gate:Channel i64:=Channel.new(0)
private fn wait(value:i64)->i64 {gate.receive() or{e=>raise e};value}
interface Actions {fn task(self:Self)->Future i64 {spawn (7_i64).wait()}}
struct Item {n:i64};fn make()->Item {Item{n:0_i64}}
fn release()->void {gate.send(3_i64);void}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make,release};impl Actions for Item {}
fn read()->void {job:=make().task();release();print(job.value())}`
	runSingleCarrier(t, "producer_ufcs_task", producerUFCSProgram(producer, consumer, "read()"), "7\n")
}

func TestImportedProducerUFCSNilSafeArguments(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn helper(a:i64,b:i64)->i64 {a+b}
private fn effect()->i64 {print("argument");3_i64}
interface Actions {fn skip(self:Self)->?i64 {value:?i64:=nil;value?.helper(effect())};fn present(self:Self)->?i64 {value:?i64:=7_i64;value?.helper(effect())}}
struct Item {n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {};fn read()->void {print(make().skip()==nil);print(make().present() or{0_i64})}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_ufcs_safe.able", producerUFCSProgram(producer, consumer, "read()"))); got != "true\nargument\n10\n" {
		t.Fatalf("safe UFCS argument skip changed: %q", got)
	}
}

func TestImportedProducerUFCSSharedFixtures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, want string }{
		{"13_52_dynamic_producer_ufcs_captures", "initialized\n10\n21\n10\n10\n21\n21\n21\nprivate-blocked\n"},
		{"13_53_dynamic_producer_ufcs_argument_order", "receiver\nargument\n10\nreceiver\nargument\n21\n"},
		{"13_54_dynamic_producer_ufcs_tasks", "7\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runImplementationEntry(t, "../../../../fixtures/exec/"+tc.name+"/main.able", tc.want)
		})
	}
}
