package graal

import "testing"

func TestAwaitProtocolErrorCleanupSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/12_17_await_error_cleanup/main.able", "register\n1\n1\n0\nprobe\n2\n2\n0\ncommit\n2\n2\n1\ncommit\n2\n2\n1\nprobe\nok\n4\n4\n1\n")
}
