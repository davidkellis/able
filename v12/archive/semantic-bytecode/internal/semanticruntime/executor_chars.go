package semanticruntime

import (
	"fmt"
	"unicode/utf8"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) charFromCodepoint(
	arguments []executionValue,
) (executionValue, error) {
	if len(arguments) != 1 {
		return executionValue{}, fmt.Errorf(
			"__able_char_from_codepoint expects one argument",
		)
	}
	value := arguments[0]
	if value.tag() == semanticabi.TagKindInterfaceValue {
		var err error
		value, err = executor.unwrapPrimitiveBridgeInterface(
			value,
			make(map[semanticabi.ObjectID]bool),
		)
		if err != nil {
			return executionValue{}, err
		}
	}
	if value.tag() != semanticabi.TagKindInteger {
		return executionValue{}, fmt.Errorf("codepoint must be an integer")
	}
	aux := value.aux() &^ semanticabi.CellAuxIndirect
	if value.isWide() || value.cell.IsIndirectImmediate() ||
		!directCodepointIntegerAux(aux) {
		return executionValue{}, fmt.Errorf(
			"codepoint must use a direct integer carrier of at most 64 bits",
		)
	}
	kind := integerKind(aux)
	codepoint := value.payload()
	if kind.signed {
		signed := signedValue(codepoint, kind.bits)
		if signed < 0 {
			return executionValue{}, fmt.Errorf(
				"codepoint must be within Unicode range 0..0x10FFFF",
			)
		}
		codepoint = uint64(signed)
	}
	if codepoint > utf8.MaxRune {
		return executionValue{}, fmt.Errorf(
			"codepoint must be within Unicode range 0..0x10FFFF",
		)
	}
	r := rune(codepoint)
	if !utf8.ValidRune(r) {
		return executionValue{}, fmt.Errorf(
			"invalid Unicode codepoint %d",
			codepoint,
		)
	}
	return executionImmediate(semanticabi.TagKindChar, 0, codepoint)
}

func directCodepointIntegerAux(aux uint32) bool {
	switch aux {
	case 0, 1, 2, 3, 4, 6, 7, 8, 9:
		return true
	default:
		return false
	}
}
