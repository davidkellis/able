package graal

import (
	"encoding/base64"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const dynamicResultsPath = "META-INF/able-jvm-results"
const dynamicComparisonsClass = "able/prog/DynamicComparisons"

// A result encoder belongs to the producing declaration and uses the same
// semantic packing as nominal fields. It is linked once, never reflected on a
// hot call, and does not impose a guessed scalar return type on the producer.
func (g *gen) dynamicResultMetadata(functions []*fnSig, entry string) ([]byte, error) {
	var out strings.Builder
	out.WriteString("ABLE-JVM-RESULTS-1\n")
	previous := currentTypes()
	defer previous.activate()
	for _, fn := range functions {
		if fn.generic || fn.fn == nil || (fn.fn.IsPrivate && !dynamicLocalDeclaration(fn)) || fn.home == nil || (!fn.exportedEntry && (!fn.home.dynamicSource || fn.home.full != entry)) {
			continue
		}
		if fn.ret.kind == kindDefinition {
			continue
		}
		fn.home.types.activate()
		for _, raw := range []bool{false, true} {
			value := fn.ret
			observe := !raw && value.kind == kindFuture
			if value.kind == kindVoid {
				value = unitType()
			}
			if err := ensureSemanticOwner(); err != nil {
				return nil, err
			}
			context := *g
			context.fn = fn
			context.file, context.fns, context.structs, context.ifaces, context.generics, context.specs = fn.home.full, fn.home.fnByName, fn.home.structs, fn.home.ifaces, fn.home.generics, fn.home.specs
			class := context.semanticPackerClass(value)
			if observe {
				class += "$Observed"
			}
			found := false
			for _, known := range lambdaClasses {
				found = found || known.name == class
			}
			if !found {
				var body []byte
				var err error
				if observe {
					body, err = context.emitSemanticObservedPacker(class, value)
				} else {
					body, err = context.emitSemanticPacker(class, value)
				}
				if err != nil {
					return nil, err
				}
				lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
			}
			name := fn.jvm
			if raw {
				name += "$value"
			}
			out.WriteString(name + "\t" + strings.ReplaceAll(class, "/", ".") + "\t")
			out.WriteByte('0') // The producer-owned packer performs any observation.
			out.WriteByte('\t')
			out.WriteString(base64.RawURLEncoding.EncodeToString([]byte(dynamicFunctionABI(fn))))
			out.WriteByte('\n')
		}
	}
	return []byte(out.String()), nil
}

func (g *gen) directDynamicResult(expr ast.Expression) bool {
	if _, native := g.nativeDynamicResult(expr); native {
		return false
	}
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return false
	}
	_, found := g.dynFunctionBinding(call.Callee)
	return found
}

func (g *gen) emitComparisonValue(expr ast.Expression) error {
	if call, ok := expr.(*ast.FunctionCall); ok && g.directDynamicResult(expr) {
		_, _, err := g.emitDynScalarCall(call, "operand")
		return err
	}
	value, err := g.emitHandle(expr)
	if err != nil {
		return err
	}
	if value.kind == kindFuture {
		value, err = g.emitFutureValueView(value, expr)
		if err != nil {
			return err
		}
	}
	if err := g.emitSemanticValue(value); err != nil {
		return err
	}
	g.a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
	return nil
}

func (g *gen) emitDynamicComparison(expr *ast.BinaryExpression) (bool, error) {
	if !g.directDynamicResult(expr.Left) && !g.directDynamicResult(expr.Right) {
		g.typeComparedLiterals(expr)
		left, err := g.inferType(expr.Left)
		if err != nil {
			return true, err
		}
		right, err := g.inferComparedOperand(expr, left)
		if err != nil {
			return true, err
		}
		if !g.openOperand(left) && !g.openOperand(right) {
			return false, nil
		}
	}
	return true, g.emitOpenComparison(expr)
}

// comparedWithNil is the other operand of `x == nil`, `nil != x`.
func comparedWithNil(expr *ast.BinaryExpression) (ast.Expression, bool) {
	if expr.Operator != "==" && expr.Operator != "!=" {
		return nil, false
	}
	if _, ok := expr.Right.(*ast.NilLiteral); ok {
		return expr.Left, true
	}
	_, ok := expr.Left.(*ast.NilLiteral)
	return expr.Right, ok
}

// emitOpenComparison compares operands by the types their values have.
func (g *gen) emitOpenComparison(expr *ast.BinaryExpression) error {
	if operand, absence := comparedWithNil(expr); absence && !dynamicCode && activeDeadCode != nil && !activeDeadCode.keepsEntries() {
		// Without dynamic code no value brings its own `PartialEq nil`, so
		// nothing is looked up.
		if err := g.emitComparisonValue(operand); err != nil {
			return err
		}
		g.a.getfield(fieldValueClass, "kind", "I")
		g.a.iconst(6) // nil
		return g.emitBoolCompare(expr.Operator)
	}
	if integerLiteralValue(expr.Left) != nil && untypedInteger(expr.Left) {
		if err := g.emitBoundaryValue(expr.Left); err != nil {
			return err
		}
	} else if err := g.emitComparisonValue(expr.Left); err != nil {
		return err
	}
	if err := g.emitBoundaryValue(expr.Right); err != nil {
		return err
	}
	_, err := g.emitKernelOperation(func() (valType, error) {
		g.a.ldcString(expr.Operator)
		g.a.ldcString(typeIdentity(integerType(32, false)))
		g.a.invoke(0xb8, dynamicComparisonsClass, "compare", "(L"+fieldValueClass+";L"+fieldValueClass+";Ljava/lang/String;Ljava/lang/String;)Z", false)
		return boolType(), nil
	})
	return err
}
