package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// A type guard cannot silently narrow a numeric value just because this value
// happens to fit. Whole-type integer widening and f32 -> f64 remain compatible.
func numericPatternTypeCompatible(name string, value runtime.Value) (bool, bool) {
	integerTarget, targetInteger := lookupIntegerInfo(runtime.IntegerType(name))
	targetFloat := name == "f32" || name == "f64"
	if !targetInteger && !targetFloat {
		return false, false
	}
	value = unwrapInterfaceValue(value)
	if source, _, ok := bytecodeRawIntegerValueInfo(value); ok {
		return integerPatternWidening(source, integerTarget.kind, name, targetInteger), true
	}
	if _, source, ok := bytecodeDirectRawFloatValue(value); ok {
		return targetFloat && (source == runtime.FloatType(name) || source == runtime.FloatF32 && name == "f64"), true
	}
	value = bytecodeSlotReadValue(value)
	switch v := value.(type) {
	case *runtime.IntegerValue:
		if v != nil {
			return integerPatternWidening(v.TypeSuffix, integerTarget.kind, name, targetInteger), true
		}
	case runtime.IntegerValue:
		return integerPatternWidening(v.TypeSuffix, integerTarget.kind, name, targetInteger), true
	case *runtime.FloatValue:
		if v != nil {
			return targetFloat && (v.TypeSuffix == runtime.FloatType(name) || v.TypeSuffix == runtime.FloatF32 && name == "f64"), true
		}
	case runtime.FloatValue:
		return targetFloat && (v.TypeSuffix == runtime.FloatType(name) || v.TypeSuffix == runtime.FloatF32 && name == "f64"), true
	}
	return false, true
}

func integerPatternWidening(source, target runtime.IntegerType, name string, targetInteger bool) bool {
	if targetInteger {
		return integerRangeWithinKinds(source, target)
	}
	info, ok := lookupIntegerInfo(source)
	if !ok {
		return false
	}
	bits := info.bits
	if info.signed {
		bits--
	}
	precision := 53
	if name == "f32" {
		precision = 24
	}
	return bits <= precision
}

func numericPatternAllowed(expr ast.TypeExpression, value runtime.Value) bool {
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
		if matched, numeric := numericPatternTypeCompatible(simple.Name.Name, value); numeric {
			return matched
		}
	}
	return true
}

func (i *Interpreter) patternTypeMatches(expr ast.TypeExpression, value runtime.Value) bool {
	return numericPatternAllowed(expr, value) && i.matchesType(expr, value)
}
