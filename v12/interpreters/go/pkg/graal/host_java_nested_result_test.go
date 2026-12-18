package graal

import "testing"

func TestJavaHostRegistersNestedArraysInsideResult(t *testing.T) {
	source := `prelude java {final class NestedResultHost {static byte[][] saved;}}
extern java fn read()->!Array (Array u8) {byte[][] rows=new byte[][]{{(byte)255,0}};NestedResultHost.saved=new byte[][]{rows[0].clone()};return rows;}
extern java fn mutate()->void {NestedResultHost.saved[0][0]=7;}
fn main() {
 read() match {case rows:Array (Array u8)=>{mutate();print(((rows[0] or {err=>raise err})[0] or {err=>raise err}));print(((rows[0] or {err=>raise err})[1] or {err=>raise err}))},case error:Error=>print(error.message())}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "host_nested_result.able", source)); got != "255\n0\n" {
		t.Fatalf("nested result: %q", got)
	}
}
