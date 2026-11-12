package graal

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestJavaHostBlockingAllowsOtherTasks(t *testing.T) {
	source := `prelude java {import java.util.concurrent.*;
final class BlockingHost {static CountDownLatch entered=new CountDownLatch(1); static CountDownLatch released=new CountDownLatch(1);}}
extern java fn wait_host()->i32 {BlockingHost.entered.countDown(); BlockingHost.released.await(); return 21;}
extern java fn entered()->void {BlockingHost.entered.await();}
extern java fn release()->void {BlockingHost.released.countDown();}
extern java fn virtual_thread()->bool {return Thread.currentThread().isVirtual();}
fn main() {
 print(virtual_thread());waiting:=spawn {wait_host()};entered()
 releasing:=spawn {release();7};print(waiting.value());print(releasing.value())
}`
	jar := compileJar(t, "java_host_blocking.able", source)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-Djdk.virtualThreadScheduler.parallelism=1", "-Djdk.virtualThreadScheduler.maxPoolSize=1", "-jar", jar).CombinedOutput()
	if err != nil || string(output) != "true\n21\n7\n" {
		t.Fatalf("blocking host: %v: %s", err, output)
	}
}

func TestJavaHostForbiddenInDynamicPackage(t *testing.T) {
	for _, target := range []string{"java", "go"} {
		entry := writeReexportPackage(t, map[string]string{"main.able": "package dynamic_host\nextern " + target + " fn external()->i32 {return 1;}\nfn main() {}"})
		_, err := compileFileWithContext(entry, entry, true)
		if err == nil || !strings.Contains(err.Error(), "not permitted in dynamic packages") {
			t.Fatalf("dynamic %s extern: %v", target, err)
		}
	}
}
