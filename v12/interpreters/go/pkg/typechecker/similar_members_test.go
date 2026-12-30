package typechecker

import "testing"

func TestSimilarNames(t *testing.T) {
	for _, test := range []struct {
		written, member string
		similar         bool
	}{
		{"len", "len_bytes", true},
		{"len_chars", "len", true},
		{"toUpper", "to_upper", true},
		{"lenght", "length", true},
		{"strats_with", "starts_with", true},
		{"map", "max", false},
		{"get", "set", false},
		{"push", "pop", false},
		{"push", "push", false},
		{"entries", "keys", false},
	} {
		if got := similarNames(test.written, test.member); got != test.similar {
			t.Errorf("similarNames(%q, %q) = %v", test.written, test.member, got)
		}
	}
}
