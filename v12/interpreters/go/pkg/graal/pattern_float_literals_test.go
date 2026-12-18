package graal

import "testing"

func TestFloatLiteralPatternsSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/08_01_match_float_literals/main.able",
		"one and a half\ntwo and a quarter\nzero\nother\nother\ntenth\nhalf\nother\ntwo and a half\ntext\nother\ntrue\nfalse\nsome 1.5\nfirst hit 4.0\n")
}
