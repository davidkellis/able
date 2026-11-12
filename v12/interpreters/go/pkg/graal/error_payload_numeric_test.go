package graal

import "testing"

func TestErrorPayloadUnsignedRuntimeFields(t *testing.T) {
	source := `struct IndexError {index:u64,length:u64}
impl Error for IndexError {
 fn message(self:Self)->String {` + "`index ${self.index} out of bounds for length ${self.length}`" + `}
 fn cause(self:Self)->?Error {nil}
}
fn main() {
 error:=IndexError {index:18446744073709551615_u64,length:9223372036854775808_u64}
 do {raise error} rescue {case caught=>{
  print(caught.message())
  caught.value match {case IndexError {index,length}=>{print(index);print(length)},case _=>print("wrong")}
 }}
}`
	want := "index 18446744073709551615 out of bounds for length 9223372036854775808\n18446744073709551615\n9223372036854775808\n"
	if got := runJar(t, graalJava(t), compileJar(t, "able.core.errors", source)); got != want {
		t.Fatalf("unsigned runtime payload: %q", got)
	}
}
