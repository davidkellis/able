package graal

import "testing"

func TestGeneratorLazinessCapturesAndStop(t *testing.T) {
	source := `fn describe(value:i32|IteratorEnd)->String {value match {case n:i32=>` + "`" + `value ${n}` + "`" + `,case _=>"end"}}
fn main(){value:=1
 iter:=Iterator i32 {gen=>print("start");gen.yield(value);value+=1;print("resume");gen.yield(value);gen.stop();print("unreachable")}
 print("created");value=3
 print(describe(iter.next()));print(value);print(describe(iter.next()));print(value)
 print(describe(iter.next()));print(describe(iter.next()))
}`
	want := "created\nstart\nvalue 3\n3\nresume\nvalue 4\n4\nend\nend\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_lazy.able", source)); got != want {
		t.Fatalf("generator laziness/capture: %q, want %q", got, want)
	}
}

func TestGeneratorElementInferenceAndCallbackSuspension(t *testing.T) {
	source := `fn visit(callback:i32->void)->void {callback(2);print("between");callback(3)}
fn main(){iter:=Iterator {gen=>count:=1;while count <= 3 {gen.yield(count);count+=1}}
 print(iter.next());print(iter.next());print(iter.next());print(iter.next())
 callback:=Iterator i32 {gen=>visit(gen.yield);print("finished")}
 print(callback.next());print(callback.next());print(callback.next())}`
	want := "1\n2\n3\n[iterator_end]\n2\nbetween\n3\nfinished\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_callback.able", source)); got != want {
		t.Fatalf("generator callbacks: %q, want %q", got, want)
	}
}

func TestGeneratorReturnTypeAndCloseCleanup(t *testing.T) {
	source := `fn make()->Iterator i32 {Iterator {gen=>do {gen.yield(1);gen.yield(2)} ensure {print("cleanup")}}}
fn main(){iter:=make();print(iter.next());iter.close();iter.close();print(iter.next())
 unused:=Iterator i32 {gen=>print("must not start");gen.yield(1)};unused.close();print(unused.next())}`
	want := "1\ncleanup\n[iterator_end]\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_close.able", source)); got != want {
		t.Fatalf("generator close: %q, want %q", got, want)
	}
}

func TestGeneratorImplementsOrdinaryIteratorInterface(t *testing.T) {
	source := `interface Iterator T for Self {
 fn next(self:Self)->T|IteratorEnd
 fn close(self:Self)->void {}
 fn copy(self:Self)->Iterator T {Iterator T {gen=>loop {self.next() match {case IteratorEnd=>{break},case value:T=>gen.yield(value)}}}}
}

fn make()->Iterator i32 {Iterator {gen=>gen.yield(3);gen.yield(4)}}
fn main(){iter:=make().copy();print(iter.next());print(iter.next());print(iter.next());iter.close()}`
	want := "3\n4\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_protocol.able", source)); got != want {
		t.Fatalf("generator Iterator interface: %q, want %q", got, want)
	}
}

func TestGeneratorForProtocolClosesOnBreakAndReturn(t *testing.T) {
	source := `interface Iterator T for Self {fn next(self:Self)->T|IteratorEnd}
fn make()->Iterator i32 {Iterator i32 {gen=>do {gen.yield(2);gen.yield(3)} ensure {print("closed")}}}
fn first()->i32 {for n in make() {return n};0}
fn main(){for n in make(){print(n);break};print(first())
 iter:=Iterator i32 {gen=>for n in 1..3 {gen.yield(n)}}
 for n in iter {if n==2 {continue};print(n)}
}`
	want := "2\nclosed\nclosed\n2\n1\n3\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_for.able", source)); got != want {
		t.Fatalf("generator for cleanup: %q, want %q", got, want)
	}
}

func TestGeneratorFailureReentrancyAndNestedCallbacks(t *testing.T) {
	source := `struct Holder {iter:Iterator i32|nil}
fn main(){iter:=Iterator i32 {gen=>do {gen.yield(1);raise "boom"} ensure {print("cleanup")}}
 print(iter.next());iter.next() rescue {case err:Error=>print("caught")};print(iter.next())
 holder:=Holder {iter:nil}
 recursive:=Iterator i32 {gen=>holder.iter match {case it:Iterator i32=>it.next(),case _=>{}};gen.yield(9)}
 holder.iter=recursive;recursive.next() rescue {case err:Error=>print("reentrant")};print(recursive.next())
 callback:=Iterator i32 {gen=>visit(fn(n:i32)->void {gen.yield(n);print("resumed callback")})}
 print(callback.next());print(callback.next());print(callback.next())
}
fn visit(callback:i32->void)->void {callback(3);callback(4)}`
	want := "1\ncleanup\ncaught\n[iterator_end]\nreentrant\n[iterator_end]\n3\nresumed callback\n4\nresumed callback\n[iterator_end]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_errors.able", source)); got != want {
		t.Fatalf("generator errors/callbacks: %q, want %q", got, want)
	}
}
