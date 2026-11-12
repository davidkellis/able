package graal

import "testing"

func TestCapturedDictionarySharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_47_captured_implementation_closures/main.able", "7\n1\n11\ntext\n7\nfalse\n11\nvoid\n11\nmissing\n11\nfalse\n11\n")
}
