package typechecker

import (
	"fmt"
	"math/big"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// An unsuffixed whole number does not choose between the number types of a
// union: `1` may be either number of `u8 | u16`. It is an i32 when it fits one
// and a member takes an i32.

// ambiguousLiteralUnion tells it of a value's type. typeFits asks it, so it
// holds wherever a value meets a type.
func ambiguousLiteralUnion(from, to Type) bool {
	return isPendingIntegerLiteral(from) && len(ambiguousNumbers(to, from.(IntegerType).Literal)) != 0
}

// ambiguousLiteral reports it at the literal, where a type is expected.
func ambiguousLiteral(expr ast.Expression, expected Type) *Diagnostic {
	largest := largestWholeLiteral(expr)
	if largest == nil {
		return nil
	}
	numbers := ambiguousNumbers(expected, largest)
	if len(numbers) == 0 {
		return nil
	}
	if _, single := expr.(*ast.IntegerLiteral); !single {
		largest = nil
	}
	return &Diagnostic{Severity: SeverityError, Node: expr, Message: "typechecker: " + ambiguousNumberMessage(numbers, largest)}
}

// ambiguousNumberMessage names value's suffixed form, or a cast for a compound
// expression (value is nil).
func ambiguousNumberMessage(numbers []string, value *big.Int) string {
	advice := fmt.Sprintf("say which with `as %s`", numbers[0])
	if value != nil {
		for _, number := range numbers {
			if bounds, integer := integerBounds[number]; integer && value.Cmp(bounds.min) >= 0 && value.Cmp(bounds.max) <= 0 {
				advice = fmt.Sprintf("write `%s_%s`", value, number)
				break
			}
		}
	}
	return fmt.Sprintf("this number may be %s here; %s", strings.Join(numbers, " or "), advice)
}

// largestWholeLiteral is the largest literal of an untypedNumericExpression
// without floats, and nil for any other expression.
func largestWholeLiteral(expr ast.Expression) *big.Int {
	if !untypedNumericExpression(expr) {
		return nil
	}
	largest, whole := new(big.Int), true
	ast.Walk(expr, func(node ast.Node) bool {
		switch literal := node.(type) {
		case *ast.FloatLiteral:
			whole = false
		case *ast.IntegerLiteral:
			if literal.Value != nil && literal.Value.CmpAbs(largest) > 0 {
				largest = literal.Value
			}
		}
		return whole
	})
	if !whole {
		return nil
	}
	return largest
}

// ambiguousNumbers names the number types of a union, however nested, when
// value does not choose between them.
func ambiguousNumbers(typ Type, value *big.Int) []string {
	if _, union := unionInferenceMembers(typ); !union {
		if _, nullable := normalizeSpecialType(typ).(NullableType); !nullable {
			return nil
		}
	}
	numbers := numberMembers{}
	if !numbers.add(typ) || len(numbers.integers) == 1 || len(numbers.integers) == 0 && len(numbers.floats) < 2 {
		return nil
	}
	small := integerBounds["i32"]
	if numbers.takesI32 && value.Cmp(small.min) >= 0 && value.Cmp(small.max) <= 0 {
		return nil
	}
	return append(numbers.integers, numbers.floats...)
}

type numberMembers struct {
	integers, floats []string
	takesI32         bool
}

// add collects the number types among the members of a union. It is false when
// another member may take a number.
func (n *numberMembers) add(typ Type) bool {
	if members, union := unionInferenceMembers(typ); union {
		for _, member := range members {
			if !n.add(member) {
				return false
			}
		}
		return true
	}
	switch member := normalizeSpecialType(typ).(type) {
	case NullableType:
		return n.add(member.Inner)
	case IntegerType:
		n.integers = append(n.integers, member.Suffix)
		n.takesI32 = n.takesI32 || integerRangeWithin("i32", member.Suffix)
	case FloatType:
		n.floats = append(n.floats, member.Suffix)
	case InterfaceType:
		return member.InterfaceName == "Error"
	case PrimitiveType, StructType, StructInstanceType, ArrayType:
	default:
		return false // an interface or a type parameter
	}
	return true
}
