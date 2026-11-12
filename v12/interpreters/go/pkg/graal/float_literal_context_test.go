package graal

import "testing"

func TestIntegerLiteralsAdoptFloatContextsSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_01_integer_float_context/main.able",
		"true\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\n")
}

func TestFloatLiteralContextDoesNotRetargetExplicitOrStoredIntegers(t *testing.T) {
	for _, source := range []string{
		`fn accept(value:f32)->f32 {value};fn main(){print(accept(10_i32))}`,
		`fn accept(value:f32)->f32 {value};fn main(){value:=10;print(accept(value))}`,
		`fn accept(value:f32)->f32 {value};fn main(){print(accept(1.0_f64))}`,
		`union Choice=f32|f64;fn ambiguous()->Choice {1};fn main(){}`,
	} {
		if _, err := compileSource("invalid_float_context.able", []byte(source)); err == nil {
			t.Fatalf("unresolved or nonliteral conversion accepted: %s", source)
		}
	}
}

func TestFloatResultKeepsIntegerArgumentContext(t *testing.T) {
	source := `fn sum(n:i32)->f64 {if n==0{1.5_f64}else{sum(n-1)+1.0_f64}};fn main(){print(sum(3))}`
	if got := runJar(t, graalJava(t), compileJar(t, "float_integer_argument.able", source)); got != "4.5\n" {
		t.Fatalf("integer argument in floating body: %q", got)
	}
}
