package graal

import "testing"

func TestAwaitSourceProtocolUsesOrdinaryImplementations(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
struct Ready {value:String}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
 fn commit(self:Self)->String {self.value}
}
fn main() {
 a:=Ready {value:"first"};b:=Ready {value:"second"}
 one:=spawn {await([a,b])};print(one.value())
 two:=spawn {await([a,b])};print(two.value())
}`})
	runImplementationEntry(t, entry, "first\nsecond\n")
}

func TestAwaitSourceProtocolRegistersAndCleansUp(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
struct State {ready:bool,registrations:i32,cancelled:i32}
struct Arm {state:State}
impl Awaitable String for Arm {
 fn is_ready(self:Self)->bool {self.state.ready}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {
  self.state.registrations+=1
  self.state.ready=true
  waker.wake()
  AwaitRegistration {cancel:fn()->void {self.state.cancelled+=1;void}}
 }
 fn commit(self:Self)->String {"ready"}
}
fn main() {
 state:=State {ready:false,registrations:0_i32,cancelled:0_i32}
 arm:=Arm {state:state}
 task:=spawn {await([arm])}
 print(task.value());print(state.registrations);print(state.cancelled)
}`})
	runImplementationEntry(t, entry, "ready\n1\n1\n")
}

func TestAwaitSourceProtocolCollectsInterfaceArrayOnce(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
struct Ready {value:String}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
 fn commit(self:Self)->String {self.value}
}
fn arms()->Array (Awaitable String) {
 print("collected")
 values:Array (Awaitable String):=[Ready {value:"first"},Ready {value:"second"}]
 values
}
fn wait(values:Array (Awaitable String))->String {await(values)}
fn main(){task:=spawn {wait(arms())};print(task.value())}`})
	runImplementationEntry(t, entry, "collected\nfirst\n")
}

func TestAwaitSourceProtocolCollectsIterableAndClosesIterator(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
struct IteratorEnd {}
interface Iterator T {fn next(self:Self)->T|IteratorEnd;fn close(self:Self)->void}
interface Iterable T {fn iterator(self:Self)->Iterator T}
struct State {starts:i32,closes:i32}
struct Ready {value:String}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
 fn commit(self:Self)->String {self.value}
}
struct Cursor {remaining:i32,state:State}
impl Iterator Ready for Cursor {
 fn next(self:Self)->Ready|IteratorEnd {
  if self.remaining==0_i32 {return IteratorEnd {}}
  self.remaining-=1_i32
  Ready {value:"iterable"}
 }
 fn close(self:Self)->void {self.state.closes+=1_i32;void}
}
struct Sequence {state:State}
impl Iterable Ready for Sequence {
 fn iterator(self:Self)->Iterator Ready {Cursor {remaining:2_i32,state:self.state}}
}
fn sequence(state:State)->Sequence {state.starts+=1_i32;Sequence {state:state}}
fn main() {
 state:=State {starts:0_i32,closes:0_i32}
 task:=spawn {await(sequence(state))}
 print(task.value());print(state.starts);print(state.closes)
}`})
	runImplementationEntry(t, entry, "iterable\n1\n1\n")
}

func TestAwaitCollectionSnapshotSurvivesReadinessMutation(t *testing.T) {
	source := `interface Awaitable T {
 fn is_ready(self:Self)->bool
 fn is_default(self:Self)->bool {false}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration
 fn commit(self:Self)->T
}
struct AwaitWaker {wake:fn()->void}
struct AwaitRegistration {cancel:fn()->void}
struct Ready {value:String,probe:fn()->void}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {self.probe();true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "unexpected registration"}
 fn commit(self:Self)->String {self.value}
}
fn main() {
 arms:Array Ready:=[]
 replace:=fn()->void {arms[0]=Ready {value:"replacement",probe:fn()->void {void}}}
 arms.push(Ready {value:"original",probe:replace})
 task:=spawn {await(arms)};print(task.value());print((arms[0] or {err=>raise err}).value)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_snapshot.able", source)); got != "original\nreplacement\n" {
		t.Fatalf("await snapshot mutation: %q", got)
	}
}
