package flow

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) integerLiteralEncoding(
	literal *ast.IntegerLiteral,
) (string, uint32, uint32, []byte, error) {
	if literal == nil || literal.Value == nil {
		return "", 0, 0, nil, fmt.Errorf("semanticabi flow: empty integer literal")
	}
	target, checked := lower.checkedPrimitiveLiteralTypes[literal]
	if !checked {
		return integerTypeName(literal.IntegerType), semanticabi.TagKindInteger,
			integerAux(literal.IntegerType), signedMagnitude(literal.Value), nil
	}
	if literal.IntegerType != nil {
		return "", 0, 0, nil, fmt.Errorf(
			"semanticabi flow: checked contextual type %s supplied for explicitly suffixed integer literal",
			target,
		)
	}
	if kind, ok := contextualIntegerKind(target); ok {
		if !contextualIntegerFits(literal.Value, kind) {
			return "", 0, 0, nil, fmt.Errorf(
				"semanticabi flow: contextual integer literal %s does not fit %s",
				literal.Value,
				target,
			)
		}
		return target, semanticabi.TagKindInteger, integerAux(&kind),
			signedMagnitude(literal.Value), nil
	}
	if target != "f32" && target != "f64" {
		return "", 0, 0, nil, fmt.Errorf(
			"semanticabi flow: invalid checked contextual primitive literal type %q",
			target,
		)
	}
	value, _ := new(big.Float).SetInt(literal.Value).Float64()
	aux := uint32(2)
	if target == "f32" {
		value = float64(float32(value))
		aux = 1
	}
	data := make([]byte, 8)
	binary.LittleEndian.PutUint64(data, math.Float64bits(value))
	return target, semanticabi.TagKindFloat, aux, data, nil
}

func contextualIntegerKind(name string) (ast.IntegerType, bool) {
	for _, kind := range []ast.IntegerType{
		ast.IntegerTypeI8, ast.IntegerTypeI16, ast.IntegerTypeI32,
		ast.IntegerTypeI64, ast.IntegerTypeI128, ast.IntegerTypeU8,
		ast.IntegerTypeU16, ast.IntegerTypeU32, ast.IntegerTypeU64,
		ast.IntegerTypeU128,
	} {
		if string(kind) == name {
			return kind, true
		}
	}
	return "", false
}

func contextualIntegerFits(value *big.Int, kind ast.IntegerType) bool {
	if value == nil {
		return false
	}
	bits, signed := contextualIntegerShape(kind)
	if bits == 0 {
		return false
	}
	if signed {
		limit := new(big.Int).Lsh(big.NewInt(1), bits-1)
		minimum := new(big.Int).Neg(new(big.Int).Set(limit))
		maximum := new(big.Int).Sub(new(big.Int).Set(limit), big.NewInt(1))
		return value.Cmp(minimum) >= 0 && value.Cmp(maximum) <= 0
	}
	maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), bits), big.NewInt(1))
	return value.Sign() >= 0 && value.Cmp(maximum) <= 0
}

func contextualIntegerShape(kind ast.IntegerType) (uint, bool) {
	switch kind {
	case ast.IntegerTypeI8:
		return 8, true
	case ast.IntegerTypeI16:
		return 16, true
	case ast.IntegerTypeI32:
		return 32, true
	case ast.IntegerTypeI64:
		return 64, true
	case ast.IntegerTypeI128:
		return 128, true
	case ast.IntegerTypeU8:
		return 8, false
	case ast.IntegerTypeU16:
		return 16, false
	case ast.IntegerTypeU32:
		return 32, false
	case ast.IntegerTypeU64:
		return 64, false
	case ast.IntegerTypeU128:
		return 128, false
	default:
		return 0, false
	}
}
