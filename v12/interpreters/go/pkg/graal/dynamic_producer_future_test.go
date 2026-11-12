package graal

import "testing"

func TestImportedProducerFuturePendingHandle(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `type Job = Future i64
private fn keep(task:Job)->Job {task}
interface Actions {
 fn direct(self:Self,task:Job)->Job {keep(task)}
 fn bound(self:Self,task:Job)->(()->Job) {task.keep}
 fn getter(self:Self)->(Job->Job) {keep}
}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `import able.kernel.{Channel}
dynimport ufcs.private.owner.{Actions,Item,make}
type Job = String
impl Actions for Item {}
fn read()->void {
 gate:Channel i64:=Channel.new(0)
 task:=spawn {gate.receive() or{e=>raise e};7_i64}
 item:=make();first:=item.direct(task);bound:=item.bound(task);saved:=item.getter();second:=saved(task)
 print(first.status() match{case Pending{}=>true,case _=>false})
 print(second.status() match{case Pending{}=>true,case _=>false})
 print(bound().status() match{case Pending{}=>true,case _=>false})
 gate.send(1_i64);value:i64:=first;print(value);print(second.value());print(task.value())
}`
	runSingleCarrier(t, "producer_future_pending", producerUFCSProgram(producer, consumer, "read()"), "true\ntrue\ntrue\n7\n7\n7\n")
}

func TestImportedProducerFutureReplacement(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `type Job = Future i64
private fn keep(task:Job)->Job {task}
interface Actions {fn direct(self:Self,task:Job)->Job {keep(task)};fn getter(self:Self)->(Job->Job) {keep}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn read()->void {
 item:=make();task:=spawn {13_i64};saved:=item.getter()
 p:=dyn.package("ufcs.private.owner") or{e=>raise e}
 p.def("private fn keep(task:Future u64)->Future u64 {print(\"wrong body\");task}") or{e=>raise e}
 do{item.getter();print("unexpected getter")}rescue{case _:Error=>print("incompatible value")}
 do{item.direct(task);print("unexpected call")}rescue{case _:Error=>print("incompatible call")}
 print(saved(task).value())
 p.def("private fn keep(task:Job)->Future String {print(\"replacement body\");spawn{\"changed\"}}") or{e=>raise e}
 do{item.getter();print("unexpected result getter")}rescue{case _:Error=>print("incompatible result value")}
 do{item.direct(task);print("unexpected result call")}rescue{case _:Error=>print("incompatible result call")}
 print(saved(task).value())
 p.def("private fn keep(task:Job)->Job {task}") or{e=>raise e}
 print(item.direct(task).value());print(item.getter()(task).value())
}`
	want := "incompatible value\nincompatible call\n13\nincompatible result value\nreplacement body\nincompatible result call\n13\n13\n13\n"
	if got := runJar(t, graalJava(t), compileJar(t, "producer_future_replacement.able", producerUFCSProgram(producer, consumer, "read()"))); got != want {
		t.Fatalf("Future replacement/snapshot: %q, want %q", got, want)
	}
}

func TestImportedProducerFutureOwnedTask(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `import able.kernel.{Channel}
print("initialized")
gate:Channel i64:=Channel.new(0)
private fn create()->Future i64 {spawn{gate.receive() or{e=>raise e};31_i64}}
interface Actions {fn task(self:Self)->Future i64 {create()}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}
fn release()->void {gate.send(1_i64);void}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make,release};impl Actions for Item {}
fn read()->void {
 task:=make().task();print(task.status() match{case Pending{}=>true,case _=>false})
 release();print(task.value());print(task.value())
}`
	runSingleCarrier(t, "producer_future_owned_task", producerUFCSProgram(producer, consumer, "read()"), "initialized\ntrue\n31\n31\n")
}

func TestImportedProducerFutureCompletionValues(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn keep_void(task:Future void)->Future void {task}
private fn keep_nil(task:Future nil)->Future nil {task}
private fn keep_bool(task:Future bool)->Future bool {task}
interface Actions {
 fn done(self:Self,task:Future void)->Future void {keep_void(task)}
 fn empty(self:Self,task:Future nil)->Future nil {keep_nil(task)}
 fn decision(self:Self,task:Future bool)->Future bool {keep_bool(task)}
}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn finish()->!void {item:=make();task:=spawn{void};item.done(task).value()!;print("continued");void}
fn read()->void {
 finish() or{e=>raise e};item:=make();empty:=spawn{nil};decision:=spawn{false}
 print(item.empty(empty).value() match{case nil=>true,case _=>false})
 print(item.decision(decision).value() or{raise "false is success"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_future_completions.able", producerUFCSProgram(producer, consumer, "read()"))); got != "continued\ntrue\nfalse\n" {
		t.Fatalf("Future void/nil/false: %q", got)
	}
}

func TestImportedProducerFutureNominalPayload(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `struct Packet{n:i64};type Job = Future Packet
private fn keep(task:Job)->Job {task}
interface Actions {fn direct(self:Self,task:Job)->Job {keep(task)};fn getter(self:Self)->(Job->Job) {keep}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make,Packet};impl Actions for Item {}
fn read()->void {
 item:=make();packet:=Packet{n:17_i64};task:=spawn {packet};alias:=item.direct(task)
 (alias.value() or{e=>raise e}).n=19_i64
 print(packet.n);print((item.getter()(task).value() or{e=>raise e}).n)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_future_nominal.able", producerUFCSProgram(producer, consumer, "read()"))); got != "19\n19\n" {
		t.Fatalf("Future nominal identity/alias: %q", got)
	}
}

func TestImportedProducerFutureFailureViews(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn keep(task:Future i64)->Future i64 {task}
interface Actions {fn direct(self:Self,task:Future i64)->Future i64 {keep(task)};fn getter(self:Self)->((Future i64)->Future i64) {keep}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn broken()->i64 {raise "original failure"}
fn read()->void {
 item:=make();task:=spawn broken();alias:=item.direct(task);saved:=item.getter()(task)
 print(alias.value() match{case e:Error=>e.message(),case _=>"unexpected value"})
 print(saved.value() match{case e:Error=>e.message(),case _=>"unexpected value"})
 do{value:i64:=alias;print(value)}rescue{case e:Error=>print(e.message())}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_future_failure.able", producerUFCSProgram(producer, consumer, "read()"))); got != "Future failed: original failure\nFuture failed: original failure\noriginal failure\n" {
		t.Fatalf("Future explicit/implicit failure: %q", got)
	}
}

func TestImportedProducerFutureCancellation(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn keep(task:Future i64)->Future i64 {task}
interface Actions {fn direct(self:Self,task:Future i64)->Future i64 {keep(task)}}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `import able.kernel.{Channel}
dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
fn read()->void {
 gate:Channel i64:=Channel.new(0);task:=spawn{gate.receive() or{e=>raise e};23_i64}
 alias:=make().direct(task);alias.cancel()
 print(task.status() match{case Cancelled{}=>true,case _=>false})
 print(alias.value() match{case _:FutureError=>true,case _=>false})
 do{print(alias+1_i64)}rescue{case _:FutureError=>print("cancelled")}
}`
	runSingleCarrier(t, "producer_future_cancel", producerUFCSProgram(producer, consumer, "read()"), "true\ntrue\ncancelled\n")
}

func TestImportedProducerFutureCompositePayloads(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn keep(task:Future !(i64|void))->Future !(void|i64) {task}
private fn nested(task:Future (Future i64))->Future (Future i64) {task}
interface Actions {
 fn direct(self:Self,task:Future !(void|i64))->Future !(i64|void) {keep(task)}
 fn getter(self:Self)->((Future !(void|i64))->Future !(i64|void)) {keep}
 fn layers(self:Self,task:Future (Future i64))->Future (Future i64) {nested(task)}
}
struct Item{n:i64};fn make()->Item {Item{n:0_i64}}`
	consumer := `dynimport ufcs.private.owner.{Actions,Item,make};impl Actions for Item {}
struct Fault{detail:String};impl Error for Fault{fn message(self:Self)->String {self.detail};fn cause(self:Self)->?Error {nil}}
fn read()->void {
 item:=make();error:=Fault{detail:"returned"};task:=spawn{value:!(i64|void):=error;value}
 alias:=item.direct(task);saved:=item.getter()(task)
 print(alias.status() match{case Failed{error}=>false,case _=>true})
 print(alias.value() match{case e:Error=>e.message(),case _=>"unexpected"})
 error.detail="same payload"
 print(saved.value() match{case e:Error=>e.message(),case _=>"unexpected"})
 done:=spawn{value:!(i64|void):=void;value}
 print(item.direct(done).value() match{case void=>true,case _=>false})
 layers:=spawn{spawn{29_i64}};inside:=item.layers(layers).value() or{e=>raise e}
 print(inside.value())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "producer_future_composites.able", producerUFCSProgram(producer, consumer, "read()"))); got != "true\nreturned\nsame payload\ntrue\n29\n" {
		t.Fatalf("composite Future payload: %q", got)
	}
}

func TestImportedProducerFutureSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_56_dynamic_producer_future_signatures/main.able", "initialized\ntrue\ntrue\ntrue\n7\n7\n7\noriginal failure\n7\n8\n8\n")
}
