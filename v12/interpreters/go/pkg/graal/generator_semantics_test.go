package graal

import "testing"

func TestGeneratorPayloadsEmptyContextAndReturn(t *testing.T) {
	source := `struct Item {n:i32}
fn empty()->Iterator i32 {Iterator {gen=>return;gen.yield(9)}}
fn main(){item:=Item {n:1}
 items:=Iterator Item {gen=>gen.yield(item);item.n=3;gen.yield(item);return;gen.yield(Item {n:9})}
 first:=items.next() match {case n:Item=>n,case _=>Item {n:0}}
 print(first.n);items.next();print(first.n);print(items.next() match {case IteratorEnd=>"end",case _=>"bad"})
 nullable:=Iterator {gen=>gen.yield(nil);gen.yield("text")}
 print(nullable.next());print(nullable.next());print(nullable.next())
 units:=Iterator void {gen=>gen.yield(do {})}
 print(units.next());print(units.next());print(empty().next())
 wide:=Iterator u128 {gen=>gen.yield(340282366920938463463374607431768211455_u128)}
 print(wide.next());wide.close()
 numbers:=Iterator f32 {gen=>gen.yield(1.25_f32)};print(numbers.next());numbers.close()
}`
	want := "1\n3\nend\nnil\ntext\n[iterator_end]\nvoid\n[iterator_end]\n[iterator_end]\n340282366920938463463374607431768211455\n1.25\n"
	if got := runJar(t, graalJava(t), compileJar(t, "generator_payloads.able", source)); got != want {
		t.Fatalf("generator payloads: %q, want %q", got, want)
	}
}

func TestGeneratorIterableDefaultAndFreshLoopCaptures(t *testing.T) {
	source := `interface Iterator T for Self {fn next(self:Self)->T|IteratorEnd;fn close(self:Self)->void {}}
interface Iterable T for Self {
 fn each(self:Self,visit:T->void)->void
 fn iterator(self:Self)->Iterator T {Iterator {gen=>self.each(gen.yield)}}
}
struct Values {base:i32}
impl Iterable i32 for Values {fn each(self:Self,visit:i32->void)->void {visit(self.base);visit(self.base+1)}}
fn main(){for n in Values {base:5} {print(n)}
 values:Array (Iterator i32):=[]
 for n in 1..3 {values.push(Iterator i32 {gen=>gen.yield(n)})}
 for iter in values {print(iter.next());iter.close()}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generator_iterable.able", source)); got != "5\n6\n1\n2\n3\n" {
		t.Fatalf("generator Iterable/captures: %q", got)
	}
}

func TestGeneratorCloseExceptionAndPatternCleanup(t *testing.T) {
	source := `fn main(){iter:=Iterator i32 {gen=>do {gen.yield(1)} ensure {print("cleanup");raise "cleanup failed"}}
 print(iter.next());iter.close() rescue {case err:Error=>print(err.message())};iter.close();print(iter.next())
 mixed:=Iterator (i32|String) {gen=>do {gen.yield(2);gen.yield("wrong");gen.yield(3)} ensure {print("pattern closed")}}
 result:=do {for n:i32 in mixed {print(n)}} rescue {case err:Error=>err}
 print(result match {case _:Error=>"mismatch",case _=>"incorrect"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generator_cleanup_failures.able", source)); got != "1\ncleanup\ncleanup failed\n[iterator_end]\n2\npattern closed\nmismatch\n" {
		t.Fatalf("generator cleanup errors: %q", got)
	}
}
