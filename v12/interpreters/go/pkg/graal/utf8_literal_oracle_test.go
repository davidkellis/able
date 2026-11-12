package graal

import (
	"testing"
	"unicode/utf8"

	"able/interpreter-go/pkg/ast"
)

func TestUTF8ConstantLiteralProofMatchesUnicodeOracle(t *testing.T) {
	g := &gen{}
	check := func(input []byte) {
		elements := make([]ast.Expression, len(input))
		for index, value := range input {
			elements[index] = ast.Int(int64(value))
		}
		if got, want := g.validUTF8Literal(ast.Arr(elements...)), utf8.Valid(input); got != want {
			t.Fatalf("literal proof %x=%v, want %v", input, got, want)
		}
	}
	check(nil)
	for a := 0; a < 256; a++ {
		check([]byte{byte(a)})
		for b := 0; b < 256; b++ {
			check([]byte{byte(a), byte(b)})
		}
	}
	for value := rune(0); value <= utf8.MaxRune; value++ {
		if value >= 0xd800 && value <= 0xdfff {
			continue
		}
		check(utf8.AppendRune(nil, value))
	}
	for _, prefix := range [][]byte{{0xe0}, {0xed}, {0xf0}, {0xf4}} {
		for second := 0; second < 256; second++ {
			input := []byte{prefix[0], byte(second), 0x80}
			if prefix[0] >= 0xf0 {
				input = append(input, 0x80)
			}
			check(input)
		}
	}
}
