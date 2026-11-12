package graal

import "testing"

// Spec 12.3.2: a future is evaluated only where its payload type is required.
// Iterating futures, and generic code instantiated with a future, keep handles.
func TestFutureElementsStayHandlesWhenIterated(t *testing.T) {
	source := `import able.collections.array
import able.core.iteration.{Iterator}
fn last<T>(items: Iterator T) -> ?T {
 acc: ?T := nil
 for value in items { acc = value }
 acc
}
fn main()->void{
 a:Future i64:=spawn do{7_i64}
 b:Future i64:=spawn do{8_i64}
 items:Array(Future i64):=[a,b]
 kept:?(Future i64):=last(items.iterator())
 kept match { case f:Future i64=>print(f.value()or{e=>raise e}), case nil=>print("none") }
 for f in items.iterator() { handle:Future i64:=f; print(handle.value()or{e=>raise e}) }
 first:?(Future i64):=items.reduce{x,y=>x}
 print(first==nil)
 print(items.count{f=>true})
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "8\n7\n8\nfalse\n2\n")
}
