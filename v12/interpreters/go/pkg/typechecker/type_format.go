package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Type text follows the source grammar (spec §4.1.2, §4.3): `?T`, `!T`,
// `A | B`, `Array i32`, `(A, B) -> R`. Combined shorthands and nested
// applications are parenthesized (`?(!T)`, `Map String (Array i32)`).

// typePrecedence orders how tightly a printed type binds, loosest first.
type typePrecedence int

const (
	precUnion typePrecedence = iota
	precArrow
	precApplication
	precPrefix
	precAtom
)

// formattedType is printed type text plus the precedence of its outer form.
type formattedType struct {
	text string
	prec typePrecedence
}

func atomText(text string) formattedType { return formattedType{text: text, prec: precAtom} }

// wrap parenthesizes text whose outer form binds looser than min.
func (f formattedType) wrap(min typePrecedence) string {
	if f.prec < min {
		return "(" + f.text + ")"
	}
	return f.text
}

// prefixOperand formats the operand of `?` or `!`; anything but an atom is
// parenthesized, so combined shorthands read `?(!T)` as the spec writes them.
func (f formattedType) prefixOperand() string {
	return f.wrap(precAtom)
}

func applicationText(base string, args []formattedType) formattedType {
	if len(args) == 0 {
		return atomText(base)
	}
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, base)
	for _, arg := range args {
		parts = append(parts, arg.wrap(precPrefix))
	}
	return formattedType{text: strings.Join(parts, " "), prec: precApplication}
}

func unionText(members []formattedType) formattedType {
	if len(members) == 0 {
		return atomText("Union")
	}
	if len(members) == 1 {
		return members[0]
	}
	parts := make([]string, len(members))
	for i, member := range members {
		parts[i] = member.wrap(precApplication)
	}
	return formattedType{text: strings.Join(parts, " | "), prec: precUnion}
}

func functionText(params []formattedType, ret formattedType) formattedType {
	parts := make([]string, len(params))
	for i, param := range params {
		parts[i] = param.text
	}
	return formattedType{
		text: "(" + strings.Join(parts, ", ") + ") -> " + ret.wrap(precArrow),
		prec: precArrow,
	}
}

func nullableText(inner formattedType) formattedType {
	return formattedType{text: "?" + inner.prefixOperand(), prec: precPrefix}
}

func resultText(inner formattedType) formattedType {
	return formattedType{text: "!" + inner.prefixOperand(), prec: precPrefix}
}

// typePrinter renders checker types.
type typePrinter struct{}

func (p typePrinter) list(types []Type) []formattedType {
	out := make([]formattedType, len(types))
	for i, t := range types {
		out[i] = p.format(t)
	}
	return out
}

func (p typePrinter) format(t Type) formattedType {
	if t == nil {
		return atomText("Unknown")
	}
	switch val := t.(type) {
	case UnknownType:
		return atomText("Unknown")
	case PrimitiveType:
		return atomText(primitiveTypeText(val))
	case IntegerType:
		if val.Suffix != "" {
			return atomText(val.Suffix)
		}
		return atomText("int")
	case FloatType:
		if val.Suffix != "" {
			return atomText(val.Suffix)
		}
		return atomText("float")
	case TypeParameterType:
		if val.ParameterName == "" {
			return atomText("Unknown")
		}
		return atomText(namespaceParameterLabel(val.ParameterName))
	case StructType:
		return atomText(structLabel(val))
	case StructInstanceType:
		return applicationText(structLabel(StructType{StructName: val.StructName, Package: val.Package, Fields: val.Fields}), typePrinter{}.list(val.TypeArgs))
	case InterfaceType:
		return atomText(val.InterfaceName)
	case AliasType:
		target := typePrinter{}.format(val.Target).text
		if target == "" {
			target = "<unknown>"
		}
		return formattedType{text: "type alias -> " + target, prec: precUnion}
	case UnionType:
		if inner, ok := resultUnionSuccess(val); ok {
			return resultText(p.format(inner))
		}
		if len(val.arguments) != 0 && len(val.TypeParams) == 0 {
			arguments := make([]formattedType, len(val.arguments))
			for i, argument := range val.arguments {
				arguments[i] = p.format(argument)
			}
			return applicationText(val.UnionName, arguments)
		}
		return atomText(val.UnionName)
	case ArrayType:
		return applicationText("Array", []formattedType{p.format(val.Element)})
	case NullableType:
		return nullableText(p.format(val.Inner))
	case RangeType:
		return applicationText("Range", []formattedType{p.format(val.Element)})
	case IteratorType:
		return applicationText("Iterator", []formattedType{p.format(val.Element)})
	case FutureType:
		return applicationText("Future", []formattedType{p.format(val.Result)})
	case AppliedType:
		if isResultBase(val.Base) && len(val.Arguments) == 1 {
			return resultText(p.format(val.Arguments[0]))
		}
		base := p.format(val.Base)
		if len(val.Arguments) == 0 {
			return base
		}
		return applicationText(base.wrap(precApplication), p.list(val.Arguments))
	case UnionLiteralType:
		return unionText(p.list(val.Members))
	case FunctionType:
		return functionText(p.list(val.Params), p.format(val.Return))
	case FunctionOverloadType:
		return atomText("<function overload>")
	case ImplementationNamespaceType:
		if val.Impl != nil && val.Impl.ImplName != "" {
			return atomText(val.Impl.ImplName)
		}
		return atomText("implementation")
	}
	return atomText(t.Name())
}

func primitiveTypeText(val PrimitiveType) string {
	switch val.Kind {
	case PrimitiveBool:
		return "bool"
	case PrimitiveChar:
		return "char"
	case PrimitiveString:
		return "String"
	case PrimitiveIoHandle:
		return "IoHandle"
	case PrimitiveProcHandle:
		return "ProcHandle"
	case PrimitiveNil:
		return "nil"
	case PrimitiveInt:
		return "int"
	case PrimitiveFloat:
		return "float"
	default:
		return strings.ToLower(string(val.Kind))
	}
}

// isResultBase reports whether an applied type's base is `Result`, the
// type `!T` names.
func isResultBase(base Type) bool {
	switch b := base.(type) {
	case StructType:
		return b.StructName == "Result"
	case UnionType:
		return b.UnionName == "Result"
	}
	return false
}

// resultUnionSuccess returns T for an instantiated `union Result T = Error | T`.
func resultUnionSuccess(u UnionType) (Type, bool) {
	if u.UnionName != "Result" || len(u.TypeParams) != 0 || len(u.Variants) != 2 {
		return nil, false
	}
	var success Type
	errors := 0
	for _, variant := range u.Variants {
		if iface, ok := variant.(InterfaceType); ok && iface.InterfaceName == "Error" {
			errors++
			continue
		}
		success = variant
	}
	if errors != 1 || success == nil {
		return nil, false
	}
	return success, true
}

// typeName returns a human-readable identifier for a type, tolerating nil.
// UnionArguments are the type arguments of an instance of a generic union.
func UnionArguments(union UnionType) []Type { return union.arguments }

func typeName(t Type) string {
	return formatType(t)
}

func formatType(t Type) string {
	return typePrinter{}.format(t).text
}

// formatTypeExpressionNode renders a type expression in source spelling.
// TypeExpressionText is a type as it is written.
func TypeExpressionText(expr ast.TypeExpression) string { return formatTypeExpressionNode(expr) }

func formatTypeExpressionNode(expr ast.TypeExpression) string {
	return formatTypeExpression(expr).text
}

func formatTypeExpression(expr ast.TypeExpression) formattedType {
	if expr == nil {
		return atomText("unknown")
	}
	switch node := expr.(type) {
	case *ast.SimpleTypeExpression:
		name := identifierName(node.Name)
		if name == "" {
			return atomText("unknown")
		}
		return atomText(name)
	case *ast.GenericTypeExpression:
		base := formatTypeExpression(node.Base)
		if len(node.Arguments) == 0 {
			return base
		}
		args := make([]formattedType, len(node.Arguments))
		for i, arg := range node.Arguments {
			args[i] = formatTypeExpression(arg)
		}
		return applicationText(base.wrap(precApplication), args)
	case *ast.FunctionTypeExpression:
		params := make([]formattedType, len(node.ParamTypes))
		for i, param := range node.ParamTypes {
			params[i] = formatTypeExpression(param)
		}
		return functionText(params, formatTypeExpression(node.ReturnType))
	case *ast.NullableTypeExpression:
		return nullableText(formatTypeExpression(node.InnerType))
	case *ast.ResultTypeExpression:
		return resultText(formatTypeExpression(node.InnerType))
	case *ast.UnionTypeExpression:
		members := make([]formattedType, len(node.Members))
		for i, member := range node.Members {
			members[i] = formatTypeExpression(member)
		}
		return unionText(members)
	case *ast.WildcardTypeExpression:
		return atomText("_")
	default:
		return atomText("unknown")
	}
}
