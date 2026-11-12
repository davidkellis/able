package graal

import "testing"

func TestRescuePreservesArgumentsArraysLoopsAndNestedHandlers(t *testing.T) {
	source := `fn boom()->i128 {raise "boom"}
fn combine(a:bool,b:f32,c:f64,d:i64,e:String,value:i128)->i128 {
  print(a);print(b);print(c);print(d);print(e);value
}
fn main() {
  print(combine(true,1.5_f32,2.5_f64,3_i64,"text",
    (boom() rescue {case _:Error=>7_i128+(boom() rescue {case _:Error=>5_i128})})))
  i:i64:=0
  while i < 2 {
    print(7_i64+((1_i64//0) rescue {case DivisionByZeroError{}=>2_i64}))
    i=i+1
  }
  values:Array i128:=[1_i128,(boom() rescue {case _:Error=>5_i128})]
  print(values[1]!)
}`
	want := "true\n1.5\n2.5\n3\ntext\n12\n9\n9\n5\n"
	if got := runJar(t, graalJava(t), compileJar(t, "rescue_prefix.able", source)); got != want {
		t.Fatalf("rescue evaluation context: %q, want %q", got, want)
	}
}
