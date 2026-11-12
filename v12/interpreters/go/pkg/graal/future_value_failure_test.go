package graal

import "testing"

func TestFutureImplicitFailureSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/12_18_future_implicit_failures/main.able", "77\n77\n31\n45\ncancelled\n")
}

func TestSerialCallSuspensionSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/12_19_serial_call_suspension/main.able", "21\n7\n34\n8\n2\n")
}
