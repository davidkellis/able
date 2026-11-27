package graal

import "testing"

// Spec 16.2: u8 crosses to Java as a two's-complement byte.
func TestJavaHostU8CrossesAsByte(t *testing.T) {
	source := `extern java fn seen(value:u8)->i32 {return value;}
extern java fn echo(value:u8)->u8 {return value;}
extern java fn unsigned(value:u8)->i32 {return Byte.toUnsignedInt(value);}
extern java fn minus_one()->u8 {return (byte)-1;}
extern java fn seen_all(values:Array u8)->String {return java.util.Arrays.toString(values);}
extern java fn echo_all(values:Array u8)->Array u8 {return values;}
extern java fn maybe(value:?u8)->?u8 {return value;}
extern java fn maybe_seen(value:?u8)->i32 {return value==null ? 1000 : (int)value.byteValue();}
extern java fn rows(values:Array (Array u8))->Array (Array u8) {return values;}
extern java fn rows_seen(values:Array (Array u8))->String {return java.util.Arrays.deepToString(values);}
extern java fn ones()->Array (Array u8) {return new byte[][]{{(byte)-1,0},{}};}
fn main() {
 values:Array u8:=[0_u8,127_u8,128_u8,200_u8,255_u8]
 for v in values {print(seen(v));print(echo(v))}
 print(unsigned(200_u8));print(minus_one())
 print(seen_all(values));print(echo_all(values))
 print(maybe(200_u8));print(maybe(nil));print(maybe_seen(200_u8));print(maybe_seen(nil))
 grid:Array (Array u8):=[values,[200_u8]]
 print(rows(grid));print(rows_seen(grid));print(ones())
}`
	want := "0\n0\n127\n127\n-128\n128\n-56\n200\n-1\n255\n200\n255\n" +
		"[0, 127, -128, -56, -1]\n[0, 127, 128, 200, 255]\n" +
		"200\nnil\n-56\n1000\n" +
		"[[0, 127, 128, 200, 255], [200]]\n[[0, 127, -128, -56, -1], [-56]]\n[[255, 0], []]\n"
	if got := runJar(t, graalJava(t), compileJar(t, "java_host_u8_byte.able", source)); got != want {
		t.Fatalf("u8 byte boundary:\n%s\nwant:\n%s", got, want)
	}
}
