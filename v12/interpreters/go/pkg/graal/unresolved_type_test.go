package graal

import (
	"strings"
	"testing"
)

func TestUnresolvedTypeDiagnostic(t *testing.T) {
	for _, tc := range []struct{ typ, missing string }{
		{"Duration", "Duration"},
		{"Deque i32", "Deque"},
		{"Array Duration", "Duration"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			source := "fn main() { x: " + tc.typ + " := 1; print(x) }"
			_, err := compileSource("missing.able", []byte(source))
			if err == nil || !strings.Contains(err.Error(), "cannot resolve type "+tc.missing) || !strings.Contains(err.Error(), "imports") {
				t.Fatalf("expected an import hint for %s, got %v", tc.missing, err)
			}
		})
	}
}
