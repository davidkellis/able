package graal

import "testing"

func TestCompoundAssignmentRetainsLiteralContexts(t *testing.T) {
	source := `fn main() {
  narrow:u8:=5
  narrow+=1
  print(narrow)
  wide:u128:=18446744073709551616
  wide+=1
  print(wide)
  wide .>>=64
  print(wide)
  signed:i8:=-2
  signed-=(-1)
  print(signed)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "compound_context.able", source)); got != "6\n18446744073709551617\n1\n-1\n" {
		t.Fatalf("compound contexts: %q", got)
	}
}
