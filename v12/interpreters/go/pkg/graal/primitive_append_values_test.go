package graal

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrimitiveAppendPreservesSelectedCallables(t *testing.T) {
	for _, tc := range []struct{ name, definitions, body, want string }{
		{"get", `fn get(self:Array i64,idx:i32)->?i64 {print(idx);if idx==1{return nil};self.read_slot(idx)}`, `pour(out,values);print(out)`, "0\n1\n2\n[1, 3]\n"},
		{"push", `fn push(self:Array i64,value:i64)->void {print(value);self.write_slot(self.len(),value+10_i64)}`, `pour(out,values);print(out)`, "1\n2\n3\n[11, 12, 13]\n"},
		{"slot_error", `struct Failed {code:i64}
impl Error for Failed {fn message(self:Self)->String {"failed"} fn cause(self:Self)->?Error {nil}}
fn read_slot(self:Array i64,idx:i32)->i64 {if idx==2{raise Failed{code:17_i64}};self[idx] or {err=>raise err}}
fn get(self:Array i64,idx:i32)->?i64 {
 arr:=self
 count:=arr.len()
 if idx<0 || idx>=count {return nil}
 arr.read_slot(idx)
}`, `do{pour(out,values)}rescue{case err:Failed=>print(err.code)};print(out)`, "17\n[1, 2]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := primitiveAppendLoop + "\n" + tc.definitions + `
fn main()->void {out:Array i64:=[];values:Array i64:=[1_i64,2_i64,3_i64];` + tc.body + `}`
			jar := compileJar(t, "append_selected.able", source)
			if got := runJar(t, graalJava(t), jar); got != tc.want {
				t.Fatalf("selected %s: got %q, want %q", tc.name, got, tc.want)
			}
			dump, err := exec.Command(filepath.Join(filepath.Dir(graalJava(t)), "javap"), "-c", "-p", "-classpath", jar, "able.prog.Program").CombinedOutput()
			if err != nil || strings.Contains(string(dump), "java/lang/System.arraycopy") {
				t.Fatalf("unproved callable was bypassed: %v\n%s", err, dump)
			}
		})
	}
}

func genericPrimitiveAppendLoop() string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(primitiveAppendLoop, "fn pour(", "fn pour<T>("), "Array i64", "Array T"), "value:i64", "value:T")
}

func TestPrimitiveAppendCarrierValues(t *testing.T) {
	var source, want strings.Builder
	source.WriteString(genericPrimitiveAppendLoop() + "\nfn main()->void{\n")
	for i, row := range []struct{ typ, values, text string }{
		{"i8", "-128_i8,127_i8", "[-128, 127]"}, {"u8", "0_u8,255_u8", "[0, 255]"},
		{"i16", "-32768_i16,32767_i16", "[-32768, 32767]"}, {"u16", "0_u16,65535_u16", "[0, 65535]"},
		{"i32", "-2147483648_i32,2147483647_i32", "[-2147483648, 2147483647]"}, {"u32", "0_u32,4294967295_u32", "[0, 4294967295]"},
		{"i64", "-9223372036854775808_i64,9223372036854775807_i64", "[-9223372036854775808, 9223372036854775807]"}, {"u64", "0_u64,18446744073709551615_u64", "[0, 18446744073709551615]"},
		{"bool", "false,true,false", "[false, true, false]"}, {"char", "'a','😀'", "[a, 😀]"},
		{"f32", "1.25_f32,-2.5_f32", "[1.25, -2.5]"}, {"f64", "1.25_f64,-2.5_f64", "[1.25, -2.5]"},
	} {
		fmt.Fprintf(&source, "a%d:Array %s:=[];pour(a%d,[%s]);print(a%d)\n", i, row.typ, i, row.values, i)
		fmt.Fprintln(&want, row.text)
	}
	source.WriteString("}")
	if got := runJar(t, graalJava(t), compileJar(t, "append_carriers.able", source.String())); got != want.String() {
		t.Fatalf("primitive copy carriers: got %q, want %q", got, want.String())
	}
}

func TestPrimitiveAppendFloatingBitPatterns(t *testing.T) {
	source := genericPrimitiveAppendLoop() + `
extern java fn make32(bits:i64)->f32 {return Float.intBitsToFloat((int)bits);}
extern java fn bits32(value:f32)->i64 {return Integer.toUnsignedLong(Float.floatToRawIntBits(value));}
extern java fn make64(bits:i64)->f64 {return Double.longBitsToDouble(bits);}
extern java fn bits64(value:f64)->i64 {return Double.doubleToRawLongBits(value);}
fn main()->void {
 src32:Array f32:=[make32(2139169605_i64),make32(2143363909_i64),-0.0_f32]
 first32:=bits32(src32[0] or {err=>raise err});second32:=bits32(src32[1] or {err=>raise err})
 dst32:Array f32:=[];pour(dst32,src32)
 print(bits32(dst32[0] or {err=>raise err})==first32);print(bits32(dst32[1] or {err=>raise err})==second32);print(bits32(dst32[2] or {err=>raise err}))
 src64:Array f64:=[make64(9218868437227405603_i64),make64(9221115233041090851_i64),-0.0_f64]
 first64:=bits64(src64[0] or {err=>raise err});second64:=bits64(src64[1] or {err=>raise err})
 dst64:Array f64:=[];pour(dst64,src64)
 print(bits64(dst64[0] or {err=>raise err})==first64);print(bits64(dst64[1] or {err=>raise err})==second64);print(bits64(dst64[2] or {err=>raise err}))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "append_float_bits.able", source)); got != "true\ntrue\n2147483648\ntrue\ntrue\n-9223372036854775808\n" {
		t.Fatalf("copy float payloads/sign: %q", got)
	}
}
