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

func TestFloatWidthPromotionSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_03_float_width_promotion/main.able",
		"f32\n4.25 f64\nf64\ntrue\ntrue\ntrue\n3.75 f32\n4.5 f32\n2.25 f64\n0.5 f64\n0.75 f32\n1.75 f32\n-0.75 f32\ntrue\n")
}

// Spec 5.2.8: a typed declaration whose value can never have the annotated
// primitive type is a compile error, never a run-time match in static code.
func TestImpossibleScalarDeclarationsDoNotCompile(t *testing.T) {
	for _, source := range []string{
		`fn main(){b: f64 := 2.5;a: f32 := b;print(a)}`,
		`fn main(){b: i64 := 2;a: i32 := b;print(a)}`,
		`fn main(){a: f32 := 2.5_f64;print(a)}`,
		`fn main(){a: String := 4;print(a)}`,
		`fn main(){a: f32 := 1e39;print(a)}`,
	} {
		_, err := compileSource("impossible_scalar.able", []byte(source))
		if err == nil {
			t.Fatalf("impossible declaration compiled: %s", source)
		}
	}
}
