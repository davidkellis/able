package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestImmediateNativeJoinSelection(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		joined       bool
	}{
		{"array_or", `fn main(){a:Array i64:=[];f:=spawn a.push(7_i64);f.value() or {e=>raise e};print(a.size())}`, true},
		{"array_propagation", `fn main(){a:Array i64:=[];f:=spawn a.push(7_i64);f.value()!}`, true},
		{"integer", `fn main(){n:=255_u8;f:=spawn n.wrapping_add(1_u8);f.value()!}`, true},
		{"string", `fn main(){f:=spawn "abc".contains("b");f.value()}`, true},
		{"intervening_effect", `fn main(){a:Array i64:=[];f:=spawn a.push(7_i64);print("after");f.value()!}`, false},
		{"conditional_join", `fn main(){a:Array i64:=[];f:=spawn a.push(7_i64);if true {f.value()!}}`, false},
		{"cancellation", `fn main(){a:Array i64:=[];f:=spawn a.push(7_i64);f.cancel();f.value()}`, false},
		{"other_handle", `fn main(){a:Array i64:=[];old:=spawn a.push(1_i64);f:=spawn a.push(7_i64);old.value()!;f.value()!}`, false},
		{"blocking_channel", `fn main(){gate:Channel i64:=Channel.new(1);f:=spawn gate.send(7_i64);f.value()!}`, false},
		{"mutex", `fn main(){m:=Mutex.new();f:=spawn m.lock();f.value()!}`, false},
		{"source_method", `struct Bag{value:i64};methods Bag{fn push(self:Self,n:i64)->void{self.value=n}};fn main(){b:=Bag{value:0_i64};f:=spawn b.push(7_i64);f.value()!}`, false},
		{"callback_field", `struct Bag{push:fn(i64)->void};fn main(){b:=Bag{push:fn(n:i64)->void{print(n)}};f:=spawn b.push(7_i64);f.value()!}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jar := compileJar(t, tc.name+".able", tc.source)
			java := graalJava(t)
			output, err := exec.Command(filepath.Join(filepath.Dir(java), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
			if err != nil || strings.Contains(string(output), "Futures.startJoined:") != tc.joined {
				t.Fatalf("joined selection %t: %v\n%s", tc.joined, err, output)
			}
		})
	}
}

func TestImmediateNativeJoinPreservesPreparedAliasesAndFailures(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"aliases", `struct Box{n:i64};fn main(){a:Array Box:=[];saved:=a;b:=Box{n:7_i64};arg:=fn()->Box{print("argument");a=[];b};f:=spawn a.push(arg());f.value() or {e=>raise e};b.n=9_i64;print(saved.size());print(a.size());print((saved.get(0) or {raise "missing"}).n);f.cancel();print(f.value()! ==void)}`, "argument\n1\n0\n9\ntrue\n"},
		{"failure_memoization", `fn main(){a:Array i64:=[7_i64];f:=spawn a.slice(9,11);f.value() or {e=>print(e match{case _:FutureError=>false,case _=>true})};print(f.value() match{case _:FutureError=>false,case _:Error=>true,case _=>false});print(a.get(0) or {0_i64});print(do{future_cancelled();false}rescue{case _:FutureError=>true})}`, "true\ntrue\n7\ntrue\n"},
		{"caller_failure", `fn argument()->i64{print("argument");raise "bad"};fn main(){a:Array i64:=[];do{f:=spawn a.push(argument());f.value()!}rescue{case _:Error=>print("caller")};print(a.size())}`, "argument\ncaller\n0\n"},
		{"parent_context", `fn parent()->bool{a:Array i64:=[];f:=spawn a.push(7_i64);f.value() or {e=>raise e};future_cancelled()};fn main(){task:=spawn parent();print(task.value()!);print(do{future_cancelled();false}rescue{case _:FutureError=>true})}`, "false\ntrue\n"},
		{"nonblocking_handoff", `fn main(){gate:Channel i64:=Channel.new(0);f:=spawn gate.receive();gate.send(7_i64);print(f.value() or {0_i64})}`, "7\n"},
	})
}

func TestJoinedRuntimeRestoresCancelledParentAndWakesObservers(t *testing.T) {
	jar := compileJar(t, "joined_context.able", `fn slow()->i64{future_yield();1};fn main(){spawn slow()}`)
	root := t.TempDir()
	source := `import able.prog.Futures;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;
public class JoinedContext {
 public static void main(String[] args) throws Throwable {
  AtomicReference<FutureTask<Integer>> parent=new AtomicReference<>();
  AtomicReference<Throwable> error=new AtomicReference<>();
  CountDownLatch ready=new CountDownLatch(1),done=new CountDownLatch(1);
  parent.set(Futures.start(()->{
   try {
    ready.await();parent.get().cancel(false);
    FutureTask<Integer> joined=Futures.startJoined(()->Futures.cancelled());
    if(!Futures.value(joined).equals(0))throw new AssertionError("inherited cancellation");
    if(Futures.cancelled()!=1)throw new AssertionError("lost parent");
    AtomicInteger wakes=new AtomicInteger();
    Futures.register(joined,wakes::incrementAndGet);
    joined.cancel(true);joined.run();
    if(wakes.get()!=1||!Futures.value(joined).equals(0))throw new AssertionError("memoization/waker");
   }catch(Throwable failure){error.set(failure);}finally{done.countDown();}
   return 0;
  }));
  ready.countDown();
  if(!done.await(5,TimeUnit.SECONDS))throw new AssertionError("timeout");
  if(error.get()!=null)throw error.get();
  if(Futures.cancelled()!=-1)throw new AssertionError("entry context");
  System.out.println("ok");
 }
}`
	path := filepath.Join(root, "JoinedContext.java")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, path).CombinedOutput(); err != nil {
		t.Fatalf("compile joined context: %v\n%s", err, output)
	}
	if output, err := exec.Command(java, "-XX:ActiveProcessorCount=1", "-cp", jar+string(os.PathListSeparator)+root, "JoinedContext").CombinedOutput(); err != nil || strings.TrimSpace(string(output)) != "ok" {
		t.Fatalf("joined context: %v\n%s", err, output)
	}
}
