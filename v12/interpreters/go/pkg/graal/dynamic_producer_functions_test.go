package graal

import (
	"strconv"
	"testing"
)

func TestDynamicOriginalDefaultHelpersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_50_dynamic_original_default_helpers/main.able", "initialized\n1\n1\n11\n11\n11\n")
}

func TestDynamicImportedDefaultCallsProducerPrivateFunction(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `private fn helper(value:i64)->String {if value==7_i64 {"owner"}else{"wrong"}}
interface Named {fn name(self:Self)->String {helper(7_i64)};fn bound(self:Self)->(i64->String) {helper}}
struct Item {n:i64};fn make()->Item {Item {n:0_i64}}`
	consumer := `dynimport imports.helper.owner.{Named,Item,make}
fn helper(value:i64)->String {"consumer"}
impl Named for Item {};fn read()->String {print(make().name());f:=make().bound();f(7_i64)}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.helper.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("imports.helper.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport imports.helper.consumer.{read};print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "default_private_helper.able", source)); got != "owner\nowner\n" {
		t.Fatalf("producer private binding changed: %q", got)
	}
}

func TestDynamicImportedDefaultUsesProducerLiveStateWithoutReplay(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `print("initialized");counter:=0_i64
private fn helper()->i64 {counter+=1_i64;counter}
interface Counted {fn count(self:Self)->i64 {helper()}}
struct Item {n:i64};fn make()->Item {Item {n:0_i64}}`
	consumer := `dynimport imports.counter.owner.{Counted,Item,make}
impl Counted for Item {};fn read()->i64 {make().count()}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.counter.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("imports.counter.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport imports.counter.consumer.{read};print(read());print(read())
 q.def("fn again()->i64 {read()}") or{e=>raise e}
 dynimport imports.counter.consumer.{again};print(again())
 p.def("private fn helper()->i64 {counter+=10_i64;counter}") or{e=>raise e};print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "default_live_helper.able", source)); got != "initialized\n1\n2\n3\n13\n" {
		t.Fatalf("producer state or initializer replay changed: %q", got)
	}
}

func TestDynamicImportedDefaultPrimitiveHelperWidths(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `completions:=0_i64
private fn byte(value:u8)->u8 {value}
private fn small(value:i8)->i8 {value}
private fn wide(value:u64)->u64 {value}
private fn real(value:f32)->f32 {value}
private fn letter(value:char)->char {value}
private fn yes(value:bool)->bool {value}
private fn done()->void {completions+=1_i64;void}
private fn nothing()->nil {nil}
fn completed()->i64 {completions}
interface Values {fn show(self:Self)->void {
 print(byte(255_u8));print(small(-128_i8));print(wide(18446744073709551615_u64))
 print(real(1.5_f32));print(letter('λ'));print(yes(false))
}
 fn byte_value(self:Self)->(u8->u8) {byte}
 fn bool_value(self:Self)->(bool->bool) {yes}
 fn completion(self:Self)->(()->void) {done}
 fn absent(self:Self)->(()->nil) {nothing}
}
struct Item {n:i64};fn make()->Item {Item {n:0_i64}}`
	consumer := `dynimport imports.widths.owner.{Values,Item,make,completed};impl Values for Item {}
fn read()->void {
 item:=make();item.show();byte_fn:=item.byte_value();print(byte_fn(255_u8))
 flag:=item.bool_value();print(flag(false) or{true});print(flag(false)!)
 done:=item.completion();result:=done();print(result==void);print(completed())
 absent:=item.absent();print(absent()==nil)
}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.widths.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("imports.widths.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport imports.widths.consumer.{read};read()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "default_helper_widths.able", source)); got != "255\n-128\n18446744073709551615\n1.5\nλ\nfalse\n255\nfalse\nfalse\ntrue\n1\ntrue\n" {
		t.Fatalf("primitive semantic tags changed: %q", got)
	}
}

func TestDynamicImportedDefaultSpawnedHelperHasItsOwnTask(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `gate:Channel i64:=Channel.new(0)
private fn helper()->i64 {gate.receive() or{e=>raise e}}
interface Tasks {fn worker(self:Self)->Future i64 {spawn helper()}}
struct Item {n:i64};fn make()->Item {Item {n:0_i64}}
fn release()->void {gate.send(7_i64);void}`
	consumer := `dynimport imports.task.owner.{Tasks,Item,make,release};impl Tasks for Item {}
fn read()->void {task:=make().worker();release();print(task.value())}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.task.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("imports.task.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport imports.task.consumer.{read};read()
}`
	runSingleCarrier(t, "default_helper_task", source, "7\n")
}

func TestDynamicImportedDefaultHelperPreservesRaisedError(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `struct Failure {code:i64}
impl Error for Failure {fn message(self:Self)->String {` + "`failure ${self.code}`" + `};fn cause(self:Self)->?Error {nil}}
original:=Failure {code:13_i64}
private fn helper()->void {raise original}
interface Actions {fn act(self:Self)->void {helper()}}
struct Item {n:i64};fn make()->Item {Item {n:0_i64}}
fn change()->void {original.code=17_i64;void}`
	consumer := `dynimport imports.failure.owner.{Actions,Item,make};impl Actions for Item {};fn read()->void {make().act()}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.failure.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("imports.failure.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport imports.failure.consumer.{read};dynimport imports.failure.owner.{change}
 do{read()}rescue{case e:Error=>{print(e.message());change();print(e.message())}}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "default_helper_error.able", source)); got != "failure 13\nfailure 17\n" {
		t.Fatalf("raised helper Error changed: %q", got)
	}
}

func TestDynamicImportedDefaultUsesOriginalPrimitiveCell(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `print("initialized");counter:=0_i64
interface Counted {fn count(self:Self)->i64 {counter+=1_i64;counter}}
struct Item {n:i64};fn make()->Item {Item {n:0_i64}}
fn current()->i64 {counter}`
	consumer := `dynimport imports.cell.owner.{Counted,Item,make};counter:=900_i64
impl Counted for Item {};fn read()->i64 {make().count()}`
	source := `fn main()->void {
 p:=dyn.def_package("imports.cell.owner") or{e=>raise e};p.def(` + strconv.Quote(producer) + `) or{e=>raise e}
 q:=dyn.def_package("imports.cell.consumer") or{e=>raise e};q.def(` + strconv.Quote(consumer) + `) or{e=>raise e}
 dynimport imports.cell.consumer.{read};dynimport imports.cell.owner.{current}
 print(read());print(current());q.def("fn again()->i64 {read()}") or{e=>raise e}
 dynimport imports.cell.consumer.{again};print(again());print(current())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "default_original_cell.able", source)); got != "initialized\n1\n1\n2\n2\n" {
		t.Fatalf("producer primitive cell changed: %q", got)
	}
}

func TestDynamicImportedDefaultCallableValuesCaptureTheirTargets(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_51_dynamic_default_callable_captures/main.able", "10\nold\n10\nold\n21\nnew\n")
}
