package graal

import "testing"

func TestKernelAwaitConstructorsRetainTypedCallbacks(t *testing.T) {
	source := `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration,__able_await_default,__able_await_sleep_ms}
fn main() {
 count:=0
 callback:=fn()->String {count+=1;"old"}
 arm:=__able_await_default(callback)
 callback=fn()->String {"new"}
 task:=spawn {await([arm])}
 print(task.value());print(count)
 timer:=__able_await_sleep_ms(1_i64,fn()->i32 {count+=1;7_i32})
 later:=spawn {await([timer])}
 print(later.value());print(count)
 unit:=__able_await_default(fn()->void {count+=1;void})
 done:=spawn {await([unit])}
 done.value()!
 print(count)
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "old\n1\n7\n2\n3\n" {
		t.Fatalf("kernel await constructors: %q", got)
	}
}

func TestKernelAwaitOrdinaryGenericWrapperAndMixedArms(t *testing.T) {
	source := `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration,__able_await_default,__able_await_sleep_ms}
struct Await {}
methods Await {
 fn default<R>(callback:fn()->R)->Awaitable R {__able_await_default(callback)}
 fn sleep<R>(duration:i64,callback:fn()->R)->Awaitable R {__able_await_sleep_ms(duration,callback)}
}
struct Ready {value:String}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
 fn commit(self:Self)->String {self.value}
}
fn main() {
 first:=spawn {await([Ready {value:"ready"},Await.default(fn()->String {"default"})])}
 print(first.value())
 arms:Array (Awaitable String):=[Await.sleep(9223372036854775807_i64,fn()->String {"too soon"}),Await.default(fn()->String {"idle"})]
 second:=spawn {await(arms)}
 print(second.value())
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "ready\nidle\n" {
		t.Fatalf("ordinary await wrapper: %q", got)
	}
}

func TestAwaitNamedUserTypeKeepsOrdinaryMethodResolution(t *testing.T) {
	source := `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration}
struct Ready {value:String}
impl Awaitable String for Ready {
 fn is_ready(self:Self)->bool {true}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "ready arm registered"}
 fn commit(self:Self)->String {self.value}
}

struct Await {}
methods Await {fn default(callback:fn()->String)->Ready {print("ordinary");Ready {value:callback()}}}
fn main(){task:=spawn {await([Await.default(fn()->String {"value"})])};print(task.value())}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "ordinary\nvalue\n" {
		t.Fatalf("named user type: %q", got)
	}
}

func TestStandaloneAwaitImportLoadsCanonicalDefinitions(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.concurrency.{Await}
fn main() {
 arm:=Await.default(fn()->String {"canonical"})
 print(arm.is_default())
 task:=spawn {await([arm])}
 print(task.value())
}`})
	runImplementationEntry(t, entry, "true\ncanonical\n")
}

func TestCanonicalChannelAwaitAndIteratorKeepSentinelIdentity(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.concurrency.{Channel,Await}
fn main() {
 channel:Channel i64=Channel.new(2)
 channel.send(7_i64);channel.close()
 for value in channel {print(value)}
 task:=spawn {await([Await.default(fn()->i64 {11_i64})])}
 print(task.value())
}`})
	runImplementationEntry(t, entry, "7\n11\n")
}

func TestKernelAwaitMixedSourceResultsUseSharedCoercions(t *testing.T) {
	source := `import able.kernel.{Awaitable,AwaitWaker,AwaitRegistration,__able_await_default}
struct Source {ready:bool}
impl Awaitable String for Source {
 fn is_ready(self:Self)->bool {self.ready}
 fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {raise "unexpected registration"}
 fn commit(self:Self)->String {"source"}
}
fn choose(ready:bool)->String {
 native:=__able_await_default(fn()->i64 {11_i64})
 result:=await([Source {ready},native])
 result match {case number:i64=>` + "`" + `native ${number+1_i64}` + "`" + `,case text:String=>text}
}
fn main(){first:=spawn {choose(false)};print(first.value());second:=spawn {choose(true)};print(second.value())}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "native 12\nsource\n" {
		t.Fatalf("native/source joined results: %q", got)
	}
}
