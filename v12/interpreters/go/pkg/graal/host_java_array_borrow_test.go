package graal

import "testing"

func TestJavaHostPrimitiveArrayWidths(t *testing.T) {
	for _, tt := range []struct{ typ, values, want string }{
		{"i8", "-128_i8,127_i8", "[-128, 127]"},
		{"i16", "-32768_i16,32767_i16", "[-32768, 32767]"},
		{"i32", "-2147483648_i32,2147483647_i32", "[-2147483648, 2147483647]"},
		{"i64", "-9223372036854775808_i64,9223372036854775807_i64", "[-9223372036854775808, 9223372036854775807]"},
		{"u8", "0_u8,127_u8,128_u8,255_u8", "[0, 127, 128, 255]"},
		{"u16", "0_u16,32767_u16,32768_u16,65535_u16", "[0, 32767, 32768, 65535]"},
		{"u32", "0_u32,2147483647_u32,2147483648_u32,4294967295_u32", "[0, 2147483647, 2147483648, 4294967295]"},
		{"bool", "false,true", "[false, true]"},
	} {
		t.Run(tt.typ, func(t *testing.T) {
			source := `extern java fn echo(value:Array ` + tt.typ + `)->Array ` + tt.typ + `{return value;};fn main()->void{a:Array ` + tt.typ + `:=[` + tt.values + `];print(echo(a));print(a)}`
			want := tt.want + "\n" + tt.want + "\n"
			runScopedSource(t, source, want, false)
		})
	}
}

func TestJavaHostPrimitiveArrayBorrowAndLength(t *testing.T) {
	source := `prelude java{final class Saved{static int[] values;}}
 extern java fn keep(value:Array i32)->Array i32{Saved.values=value.clone();value[0]=17;return new int[]{value[0]+1};}
 extern java fn mutate()->void{Saved.values[0]=99;}
 extern java fn echo(value:Array i32)->Array i32{return value;}
 extern java fn length(value:Array i32)->i32{return value.length;}
 fn main()->void{
  a:Array i32:=[3];a.reserve(8);b:=keep(a);mutate();print(a);print(b);print(a.capacity()>=8);b[0]=23;print(a);print(length(a))
  c:Array i32:=[4];d:=echo(c);d[0]=5;print(c);print(d)
  empty:Array i32:=[];empty.reserve(8);copy:=echo(empty);print(copy);print(copy.capacity());print(length(empty))
 }`
	runScopedSource(t, source, "[17]\n[18]\ntrue\n[17]\n1\n[4]\n[5]\n[]\n0\n0\n", false)
}

func TestJavaHostUnsignedArrayRejectsLateAndNegativeValues(t *testing.T) {
	for _, tt := range []struct{ typ, host, invalid string }{
		{"u16", "int", "-1"}, {"u16", "int", "65536"},
		{"u32", "long", "-1L"}, {"u32", "long", "4294967296L"},
	} {
		t.Run(tt.typ+tt.invalid, func(t *testing.T) {
			source := `extern java fn invalid()->Array ` + tt.typ + `{return new ` + tt.host + `[]{1,2,` + tt.invalid + `};};extern java fn result()->!(Array ` + tt.typ + `){return new ` + tt.host + `[]{1,2,` + tt.invalid + `};};fn main()->void{do{invalid();print("wrong")}rescue{case e:Error=>print(e.message())};print(result()or{e=>e.message()})}`
			message := "host integer outside " + tt.typ + "\n"
			runScopedSource(t, source, message+message, false)
		})
	}
}

func TestJavaHostCharacterArrayValidatesUnicodeScalars(t *testing.T) {
	source := `extern java fn valid(value:Array char)->Array char{return value;}
 extern java fn invalid(value:i32)->!(Array char){return new int[]{'a',value};}
 fn main()->void{print(valid(['a','😀']));for point in [-1,55296,57343,1114112]{print(invalid(point)or{e=>e.message()})}}`
	runScopedSource(t, source, "[a, 😀]\nhost char is not a Unicode scalar\nhost char is not a Unicode scalar\nhost char is not a Unicode scalar\nhost char is not a Unicode scalar\n", false)
}

func TestJavaHostFloatArraysAndNestedPrimitiveArrays(t *testing.T) {
	source := `extern java fn singles()->Array f32{return new float[]{Float.NaN,-0.0f,Float.POSITIVE_INFINITY};}
 extern java fn doubles()->Array f64{return new double[]{Double.NaN,-0.0,Double.NEGATIVE_INFINITY};}
 extern java fn check_singles(values:Array f32)->bool{return Float.isNaN(values[0])&&Float.floatToRawIntBits(values[1])==0x80000000&&values[2]==Float.POSITIVE_INFINITY;}
 extern java fn check_doubles(values:Array f64)->bool{return Double.isNaN(values[0])&&Double.doubleToRawLongBits(values[1])==Long.MIN_VALUE&&values[2]==Double.NEGATIVE_INFINITY;}
 extern java fn nested(values:Array(Array u8))->Array(Array u8){values[0][0]=(byte)255;return values;}
 fn main()->void{print(check_singles(singles()));print(check_doubles(doubles()));rows:Array(Array u8):=[[128_u8]];copy:=nested(rows);print(rows);print(copy);copy[0]or{e=>raise e};print(rows)}`
	runScopedSource(t, source, "true\ntrue\n[[255]]\n[[255]]\n[[255]]\n", false)
}

// A returned String[] becomes the Able array itself: it grows like any other,
// its elements are still checked, and a returned argument stays separate.
func TestJavaHostStringArrayResults(t *testing.T) {
	source := `extern java fn words()->Array String{return new String[]{"a","é€"};}
 extern java fn echo(value:Array String)->Array String{return value;}
 extern java fn broken(kind:i32)->!(Array String){return new String[]{"a",kind==0?null:"\ud800"};}
 fn main()->void{
  a:=words();a.push("z");a[0]="b";print(a);print(words())
  c:Array String:=["x"];d:=echo(c);d[0]="y";d.push("w");print(c);print(d)
  for kind in [0,1]{print(broken(kind) match{case _:Array String=>"accepted",case _:Error=>"rejected"})}
 }`
	runScopedSource(t, source, "[b, é€, z]\n[a, é€]\n[x]\n[y, w]\nrejected\nrejected\n", false)
}
