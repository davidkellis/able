package graal

import "testing"

func TestFutureValueContextsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_22_future_value_contexts/main.able", "pending\npending\nbounds\n17\n17\n17\n17\n17\nfalse\n1\nelse-if\ntrue\nfalse\nfalse\ntrue\nfalse\nfalse\nguard\nrescue guard\nraised\nmemoized raise\nreturned error\nnested false\nfalse\ncancelled\ndynamic false\nfalse\n7\n7\ntrue\n11\noriginal\nfalse\nfalse\nfalse\ntrue\n2.5\n18446744073709551615\n")
}
