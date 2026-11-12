package graal

import "testing"

func TestUnwrapOrRaiseSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/11_02_03_unwrap_or_raise/main.able", "43\nalpha\nrescued cannot parse x\nrescued unwrapped nil\nalpha\n")
}
