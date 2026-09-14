package programlower

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func withCheckedPrimitiveLiteralTypes(
	options Options,
	module *driver.Module,
	check typechecker.CheckResult,
) Options {
	options.checkedPrimitiveLiteralTypes = checkedPrimitiveLiteralTypes(module, check)
	return options
}

func checkedPrimitiveLiteralTypes(
	module *driver.Module,
	check typechecker.CheckResult,
) map[ast.Expression]string {
	if module == nil || module.AST == nil {
		return nil
	}
	inferred := check.Inferred[module.Package]
	if len(inferred) == 0 {
		return nil
	}
	result := make(map[ast.Expression]string)
	for node, inferredType := range inferred {
		literal, ok := node.(*ast.IntegerLiteral)
		if !ok || literal == nil || literal.IntegerType != nil || literal.Value == nil {
			continue
		}
		switch target := inferredType.(type) {
		case typechecker.IntegerType:
			if target.Explicit || target.Literal == nil ||
				target.Literal.Cmp(literal.Value) != 0 || target.Suffix == "i32" ||
				!checkedIntegerCarrier(target.Suffix) {
				continue
			}
			result[literal] = target.Suffix
		case typechecker.FloatType:
			if target.Suffix == "f32" || target.Suffix == "f64" {
				result[literal] = target.Suffix
			}
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func checkedIntegerCarrier(name string) bool {
	switch name {
	case "i8", "i16", "i32", "i64", "i128",
		"u8", "u16", "u32", "u64", "u128":
		return true
	default:
		return false
	}
}
