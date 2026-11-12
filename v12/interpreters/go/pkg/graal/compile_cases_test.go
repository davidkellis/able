package graal

type compileRunCase struct{ name, src, want string }

func compileRunCases() []compileRunCase {
	var cases []compileRunCase
	cases = append(cases, compileRunCases1()...)
	cases = append(cases, compileRunCases2()...)
	// Spec 5.3 returns a falsy Error on mismatch, including statement position.
	// The Go compiler currently raises instead, so it is not an output oracle.
	cases = append(cases, compileRunCase{"patternmiss", patternMissParitySource, "grace\nada\nkept\n"})
	return cases
}
