package parser

import (
	"strings"
	"testing"
)

func TestSourceRequiresUTF8WithoutBOM(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, tc := range []struct {
		name   string
		source string
		want   string
	}{
		{"leading_bom", "\ufefffn main() {}", "byte order mark"},
		{"invalid_comment", "## invalid byte \xff\nfn main() {}", "UTF-8"},
		{"invalid_literal", "fn main() {print(\"\xff\")}", "UTF-8"},
		{"truncated_scalar", "## truncated \xf0\x90\nfn main() {}", "UTF-8"},
		{"surrogate_scalar", "## surrogate \xed\xa0\x80\nfn main() {}", "UTF-8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := p.ParseModule([]byte(tc.source)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("encoding error %v, want %q", err, tc.want)
			}
		})
	}
	if _, err := p.ParseModule([]byte("fn main() {print(\"\ufeff😀\")}")); err != nil {
		t.Fatalf("valid string data rejected: %v", err)
	}
}
