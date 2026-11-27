package graal

import "testing"

func TestDynamicCallTypeMismatchSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/06_10_dynamic_call_type_mismatch/main.able",
		"argument raised\nParameter type mismatch for 'n': expected i64, got String\nReturn type mismatch: expected i64, got String\nnarrowing raised\nunion raised\nnullable raised\nlocal: Parameter type mismatch for 'n': expected i64, got String\n2\nlocal aggregate raised\nbody ran\n42\nbody ran\n3\n0\neither ran\nmaybe ran\n41\n")
}

func TestLaterUseNestedBlocksSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_01_later_use_nested_blocks/main.able", "2\ni32\ni64\n3\n20\nString\n3\n")
}
