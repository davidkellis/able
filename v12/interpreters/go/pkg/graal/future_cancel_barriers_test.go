package graal

import "testing"

func TestFutureCancellationWithChannelBarriers(t *testing.T) {
	for attempt := 0; attempt < 5; attempt++ {
		runImplementationEntry(t, "../../../../fixtures/exec/12_04_future_cancel_barriers/main.able", "cancel seen true\ncancel result consistent true\nresolved first 31\nresolved second 31\nresolved status true\n")
	}
}
