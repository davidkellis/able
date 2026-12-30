package graal

import "testing"

// One callable interface serves every function type of a shape, and the last
// one built decides its descriptor: a result of kindUnit without its class
// made an invalid class in some compilations, by map order.
func TestCallableUnitResultHasItsClass(t *testing.T) {
	params := []valType{boolType()}
	want := funcType(params, unitType())
	for name, result := range map[string]valType{
		"void":         {kind: kindVoid},
		"bare unit":    {kind: kindUnit},
		"unit by name": unitType(),
	} {
		got := funcType(params, result)
		if got.class != want.class || got.elem.class != unitClass {
			t.Errorf("%s: callable %q returns class %q, want %q returning %q",
				name, got.class, got.elem.class, want.class, unitClass)
		}
		if emitted := funcIfaces[got.class]; emitted.elem.class != unitClass {
			t.Errorf("%s: the emitted interface returns class %q", name, emitted.elem.class)
		}
	}
}
