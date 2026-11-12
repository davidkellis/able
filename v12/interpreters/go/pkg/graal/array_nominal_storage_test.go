package graal

import "testing"

func TestArrayInterfaceElementConversions(t *testing.T) {
	source := `interface Read for Self {fn read(self:Self)->i32}
struct Item {n:i32}
impl Read for Item {fn read(self:Self)->i32 {self.n}}
fn main(){first:=Item {n:1};second:=Item {n:2}
 values:Array Read:=[first];print((values[0] or {err=>raise err}).read())
 values[0]=second;print((values[0] or {err=>raise err}).read())
 values.push(first);print((values[1] or {err=>raise err}).read())
 values.set(0_i64,first);print((values[0] or {err=>raise err}).read());first.n=4;print((values[1] or {err=>raise err}).read())
 scalar:Array Read:=[first,second];scalar[1]=first
 print((scalar[0] or {err=>raise err}).read()+(scalar[1] or {err=>raise err}).read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "array_nominal_storage.able", source)); got != "1\n2\n1\n1\n4\n8\n" {
		t.Fatalf("array interface storage: %q", got)
	}
}
