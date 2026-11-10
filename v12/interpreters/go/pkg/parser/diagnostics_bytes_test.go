package parser

import (
	"errors"
	"testing"
)

func TestParseDiagnosticsRetainByteOffsetsAndEOF(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, tc := range []struct {
		name, source string
		start, end   uint
		incomplete   bool
	}{
		{"missing", "x :=", 4, 4, true},
		{"unfinished_function", "fn broken(", 0, 10, true},
		{"unicode_before_error", "π := 1\n]\n7_i64", 8, 9, false},
		{"unicode_and_crlf", "π := 1\r\n]\r\n7_i64", 9, 10, false},
		{"unfinished_string", "\"π", 0, 3, true},
		{"unexpected_closer", "x := )", 0, 6, false},
		{"unexpected_inner_closer", "fn f() { ]", 0, 10, false},
		{"invalid_tail", "fn f() { \\", 0, 10, false},
		{"leading_bom", "\ufefffn main(){}", 0, 3, false},
		{"invalid_utf8", "## \xff", 3, 4, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := p.ParseModule([]byte(tc.source))
			var diagnostic *ParseError
			if !errors.As(err, &diagnostic) {
				t.Fatalf("expected ParseError, got %v", err)
			}
			if diagnostic.StartByte != tc.start || diagnostic.EndByte != tc.end || diagnostic.IsIncomplete != tc.incomplete {
				t.Fatalf("diagnostic %+v; expected bytes %d..%d incomplete=%t", diagnostic, tc.start, tc.end, tc.incomplete)
			}
		})
	}
}
