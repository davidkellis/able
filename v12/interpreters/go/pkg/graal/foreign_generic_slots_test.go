package graal

import "testing"

func TestLateGenericOverrideRetainsPrivateStateAndReceiver(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn bump<U>(self:Self,tag:U,amount:i64)->i64 {999_i64}
}`, `struct Item {value:i64}
count:i64:=0_i64
private fn advance(amount:i64)->i64 {count+=amount;count}
private impl Lens for Item {
 fn read(self:Self)->i64 {self.value}
 fn bump<V>(self:Self,tag:V,amount:i64)->i64 {
  self.value+=advance(amount);self.value
 }
}
original:=Item {value:7_i64};fn make()->Lens {original}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
count:i64:=999_i64
fn advance(amount:i64)->i64 {999_i64}
fn later()->i64 {
 value:Lens:=make()
 print(value.bump(false,2_i64));print(value.bump("text",3_i64))
 value.bump(1_i32,1_i64)
}`, `print(later());print(first.read())`)
	runImplementationEntry(t, entry, "7\n9\n14\n20\n20\n")
}

func TestLateGenericDefaultRetainsDeclarationStateAndCapturedSlots(t *testing.T) {
	entry := lateDefaultEntry(t, `count:i64:=0_i64
private fn advance()->i64 {count+=1_i64;count}
interface Lens {
 fn read(self:Self)->i64
 fn step(self:Self,amount:i64)->i64
 fn bump<U>(self:Self,tag:U)->i64 {self.step(advance());self.read()}
}`, `struct Item {value:i64}
methods Item {fn step(self:Self,amount:i64)->i64 {999_i64}}
private impl Lens for Item {
 fn read(self:Self)->i64 {self.value}
 fn step(self:Self,amount:i64)->i64 {self.value+=amount;self.value}
}
original:=Item {value:7_i64};fn make()->Lens {original}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn advance()->i64 {999_i64}
fn later()->i64 {value:Lens:=make();print(value.bump(false));value.bump("text")}`,
		`print(later());print(first.read())`)
	runImplementationEntry(t, entry, "7\n8\n10\n10\n")
}

func TestLateGenericOverridePreservesNativeWidths(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn echo<U>(self:Self,value:U)->U {raise "wrong-default"}
}`, `struct Item
private impl Lens for Item {
 fn read(self:Self)->i64 {7_i64}
 fn echo<V>(self:Self,value:V)->V {value}
}
fn make()->Lens {Item}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->i64 {value:Lens:=make()
 small:i8:=value.echo(127_i8);print(small.wrapping_add(1_i8))
 print(value.echo(18446744073709551615_u64));print(value.echo(1.5_f32))
 print(value.echo(false));print(value.echo(nil)==nil);print(value.echo(void)==void)
 print(value.echo("kept"));value.read()
}`, `print(later())`)
	runImplementationEntry(t, entry, "7\n-128\n18446744073709551615\n1.5\nfalse\ntrue\ntrue\nkept\n7\n")
}

func TestLateGenericOverridePreservesReturnedAndRaisedFailures(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn attempt<U>(self:Self,tag:U,mode:i64)->!i64 {999_i64}
}`, `struct Item
struct Stop {text:String}
impl Error for Stop {
 fn message(self:Self)->String {self.text}
 fn cause(self:Self)->?Error {nil}
}
private impl Lens for Item {
 fn read(self:Self)->i64 {7_i64}
 fn attempt<V>(self:Self,tag:V,mode:i64)->!i64 {
  if mode==1_i64 {return Stop {text:"returned"}}
  if mode==2_i64 {raise Stop {text:"raised"}}
  13_i64
 }
}
fn make()->Lens {Item}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->i64 {value:Lens:=make()
 print(value.attempt(false,0_i64)or{e=>raise e})
 print(value.attempt(false,1_i64)or{e=>do {print(e.message());17_i64}})
 result:=do {value.attempt(false,2_i64)or{e=>do {print("wrong-handler");19_i64}}} rescue {case e:Error=>do {print(e.message());23_i64}}
 print(result);value.read()
}`, `print(later())`)
	runImplementationEntry(t, entry, "7\n13\nreturned\n17\nraised\n23\n7\n")
}

func TestLateGenericBodiesSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/13_57_late_captured_generic_bodies/main.able", "7\n9\n14\n20\n120\n220\n20\n")
}

func TestLateGenericOverrideKeepsNamespaceCellInvalidation(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn bump<U>(self:Self,tag:U)->i64
}`, `struct Item
count:i64:=0_i64
fn observed()->i64 {count}
fn reset(value:i64)->void {count=value}
private impl Lens for Item {
 fn read(self:Self)->i64 {7_i64}
 fn bump<V>(self:Self,tag:V)->i64 {count+=1_i64;count}
}
fn make()->Lens {Item}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->i64 {value:Lens:=make();value.bump(false)}`,
		`dynimport sourced.api.{observed,reset};print(observed());print(later());print(observed());reset(40_i64);print(later());print(observed())`)
	runImplementationEntry(t, entry, "7\n0\n1\n1\n41\n41\n")
}

func TestLateGenericOverrideKeepsReferenceAndScalarCells(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn bump<U>(self:Self,tag:U)->i64
}`, `struct Item {value:i64}
original:=Item {value:7_i64}
text:String:="before"
flag:bool:=false
number:f32:=1.5_f32
wide:f64:=2.5_f64
private impl Lens for Item {
 fn read(self:Self)->i64 {self.value}
 fn bump<V>(self:Self,tag:V)->i64 {
  original.value+=1_i64;text="after";flag=true;number+=1.0_f32;wide+=1.0_f64
  original.value
 }
}
fn observed()->void {print(text);print(flag);print(number);print(wide)}
fn make()->Lens {original}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->i64 {value:Lens:=make();value.bump(false)}`,
		`print(later());print(first.read());dynimport sourced.api.{observed};observed()`)
	runImplementationEntry(t, entry, "7\n8\n8\nafter\ntrue\n2.5\n3.5\n")
}

// Existing and fresh views retain the selected body across publication.
// The late specialization restores the new producer's compiler context.
func TestLateGenericOverrideRetainsViewAfterPublication(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn label<U>(self:Self,tag:U)->i64 {999_i64}
}`, `struct Item {value:i64}
private impl Lens for Item {
 fn read(self:Self)->i64 {self.value}
 fn label<V>(self:Self,tag:V)->i64 {self.value+1_i64}
}
original:=Item {value:7_i64};fn make()->Lens {original}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
saved:Lens:=make()
fn later()->i64 {saved.label(false)}
fn fresh()->i64 {value:Lens:=make();value.label("new")}`,
		`print(later());producer:=dyn.package("sourced.api")!;producer.def("fn make()->Lens {Item {value:50_i64}}")!;print(later());dynimport sourced.consumer.{fresh};print(fresh());print(first.read())`)
	runImplementationEntry(t, entry, "7\n8\n8\n51\n7\n")
}
