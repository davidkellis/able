package graal

import "testing"

func TestSyncConstructorsRespectNominalDeclarationIdentity(t *testing.T) {
	source := `struct Channel {value:String}
methods Channel {fn new()->Self {Channel {value:"ordinary channel"}}}
struct Mutex {value:String}
methods Mutex {fn new()->Self {Mutex {value:"ordinary mutex"}}}
fn inspect(value:Mutex)->String {value.value}
fn main(){print(Channel.new().value);print(inspect(Mutex.new()))}`
	if got := runJar(t, graalJava(t), compileJar(t, "sync_nominal_constructor.able", source)); got != "ordinary channel\nordinary mutex\n" {
		t.Fatalf("ordinary constructor identity: %q", got)
	}
}

func TestSyncConstructorsPreserveKernelAliasesAndDefinitionValues(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Channel::Pipe,Mutex::Gate,Awaitable,AwaitWaker,AwaitRegistration}
fn main() {
 Factory:=Pipe
 channel:Pipe i32:=Factory.new(1)
 channel.send(7_i32);print(channel.receive())
 Lock:=Gate
 mutex:Gate:=Lock.new()
 mutex.lock();mutex.unlock();print("aliased")
}`})
	runImplementationEntry(t, entry, "7\naliased\n")
}

func TestKernelSyncFunctionExportsPreserveAliasesAndLocalShadowing(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Channel,Awaitable,AwaitWaker,AwaitRegistration,send::put,receive::take,await_receive::receive_arm}
fn main() {
 channel:Channel i32:=Channel.new(1)
 put(channel,7_i32)
 print(take(channel))
 put(channel,8_i32)
 arm:Awaitable String:=receive_arm(channel,fn(value:?i32)->String {value match {case 8_i32=>"received",case _=>"wrong"}})
 task:=spawn {await [arm]};print(task.value())
 put:fn(String)->String:=fn(value:String)->String {value}
 print(put("local"))
}`})
	runImplementationEntry(t, entry, "7\nreceived\nlocal\n")
}
