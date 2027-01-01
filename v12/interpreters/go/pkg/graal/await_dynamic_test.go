package graal

import (
	"encoding/json"
	"testing"
)

func TestAwaitDynamicModulesShareReadinessAndRendezvousRuntime(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	definition := `import able.kernel.{Channel,Awaitable,AwaitWaker,AwaitRegistration}
fn step(n:i64)->i64 {
 gate:Channel i64:=Channel.new(0)
 receiver:=spawn {await([gate]) or {raise "closed"}}
 sender:=spawn {gate.send(n);1_i64}
 a:=await(sender)!!
 b:=await(receiver)!!
 a+b
}`
	quoted, err := json.Marshal(definition)
	if err != nil {
		t.Fatal(err)
	}
	source := `fn main(){
 pkg:=dyn.def_package("bench.awaiting")!
 pkg.def(` + string(quoted) + `)!
 dynimport bench.awaiting.{step}
 print(step(41_i64));print(step(6_i64))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "await_dynamic.able", source)); got != "42\n7\n" {
		t.Fatalf("dynamic await runtime: %q", got)
	}
}
