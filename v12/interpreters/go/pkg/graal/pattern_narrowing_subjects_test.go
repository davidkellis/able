package graal

import "testing"

func TestNarrowingDestructureSubjectsSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_02_narrowing_destructure_subjects/main.able",
		"1,2\nnot a point\n5\n-1\n12\n24\n5\nnarrow miss\n")
}
