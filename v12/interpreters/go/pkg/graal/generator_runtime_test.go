package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestGeneratorRuntimeHandoffCancellationAndTaskContext(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "generator_runtime.able", "fn main() {}")
	dir := t.TempDir()
	file := filepath.Join(dir, "GeneratorRuntimeCheck.java")
	if err := os.WriteFile(file, []byte(generatorRuntimeCheckJava), 0o644); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, file).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	output, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "GeneratorRuntimeCheck").CombinedOutput()
	if err != nil || string(output) != "generator runtime checks passed\n" {
		t.Fatalf("generator runtime: %v\n%s", err, output)
	}
}

const generatorRuntimeCheckJava = `
import able.prog.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;
public class GeneratorRuntimeCheck {
  static void await(CountDownLatch latch) throws Exception {
    if (!latch.await(3,TimeUnit.SECONDS)) throw new AssertionError("generator made no progress");
  }
  public static void main(String[] args) throws Exception {
    AtomicInteger value=new AtomicInteger(), cleaned=new AtomicInteger();
    GeneratorRuntime sequence=new GeneratorRuntime() {
      protected void execute() {
        try {for(int i=1;i<=2000;i++){value.set(i);publish();}}
        finally {cleaned.incrementAndGet();}
      }
    };
    if(value.get()!=0)throw new AssertionError("eager generator");
    try {sequence.publish();throw new AssertionError("escaped driver accepted");}
    catch(KernelFailure expected){}
    for(int i=1;i<=2000;i++)
      if(!sequence.advance()||value.get()!=i)throw new AssertionError("lost or duplicated yield");
    sequence.close();sequence.close();
    if(sequence.advance()||cleaned.get()!=1)throw new AssertionError("cleanup or completion");

    // Closing right after a yield: the producer may see the request before it
    // is parked, and end while close is still at work.
    AtomicInteger closed=new AtomicInteger();
    for(int i=0;i<200000;i++){
      GeneratorRuntime early=new GeneratorRuntime(){
        protected void execute(){try{publish();publish();}finally{closed.incrementAndGet();}}
      };
      early.advance();early.close();
    }
    if(closed.get()!=200000)throw new AssertionError("early close skipped cleanup");

    AtomicInteger context=new AtomicInteger();
    GeneratorRuntime migrated=new GeneratorRuntime(){
      protected void execute(){context.set(Futures.cancelled());publish();context.set(Futures.cancelled());publish();}
    };
    if(!Futures.start(()->migrated.advance(), Void.class, 0).get(3,TimeUnit.SECONDS)||context.get()!=0)
      throw new AssertionError("missing consumer task context");
    if(!migrated.advance()||context.get()!=-1)throw new AssertionError("stale task context");
    migrated.close();

    CountDownLatch entered=new CountDownLatch(1),finished=new CountDownLatch(1);
    GeneratorRuntime cancellable=new GeneratorRuntime(){
      protected void execute(){
        try {entered.countDown();while(Futures.cancelled()==0)Thread.yield();publish();}
        finally {finished.countDown();}
      }
    };
    FutureTask<Boolean> task=Futures.start(()->{try{return cancellable.advance();}finally{cancellable.close();}}, Void.class, 0);
    await(entered);
    task.cancel(true);
    await(finished);
    Futures.flush();
    if(cancellable.advance())throw new AssertionError("cancelled body resumed");
    if(Futures.cancelled()!=-1)throw new AssertionError("leaked task context");
    System.out.println("generator runtime checks passed");
  }
}`
