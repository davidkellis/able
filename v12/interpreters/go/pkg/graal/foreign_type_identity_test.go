package graal

import "testing"

func TestForeignInterfaceDeclarationIdentitySharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_31_dyn_declaration_identity/main.able", "false\n7\nfalse\n9\ntrue\n")
}
