package graal

import "testing"

func TestJavaHostOptionalVoidAndInvalidText(t *testing.T) {
	source := `extern java fn optional_unit(value:bool)->?void {return value?HostSupport.Unit.VALUE:null;}
extern java fn result_unit(value:bool)->!void {if(!value) throw host_error("void failure");}
extern java fn invalid_text()->String {return String.valueOf((char)0xd800);}
extern java fn bad_char()->char {return 0xdfff;}
extern java fn optional_array(value:?Array i32)->?Array i32 {if(value==null) return new int[]{3};value[0]=99;return value.clone();}
fn main() {
 print(optional_unit(true));print(optional_unit(false));print(result_unit(true))
 result_unit(false) match {case e:Error=>print(e.message()),case _=>print("wrong")}
 do {invalid_text()} rescue {case e=>print(e.message())}
 do {bad_char()} rescue {case e=>print(e.message())}
 first:=optional_array(nil);first match {case x:Array i32=>print(x[0]),case nil=>print(-1)}
 a:Array i32:=[7];b:=optional_array(a);print(a[0]);b match {case x:Array i32=>print(x[0]),case nil=>print(-1)}
}`
	want := "void\nnil\nvoid\nvoid failure\nhost String contains an unpaired surrogate\nhost char is not a Unicode scalar\n3\n99\n99\n"
	if got := runJar(t, graalJava(t), compileJar(t, "java_host_units.able", source)); got != want {
		t.Fatalf("host units/text: %q", got)
	}
}
