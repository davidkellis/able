package graal

import "testing"

func TestGeneratorStopReturnEnsureAndEscapedDriver(t *testing.T) {
	source := `fn visit(callback:i32->void)->void {callback(2);print("unreachable callback")}
fn main(){stopped:=Iterator i32 {gen=>do {visit(fn(n:i32)->void {gen.yield(n);gen.stop()})} ensure {print("stopped")}}
 print(stopped.next());print(stopped.next())
 returned:=Iterator i32 {gen=>do {gen.yield(3);return;print("unreachable return")} ensure {print("returned")}}
 print(returned.next());print(returned.next())
 saved:i32->void:=fn(n:i32)->void {}
 escaped:=Iterator i32 {gen=>saved=gen.yield;gen.yield(4);gen.yield(5)}
 print(escaped.next());saved(99) rescue {case _:Error=>print("driver rejected")}
 print(escaped.next());escaped.close()
 task:=spawn {values:=Iterator bool {gen=>future_yield();gen.yield(future_cancelled())};result:=values.next();values.close();result}
 print(task.value())
}`
	want := "2\nstopped\n[iterator_end]\n3\nreturned\n[iterator_end]\n4\ndriver rejected\n5\nfalse\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_driver.able", source)); got != want {
		t.Fatalf("generator driver lifecycle: %q, want %q", got, want)
	}
}
