package graal

import "testing"

// Package-qualified type names in every type position (spec 13.4).
func TestQualifiedTypeNamesSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_60_qualified_type_names/main.able",
		"ok fine\noops bad\ndirect\n7\nnamed union\n")
}
