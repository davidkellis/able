package typechecker

import (
	"math/big"
)

type intBounds struct {
	min    *big.Int
	max    *big.Int
	bits   int
	signed bool
}

func signedBounds(bits int) intBounds {
	max := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(bits-1)), nil)
	max.Sub(max, big.NewInt(1))
	min := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(bits-1)), nil)
	min.Neg(min)
	return intBounds{min: min, max: max, bits: bits, signed: true}
}

func unsignedBounds(bits int) intBounds {
	max := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(bits)), nil)
	max.Sub(max, big.NewInt(1))
	return intBounds{min: big.NewInt(0), max: max, bits: bits, signed: false}
}

var signedIntegerOrder = []string{"i8", "i16", "i32", "i64", "isize", "i128"}
var unsignedIntegerOrder = []string{"u8", "u16", "u32", "u64", "usize", "u128"}

var integerBounds = map[string]intBounds{
	"i8":    signedBounds(8),
	"i16":   signedBounds(16),
	"i32":   signedBounds(32),
	"i64":   signedBounds(64),
	"isize": signedBounds(64),
	"i128":  signedBounds(128),
	"u8":    unsignedBounds(8),
	"u16":   unsignedBounds(16),
	"u32":   unsignedBounds(32),
	"u64":   unsignedBounds(64),
	"usize": unsignedBounds(64),
	"u128":  unsignedBounds(128),
}

func integerInfo(name string) (intBounds, bool) {
	info, ok := integerBounds[name]
	return info, ok
}

func isSignedInteger(name string) bool {
	info, ok := integerBounds[name]
	return ok && info.signed
}

func integerBitsFor(name string) (int, bool) {
	info, ok := integerBounds[name]
	if !ok {
		return 0, false
	}
	return info.bits, true
}

func smallestSignedFor(bits int) (string, bool) {
	for _, name := range signedIntegerOrder {
		info := integerBounds[name]
		if info.bits >= bits {
			return name, true
		}
	}
	return "", false
}

func smallestUnsignedFor(bits int) (string, bool) {
	for _, name := range unsignedIntegerOrder {
		info := integerBounds[name]
		if info.bits >= bits {
			return name, true
		}
	}
	return "", false
}

func isUnknownType(t Type) bool {
	if t == nil {
		return true
	}
	_, ok := t.(UnknownType)
	return ok
}

func isUnknownFunctionSignature(fn FunctionType) bool {
	return len(fn.Params) == 0 && isUnknownType(fn.Return)
}

func isTypeParameter(t Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.(TypeParameterType)
	return ok
}

func isIntegerType(t Type) bool {
	return typeSatisfiesExpandedUnion(t, isLeafIntegerType)
}

func isFloatType(t Type) bool {
	return typeSatisfiesExpandedUnion(t, isLeafFloatType)
}

func typeCanBeNil(t Type) bool {
	if t == nil {
		return true
	}
	switch val := t.(type) {
	case UnknownType:
		return true
	case PrimitiveType:
		return val.Kind == PrimitiveNil
	case NullableType:
		return true
	case UnionLiteralType:
		for _, member := range val.Members {
			if typeCanBeNil(member) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func isNumericType(t Type) bool {
	return typeSatisfiesExpandedUnion(t, isLeafNumericType)
}

func typeSatisfiesExpandedUnion(t Type, predicate func(Type) bool) bool {
	if t == nil {
		return false
	}
	t = expandAliasForUnion(t)
	switch val := t.(type) {
	case UnionLiteralType:
		if len(val.Members) == 0 {
			return false
		}
		for _, member := range val.Members {
			if !typeSatisfiesExpandedUnion(member, predicate) {
				return false
			}
		}
		return true
	case NullableType:
		return false
	default:
		return predicate(t)
	}
}

func isLeafIntegerType(t Type) bool {
	switch val := t.(type) {
	case IntegerType:
		return true
	case PrimitiveType:
		return val.Kind == PrimitiveInt
	default:
		return false
	}
}

func isLeafFloatType(t Type) bool {
	switch val := t.(type) {
	case FloatType:
		return true
	case PrimitiveType:
		return val.Kind == PrimitiveFloat
	default:
		return false
	}
}

func isLeafNumericType(t Type) bool {
	return isRatioType(t) || isLeafIntegerType(t) || isLeafFloatType(t)
}

func isBoolType(t Type) bool {
	if t == nil {
		return false
	}
	if prim, ok := t.(PrimitiveType); ok {
		return prim.Kind == PrimitiveBool
	}
	return false
}

func isStringType(t Type) bool {
	if t == nil {
		return false
	}
	if prim, ok := t.(PrimitiveType); ok {
		return prim.Kind == PrimitiveString
	}
	return false
}

func isInterfaceLikeType(t Type) bool {
	if t == nil {
		return false
	}
	switch v := t.(type) {
	case InterfaceType:
		return true
	case AppliedType:
		return isInterfaceLikeType(v.Base)
	default:
		return false
	}
}

func isPrimitiveInt(t Type) bool {
	if t == nil {
		return false
	}
	if prim, ok := t.(PrimitiveType); ok {
		return prim.Kind == PrimitiveInt
	}
	return false
}

func isRatioType(t Type) bool {
	switch v := t.(type) {
	case StructType:
		return v.StructName == "Ratio" && ratioFields(v.Fields)
	case StructInstanceType:
		return v.StructName == "Ratio" && ratioFields(v.Fields)
	default:
		return false
	}
}

// ratioFields tells the kernel's Ratio from a program's own struct of that name.
func ratioFields(fields map[string]Type) bool {
	return fields == nil || len(fields) == 2 && fields["num"] != nil && fields["den"] != nil
}

func ratioStructType() StructType {
	i64 := IntegerType{Suffix: "i64"}
	return StructType{StructName: "Ratio", Fields: map[string]Type{"num": i64, "den": i64}}
}

func isResultType(t Type) bool {
	if t == nil {
		return false
	}
	if name, ok := unionName(t); ok && name == "Result" {
		return true
	}
	if applied, ok := t.(AppliedType); ok {
		if name, ok := structName(applied.Base); ok && name == "Result" {
			return true
		}
	}
	return false
}
