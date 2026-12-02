package graal

import "testing"

func TestDynamicKernelArraysSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_60_dynamic_kernel_arrays/main.able",
		"3\n2\nwrong element type\n40\n3\n4\nwrong element type\n40\n")
}
