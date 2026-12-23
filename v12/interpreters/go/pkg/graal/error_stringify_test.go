package graal

import "testing"

func TestErrorFormattingAcrossUnionCarriers(t *testing.T) {
	source := `union Attempt = Error | i32
fn interface_text(value:Error)->String {` + "`interface: ${value}`" + `}
fn nominal_text(value:Attempt)->String {` + "`nominal: ${value}`" + `}
fn outcome_text(value:!i32)->String {` + "`outcome: ${value}`" + `}
fn main() {
 print(OverflowError { operation: "integer overflow" })
 print(interface_text(OverflowError { operation: "integer overflow" }))
 print(nominal_text(OverflowError { operation: "integer overflow" }))
 print(nominal_text(7_i32))
 print(outcome_text(OverflowError { operation: "integer overflow" }))
 print(outcome_text(9_i32))
}`
	want := "integer overflow\ninterface: integer overflow\nnominal: integer overflow\nnominal: 7\noutcome: integer overflow\noutcome: 9\n"
	if got := runJar(t, graalJava(t), compileJar(t, "error_text.able", source)); got != want {
		t.Fatalf("error formatting: got %q, want %q", got, want)
	}
}
