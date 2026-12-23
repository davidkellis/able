package graal

import "testing"

func TestKernelArrayMetadataFieldsPreserveWidthsAliasesAndMethods(t *testing.T) {
	source := `
fn width(value:i32)->i32 {value}
fn length(value:Array i32)->i32 {99}
fn source()->Array i32 {print("source");[7,11]}
fn main() {
  values:Array i32:=Array.with_capacity(8)
  print(width(values.length));print(width(values.allocated))
  values.push(3);values.push(5)
  alias:=values
  print(alias.length);print(values.length());print(values.len())
  print(values.capacity());print(values.length)
  values.pop();print(alias.length)
  values.clear();print(alias.length);print(alias.allocated)
  bytes:=[1_u8,2_u8];print(bytes.allocated)
  bits:=[true,false,true];print(bits.allocated)
  words:=["one","two"];print(words.allocated)
  print(source().length)
}`
	want := "0\n8\n2\n99\n2\n8\n2\n1\n0\n8\n2\n3\n2\nsource\n2\n"
	if got := runJar(t, graalJava(t), compileJar(t, "array_metadata_fields.able", source)); got != want {
		t.Fatalf("metadata output %q, want %q", got, want)
	}
}

func TestSafeMetadataAndFieldsPreserveOperandStack(t *testing.T) {
	source := `
struct Point {x:i32}
struct Box {items:?Array i32}
fn combine(left:i32,right:?i32)->i32 {left+(right or {0})}
fn main() {
  values:?Array i32:=[3,5]
  print(combine(7,values?.length))
  print(combine(11,values?.allocated))
  values=nil
  print(combine(13,values?.length))
  point:?Point:=Point{x:17}
  print(combine(19,point?.x))
  point=nil
  print(combine(23,point?.x))
  box:?Box:=Box{items:[29,31,37]}
  print(combine(41,box?.items?.length))
  box=nil
  print(combine(43,box?.items?.length))
}`
	want := "9\n13\n13\n36\n23\n44\n43\n"
	if got := runJar(t, graalJava(t), compileJar(t, "safe_metadata_prefix.able", source)); got != want {
		t.Fatalf("safe metadata output %q, want %q", got, want)
	}
}

func TestUserArrayNameRetainsOrdinaryNominalFields(t *testing.T) {
	source := `struct Array {length:String,capacity:bool}
fn main(){value:=Array{length:"ordinary",capacity:true};print(value.length);print(value.capacity)}`
	if got := runJar(t, graalJava(t), compileJar(t, "nominal_array_fields.able", source)); got != "ordinary\ntrue\n" {
		t.Fatalf("ordinary nominal fields: %q", got)
	}
}
