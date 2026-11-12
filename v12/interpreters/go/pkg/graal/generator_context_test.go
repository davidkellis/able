package graal

import "testing"

func TestGeneratorContextualEmptyAndCallbackInference(t *testing.T) {
	source := `fn visit(callback:i32->void)->void {callback(3);callback(4)}
fn describe(it:Iterator i32)->String {it.next() match {case IteratorEnd=>"empty",case _=>"value"}}
fn main(){print(describe(Iterator {gen=>}))
 typed:=Iterator {gen=>visit(fn(n:i32)->void {local:=n+1;gen.yield(local)})}
 print(typed.next());print(typed.next());print(typed.next())
 inferred:=Iterator {gen=>visit(fn(n){gen.yield(n)})}
 print(inferred.next());inferred.close()
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generator_context.able", source)); got != "empty\n4\n5\n[iterator_end]\n3\n" {
		t.Fatalf("generator contextual inference: %q", got)
	}
}
