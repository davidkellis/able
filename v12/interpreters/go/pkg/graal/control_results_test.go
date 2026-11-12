package graal

import "testing"

func TestLoopAndBreakpointTailResults(t *testing.T) {
	source := `fn compute(limit:i32)->i32 {breakpoint 'sum {acc:=0;for v in [1,2,3]{acc+=v;if acc>=limit {break 'sum acc}};acc}}
fn forever()->i32 {loop {return 8};"unreachable"}
fn finish()->i32 {breakpoint 'out {loop {break 'out 9};"unreachable"}}
fn while_finish()->i32 {while true {return 10};"unreachable"}
fn main(){print(compute(3));print(compute(10));print(forever());print(finish());print(while_finish())
 print(loop {break});print(breakpoint 'empty {})
 callback:=fn()->i32 {loop {break 7}};print(callback())
 nil_break:=breakpoint 'nil {break 'nil};print(nil_break)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "control_tail_results.able", source)); got != "3\n6\n8\n9\n10\nnil\nvoid\n7\nnil\n" {
		t.Fatalf("loop/breakpoint tail results: %q", got)
	}
}

func TestWhileAndForResultsThroughCleanup(t *testing.T) {
	source := `fn main(){n:=0
 result:=do {while n < 3 {n+=1;do {if n==2 {break 12}} ensure {print(n)}}};print(result)
 print(do {while false {break 2}})
 print(do {while true {break}})
 print(breakpoint 'done {for v in [1,2,3] {if v==2 {break v}}})
 done:=breakpoint 'outer {do {while true {do {break 'outer "done"} ensure {print("inner")}}} ensure {print("outer")};false}
 print(done)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "control_cleanup_results.able", source)); got != "1\n2\n12\nvoid\nnil\n2\ninner\nouter\ndone\n" {
		t.Fatalf("while/for cleanup results: %q", got)
	}
}
