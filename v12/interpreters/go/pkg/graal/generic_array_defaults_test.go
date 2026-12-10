package graal

import "testing"

// A default body specialized for a caller's dictionaries (`fold` inside
// `fn f<T>(xs: Array T) where T: Numeric`) must not be mistaken for the
// concrete specialization used elsewhere in the program.
func TestGenericArrayIterableDefaultsSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/14_01_generic_array_iterable_defaults/main.able",
		"10\n10\n10\n4\n2\ntrue\ntrue\n2\n3\n10\n4\n10\n10\n10\n4\n2\ntrue\nfalse\n3\n2\n4\n4\n")
}
