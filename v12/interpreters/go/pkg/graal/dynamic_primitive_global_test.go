package graal

import "testing"

func TestPrimitiveDynamicGlobalsInvalidateOnFirstRebinding(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{{"primitive_rebinding", `fn main(){
 p:=dyn.def_package("primitive.globals")!
 p.def("wide:i64:=7_i64;small:u8:=250_u8;fraction:f32:=1.5_f32;precise:f64:=2.5;flag:bool:=false;fn read()->i64{wide+(small as i64)+(fraction as i64)+(precise as i64)+(if flag{1_i64}else{0_i64})}")!
 dynimport primitive.globals.{read}
 sum:=0_i64;i:=0_i64
 while i < 20000_i64 {sum+=read();i+=1_i64}
 print(sum)
 print(p.eval("wide=11_i64;small=7_u8;fraction=2.5_f32;precise=3.5;flag=true;void")==void)
 print(read())
 print(p.eval("small=256_i32") match{case _:Error=>true,case _=>false})
 print(read())
 p.eval("wide=13_i64;fraction=4.5_f32;precise=5.5;flag=false;void") or{e=>raise e}
 print(read())
}`, "5200000\ntrue\n24\ntrue\n24\n29\n"}})
}

func TestPrimitiveDynamicGlobalFloatBitPatterns(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `extern java fn bits32(value:f32)->i64{return Integer.toUnsignedLong(Float.floatToRawIntBits(value));}
extern java fn bits64(value:f64)->u64{return new java.math.BigInteger(Long.toUnsignedString(Double.doubleToRawLongBits(value)));}
fn main(){
 p:=dyn.def_package("primitive.bits")!
 p.def("first:f32:=-0.0_f32;second:f64:=-0.0;fn read32()->f32{first};fn read64()->f64{second}")!
 dynimport primitive.bits.{read32,read64}
 print(bits32(read32()));print(bits64(read64()))
 p.eval("first=0.0_f32;second=0.0;void") or{e=>raise e}
 print(bits32(read32()));print(bits64(read64()))
 p.eval("first=-0.0_f32;second=-0.0;void") or{e=>raise e}
 print(bits32(read32()));print(bits64(read64()))
}`
	want := "2147483648\n9223372036854775808\n0\n0\n2147483648\n9223372036854775808\n"
	if got := runJar(t, graalJava(t), compileJar(t, "primitive_bits.able", source)); got != want {
		t.Fatalf("float bits: got %q, want %q", got, want)
	}
}
