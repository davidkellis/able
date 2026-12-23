package graal

import (
	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitBinary(expr *ast.BinaryExpression) (valType, error) {
	if expr.Operator == "&&" || expr.Operator == "||" || expr.Operator == "!" {
		return valType{}, g.fail(expr, "operator %s is not a binary operator", expr.Operator)
	}
	if isComparison(expr.Operator) {
		// A comparison's expected type is its bool result's; it says nothing
		// about the operands (`check(xs.fold(0) {...} == 7)`).
		previous, hinted := g.hint, g.hinted
		g.hinted = false
		err := g.emitComparison(expr)
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return valType{}, err
		}
		return boolType(), nil
	}
	if result, handled, err := g.emitDynamicArithmetic(expr); handled || err != nil {
		return result, err
	}
	if candidate, value, found, err := g.protocolBinary(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		if _, err := g.emitExpr(expr.Left); err != nil {
			return valType{}, err
		}
		return g.emitProtocolMethod(candidate, value, expr)
	}
	leftType, rightType, err := g.inferNumericOperands(expr)
	if err != nil {
		return valType{}, err
	}
	if typ, numeric := g.numericUnionBinaryType(leftType, rightType, expr.Operator); numeric {
		return g.emitNumericUnionBinary(expr, typ)
	}
	if typ, numeric, err := g.numericUnionDispatchType(expr, leftType, rightType); numeric || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitNumericUnionDispatch(expr, leftType, rightType, typ)
	}
	if expr.Operator == "+" && (leftType.kind == kindString && rightType.kind == kindFieldValue || leftType.kind == kindFieldValue && rightType.kind == kindString) {
		for _, operand := range []ast.Expression{expr.Left, expr.Right} {
			got, err := g.emitExpected(operand, stringType())
			if err != nil {
				return valType{}, err
			}
			if err := g.coerce(got, stringType(), operand); err != nil {
				return valType{}, err
			}
		}
		g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
		return stringType(), nil
	}
	if leftType.numeric() && rightType.numeric() && (leftType.floating() || rightType.floating() || expr.Operator == "/") {
		return g.emitFloatBinary(expr, numericPromotion(leftType, rightType, expr.Operator))
	}
	if (leftType.integer() && rightType.integer()) || (leftType.kind == kindLong && rightType.kind == kindLong) {
		return g.emitIntegerBinary(expr, leftType, rightType)
	}
	left, err := g.emitExpr(expr.Left)
	if err != nil {
		return valType{}, err
	}
	right, err := g.emitExpr(expr.Right)
	if err != nil {
		return valType{}, err
	}
	if expr.Operator == "+" && left.kind == kindString && right.kind == kindString {
		g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
		return stringType(), nil
	}
	if left.kind != kindLong || right.kind != kindLong || !arithmetic(expr.Operator) {
		return valType{}, g.fail(expr, "operator %s does not apply to these operands", expr.Operator)
	}
	if expr.Operator == ".&" || expr.Operator == ".|" || expr.Operator == ".^" || expr.Operator == ".<<" || expr.Operator == ".>>" {
		if err := g.emitBitwise(expr.Operator); err != nil {
			return valType{}, err
		}
		return longType(), nil
	}
	switch expr.Operator {
	case "+":
		g.a.invoke(0xb8, "java/lang/Math", "addExact", "(JJ)J", false)
	case "-":
		g.a.invoke(0xb8, "java/lang/Math", "subtractExact", "(JJ)J", false)
	case "*":
		g.a.invoke(0xb8, "java/lang/Math", "multiplyExact", "(JJ)J", false)
	case "/":
		g.emitCheckedDiv(false)
	case "//":
		g.emitEuclid(euclidQuot)
	case "%":
		g.emitEuclid(euclidRem)
	case "/%":
		g.emitEuclid(euclidPair)
		return divModType(), nil
	case "^":
		g.emitPow()
	}
	return longType(), nil
}

func (g *gen) emitComparison(expr *ast.BinaryExpression) error {
	if handled, err := g.emitDynamicComparison(expr); handled {
		return err
	}
	leftType, err := g.inferType(expr.Left)
	if err != nil {
		return err
	}
	rightType, err := g.inferComparedOperand(expr, leftType)
	if err != nil {
		return err
	}
	leftType = g.designatedValue(expr, leftType)
	if expr.Operator == "==" || expr.Operator == "!=" {
		if hasSelectedNamedProtocol(leftType, "Eq") || hasSelectedNamedProtocol(leftType, "PartialEq") {
			if found, err := g.emitInterfaceEquality(expr, leftType); found || err != nil {
				return err
			}
			return g.fail(expr, "selected equality implementation cannot compare these operands")
		}
	} else if hasSelectedNamedProtocol(leftType, "Ord") || hasSelectedNamedProtocol(leftType, "PartialOrd") {
		if found, err := g.emitInterfaceOrdering(expr, leftType); found || err != nil {
			return err
		}
		return g.fail(expr, "selected ordering implementation cannot compare these operands")
	}
	if expr.Operator != "==" && expr.Operator != "!=" {
		// Ordering applies to the runtime value of an unchecked `?T` operand.
		leftType, rightType = g.dynamicOperatorType(leftType), g.dynamicOperatorType(rightType)
	}
	if typ, numeric, err := g.numericUnionDispatchType(expr, leftType, rightType); numeric || err != nil {
		if err != nil {
			return err
		}
		_, err = g.emitNumericUnionDispatch(expr, leftType, rightType, typ)
		return err
	}
	if handled, err := g.emitUnitComparison(expr, leftType, rightType); handled {
		return err
	}
	if handled, err := g.emitNilComparison(expr, leftType, rightType); handled {
		return err
	}
	if leftType.kind == kindHostHandle && leftType.same(rightType) {
		if expr.Operator != "==" && expr.Operator != "!=" {
			return g.fail(expr, "opaque handles do not support ordering")
		}
		if _, err := g.emitExpr(expr.Left); err != nil {
			return err
		}
		if _, err := g.emitExpr(expr.Right); err != nil {
			return err
		}
		g.a.invoke(0xb6, hostHandlesClass+"$Handle", "equals", "(Ljava/lang/Object;)Z", true)
		if expr.Operator == "!=" {
			g.a.iconst(1)
			g.a.ixor()
		}
		return nil
	}
	if (leftType.character || rightType.character) && !leftType.same(rightType) {
		return g.fail(expr, "char comparisons require char operands")
	}
	if (leftType.integer() && rightType.integer()) || (leftType.kind == kindLong && rightType.kind == kindLong) {
		return g.emitIntegerComparison(expr)
	}
	if leftType.numeric() && rightType.numeric() && (leftType.floating() || rightType.floating()) {
		leftType, rightType = adoptLiteralOperands(expr, leftType, rightType)
		return g.emitFloatComparison(expr, numericPromotion(leftType, rightType, "compare"))
	}
	if found, err := g.emitSingletonEquality(expr, leftType, rightType); found || err != nil {
		return err
	}
	if found, err := g.emitNativeArrayEquality(expr, leftType, rightType); found || err != nil {
		return err
	}
	if found, err := g.emitMapEquality(expr, leftType, rightType); found || err != nil {
		return err
	}
	if found, err := g.emitArrayElementEquality(expr, leftType, rightType); found || err != nil {
		return err
	}
	if found, err := g.emitInterfaceEquality(expr, leftType); found || err != nil {
		return err
	}
	if found, err := g.emitInterfaceOrdering(expr, leftType); found || err != nil {
		return err
	}
	if handled, err := g.emitOutcomeEquality(expr, leftType, rightType); handled {
		return err
	}
	left, err := g.emitExpr(expr.Left)
	if err != nil {
		return err
	}
	right, err := g.emitExpr(expr.Right)
	if err != nil {
		return err
	}
	switch {
	case left.kind == kindLong && right.kind == kindLong:
		return g.emitLongCompare(expr.Operator)
	case left.kind == kindBool && right.kind == kindBool && (expr.Operator == "==" || expr.Operator == "!="):
		return g.emitBoolCompare(expr.Operator)
	case left.kind == kindString && right.kind == kindString && (expr.Operator == "==" || expr.Operator == "!="):
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		if expr.Operator == "!=" {
			g.a.iconst(1)
			g.a.ixor()
		}
		return nil
	case left.kind == kindString && right.kind == kindString:
		g.a.invoke(0xb8, "able/prog/UnicodeOrder", "compare", "(Ljava/lang/String;Ljava/lang/String;)I", false)
		return g.emitBoolFromBranch(longTrueBranch[expr.Operator])
	default:
		return g.fail(expr, "operator %s does not apply to these operands", expr.Operator)
	}
}

func (g *gen) emitLongCompare(op string) error {
	trueOp, ok := longTrueBranch[op]
	if !ok {
		return g.fail(nil, "operator %s is not a comparison", op)
	}
	g.a.lcmp()
	return g.emitBoolFromBranch(trueOp)
}

func (g *gen) emitBoolCompare(op string) error {
	branch := byte(0x9f) // if_icmpeq
	if op == "!=" {
		branch = 0xa0 // if_icmpne
	}
	trueLabel := g.fresh("cmp")
	endLabel := g.fresh("cmpend")
	g.a.ifIcmp(branch, trueLabel)
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.iconst(0)
	g.a.gotoLabel(endLabel)
	g.a.setStack(prefix)
	g.a.label(trueLabel)
	g.a.iconst(1)
	g.a.label(endLabel)
	return nil
}

func (g *gen) emitBoolFromBranch(trueOp byte) error {
	trueLabel := g.fresh("cmp")
	endLabel := g.fresh("cmpend")
	g.a.ifBranch(trueOp, trueLabel)
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.iconst(0)
	g.a.gotoLabel(endLabel)
	g.a.setStack(prefix)
	g.a.label(trueLabel)
	g.a.iconst(1)
	g.a.label(endLabel)
	return nil
}

func (g *gen) emitStructLiteral(expr *ast.StructLiteral) (valType, error) {
	layout, err := g.structLayoutOf(expr)
	if err != nil {
		return valType{}, err
	}
	semantic := g.structLiteralType(expr, layout)
	layout, err = g.valueStructLayout(semantic, layout)
	if err != nil {
		return valType{}, err
	}
	if expr.IsPositional != layout.positional {
		if layout.positional {
			return valType{}, g.fail(expr, "struct %s is written with positional fields", layout.name)
		}
		return valType{}, g.fail(expr, "struct %s is written with named fields", layout.name)
	}
	if len(expr.FunctionalUpdateSources) > 0 {
		if primitiveStringLayout(layout) {
			return g.emitPrimitiveStringUpdate(expr, layout)
		}
		_, err := g.emitStructUpdate(expr, layout)
		return semantic, err
	}
	if _, found, err := g.emitOwnedHashStructLiteral(expr, layout); found || err != nil {
		if err == nil {
			g.emitLiteralCapture(expr, layout, semantic)
		}
		return semantic, err
	}
	staged, err := g.stageStructLiteralFields(expr, layout)
	if err != nil {
		return valType{}, err
	}
	if primitiveStringLayout(layout) {
		return g.emitPrimitiveStringLiteral(staged)
	}
	g.a.newObject(layout.className)
	g.a.dup()
	g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
	for _, field := range layout.fields {
		g.a.dup()
		g.a.aload(staged[field.name].slot)
		g.unbox(field.typ)
		g.putStructField(layout.className, field.name, field.typ)
	}
	g.emitLiteralCapture(expr, layout, semantic)
	return semantic, nil
}

func (g *gen) memberField(layout *structLayout, member ast.Expression) (structField, error) {
	if lit, ok := member.(*ast.IntegerLiteral); ok {
		if !layout.positional {
			return structField{}, g.fail(member, "struct %s has named fields", layout.name)
		}
		if lit == nil || lit.Value == nil || !lit.Value.IsInt64() || lit.Value.Sign() < 0 || lit.Value.Int64() >= int64(len(layout.fields)) {
			return structField{}, g.fail(member, "struct %s has no field at that index", layout.name)
		}
		return layout.fields[lit.Value.Int64()], nil
	}
	id, ok := member.(*ast.Identifier)
	if !ok {
		return structField{}, g.fail(member, "field name must be an identifier")
	}
	if layout.positional {
		return structField{}, g.fail(member, "struct %s fields are numbered", layout.name)
	}
	for _, field := range layout.fields {
		if field.name == id.Name {
			return field, nil
		}
	}
	return structField{}, g.fail(member, "struct %s has no field %s", layout.name, id.Name)
}

func (g *gen) layoutByClass(class string) *structLayout {
	return layoutByClassName(g.structs, class)
}

func (g *gen) inferRawType(expr ast.Expression) (_ valType, err error) {
	defer func() { g.locateFailure(err, expr) }()
	if _, found := g.importedCallableValue(expr); found {
		return dynamicValueType(), nil
	}
	if typ, ok, err := g.placeholderType(expr); ok || err != nil {
		return typ, err
	}
	if found, err := g.abruptOperationType(expr); found || err != nil {
		return valType{kind: kindNever}, err
	}
	switch n := expr.(type) {
	case *ast.AssignmentExpression:
		return g.assignmentType(n)
	case *ast.IntegerLiteral:
		return g.integerLiteralType(n)
	case *ast.FloatLiteral:
		return g.contextualFloatLiteralType(n), nil
	case *ast.CharLiteral:
		return charType(), nil
	case *ast.BooleanLiteral:
		return boolType(), nil
	case *ast.StringLiteral:
		return stringType(), nil
	case *ast.StringInterpolation:
		return stringType(), nil
	case *ast.ImplicitMemberExpression:
		return g.implicitMemberType(n)
	case *ast.Identifier:
		if activeGlobals != nil {
			if field := activeGlobals.byID[n.Name]; field != nil {
				if err := field.infer(); err != nil {
					return valType{}, err
				}
				g.bindings[n.Name] = field.binding()
			}
		}
		if n.Name == "void" {
			return unitType(), nil
		}
		if g.overlay != nil {
			if b, ok := g.overlay[n.Name]; ok {
				return b.typ, nil
			}
		}
		b, ok := g.bindings[n.Name]
		if !ok {
			if typ, found, err := g.localReturnValue(n.Name); found || err != nil {
				return typ, err
			}
			if g.pendingPatternBinding(n.Name) != nil && !g.inDynamicRealm() {
				return valType{}, g.fail(n, "untyped binding %s from a failed pattern needs a type annotation or a typed write", n.Name)
			}
			if typ, ok := g.singletonByName(n.Name); ok {
				return typ, nil
			}
			if typ, ok := g.definitionValue(n.Name); ok {
				return typ, nil
			}
			return g.namedFuncType(n)
		}
		return b.typ, nil
	case *ast.NilLiteral:
		return nilType(), nil
	case *ast.LambdaExpression:
		return g.lambdaType(n)
	case *ast.IteratorLiteral:
		plan, err := g.planGenerator(n)
		if err != nil {
			return valType{}, err
		}
		return plan.family.typ, nil
	case *ast.PropagationExpression:
		return g.outcomeOperandSuccessType(n.Expression)
	case *ast.UnwrapExpression:
		return g.outcomeOperandSuccessType(n.Expression)
	case *ast.OrElseExpression:
		return g.orValueType(n)
	case *ast.RescueExpression:
		if err := g.scanRescue(n); err != nil {
			return valType{}, err
		}
		return g.rescues[n].result, nil
	case *ast.EnsureExpression:
		if err := g.scanEnsure(n); err != nil {
			return valType{}, err
		}
		return g.inferType(n.TryExpression)
	case *ast.MatchExpression:
		if err := g.scanMatch(n); err != nil {
			return valType{}, err
		}
		return g.matchValueType(n)
	case *ast.UnaryExpression:
		if n.Operator == ast.UnaryOperatorNot {
			return boolType(), nil
		}
		if n.Operator == ast.UnaryOperatorNegate || n.Operator == ast.UnaryOperatorBitNot {
			if typ, err := g.inferType(n.Operand); err == nil && (containsOpenFieldCarrier(typ, nil) || g.directDynamicResult(n.Operand)) {
				return fieldValueType(), nil
			}
			if candidate, _, found, err := g.protocolUnary(n); found || err != nil {
				if err != nil {
					return valType{}, err
				}
				return candidate.ret, nil
			}
			return g.inferType(n.Operand)
		}
	case *ast.BinaryExpression:
		if n.Operator == "&&" || n.Operator == "||" {
			return g.logicType(n.Operator, n.Left, n.Right)
		}
		if isComparison(n.Operator) {
			return boolType(), nil
		}
		if _, open, err := g.dynamicArithmeticTypes(n); open || err != nil {
			return fieldValueType(), err
		}
		if candidate, _, found, err := g.protocolBinary(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return candidate.ret, nil
		}
		if n.Operator == "+" {
			left, err := g.inferType(n.Left)
			if err != nil {
				return valType{}, err
			}
			if left.kind == kindString {
				return stringType(), nil
			}
			if left.kind == kindFieldValue {
				right, err := g.inferType(n.Right)
				if err != nil || right.kind == kindString {
					return stringType(), err
				}
			}
		}
		if n.Operator == "/%" {
			left, right, err := g.inferNumericOperands(n)
			if err != nil {
				return valType{}, err
			}
			if typ, numeric, err := g.numericUnionDispatchType(n, left, right); numeric || err != nil {
				return typ, err
			}
			if !left.integer() || !right.integer() {
				return valType{}, g.fail(n, "/%% requires integers")
			}
			typ := integerPromotion(left, right)
			if typ.bits() > 128 {
				return valType{}, g.fail(n, "integer promotion exceeds 128 bits")
			}
			return g.typedDivModType(typ)
		}
		if arithmetic(n.Operator) {
			left, right, err := g.inferNumericOperands(n)
			if err != nil {
				return valType{}, err
			}
			if typ, numeric := g.numericUnionBinaryType(left, right, n.Operator); numeric {
				return typ, nil
			}
			if typ, numeric, err := g.numericUnionDispatchType(n, left, right); numeric || err != nil {
				return typ, err
			}
			return numericPromotion(left, right, n.Operator), nil
		}
	case *ast.FunctionCall:
		defer g.atStaticSite(n)()
		if typ, found, err := g.kernelBridgeType(n, false); found || err != nil {
			return typ, err
		}
		if typ, ok, err := g.futureHelperType(n); ok || err != nil {
			return typ, err
		}
		if isPrint(n) {
			return unitType(), nil
		}
		if rewritten := selfCall(n); rewritten != nil {
			n = rewritten
		}
		if typ, ok, err := g.arrayFactoryType(n); ok || err != nil {
			return typ, err
		}
		if g.openCallableValue(n) {
			return dynamicValueType(), nil
		}
		if target, found, err := g.funcCallValueType(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return *target.elem, nil
		}
		if _, found := g.dynFunctionBinding(n.Callee); found {
			if g.fn != nil && g.fn.name == dynamicEvaluationEntry && g.directDynamicResult(n) {
				return dynamicValueType(), nil
			}
			return g.dynamicCallResult(n), nil
		}
		if mem, ok := n.Callee.(*ast.MemberAccessExpression); ok {
			if typ, ok, err := g.packageCallType(mem, n); ok || err != nil {
				return typ, err
			}
			if typ, ok, err := g.syncCallType(mem); ok || err != nil {
				return typ, err
			}
			if typ, ok, err := g.dynCallType(mem, n.Arguments); ok || err != nil {
				return typ, err
			}
			if rewritten, _, ok := g.typeQualifiedSelfCall(mem, n); ok {
				return g.inferRawType(rewritten)
			}
			if typ, ok, err := g.staticStructCallType(mem, n); ok || err != nil {
				return typ, err
			}
			obj, err := g.inferMemberReceiver(mem, n)
			if err != nil {
				return valType{}, err
			}
			if obj.kind == kindNever {
				// `e.cause()!!`: every value of `?Error` is a failure.
				return valType{}, g.fail(n, "a method cannot be called here: the receiver never yields a value, because every value it can hold is nil or an Error")
			}
			if structForm, ok := rangeStructType(obj); ok {
				obj = structForm
			}
			id, ok := mem.Member.(*ast.Identifier)
			if ok {
				if candidate, found, err := g.memberCallable(obj, id.Name, n.Arguments, n.TypeArguments, mem); found || err != nil {
					if err != nil {
						return valType{}, err
					}
					return candidate.ret, nil
				}
			}
			if ok && g.bridgeMemberReceiver(mem, obj, id.Name, n) {
				return g.inferType(n)
			}
			if ok && (obj.kind == kindChannel || obj.kind == kindMutex) {
				return g.syncMethodType(obj, id.Name, n)
			}
			if ok && obj.kind == kindDyn {
				return g.dynMethodType(id.Name, n)
			}
			if ok && obj.kind == kindFuture {
				return g.futureMethodType(obj, id.Name, n)
			}
			if ok && (obj.kind == kindLong || obj.kind == kindWide) {
				return g.intMethodType(obj, id.Name, n)
			}
			if ok && obj.kind == kindString {
				return g.stringMethodType(id.Name, n)
			}
			if ok && (obj.class == graphemeEmitClass || obj.kind == kindIter) {
				return g.strIterMethodType(obj, id.Name, n)
			}
			if ok && obj.kind == kindArray && obj.elem != nil && (id.Name == "pop" || id.Name == "first" || id.Name == "last" || id.Name == "get") {
				return outcomeType(kindOption, *obj.elem), nil
			}
			if ok && obj.kind == kindArray && id.Name == "is_empty" {
				return boolType(), nil
			}
			if ok && obj.kind == kindArray && obj.elem != nil && id.Name == "read_slot" {
				return *obj.elem, nil
			}
			if ok && obj.kind == kindArray && (id.Name == "clear" || id.Name == "push_all" || id.Name == "reserve" || id.Name == "write_slot" || id.Name == "refresh_metadata") {
				return valType{kind: kindVoid}, nil
			}
			if ok && obj.kind == kindArray && id.Name == "set" {
				return outcomeType(kindResult, unitType()), nil
			}
			if ok && obj.kind == kindArray && (id.Name == "clone_shallow" || id.Name == "slice") {
				return obj, nil
			}
			if ok && obj.kind == kindArray && (id.Name == "size" || id.Name == "len" || id.Name == "capacity") {
				return arrayCountType(id.Name), nil
			}
			if ok && id.Name == "push" {
				return valType{kind: kindVoid}, nil
			}
			if ok {
				typ, found, err := g.methodTypeFor(obj, id.Name, n.Arguments, n.TypeArguments)
				if err != nil {
					return valType{}, err
				}
				if found {
					return typ, nil
				}
			}
			if ok && g.inDynamicRealm() {
				return valType{}, g.failCall(n, n.Arguments, "missing field '%s'", id.Name)
			}
			return valType{}, g.failCall(n, n.Arguments, "this method call is not lowered yet")
		}
		id, ok := n.Callee.(*ast.Identifier)
		if !ok {
			return valType{}, g.fail(n, "call target must be a function name")
		}
		sig, _, err := g.namedFunction(g.fns[id.Name], g.generics[id.Name], n)
		if err != nil {
			return valType{}, err
		}
		if sig == nil {
			if method, found, err := g.methodFunctionSig(activeGlobals, id.Name, n); found || err != nil {
				if err != nil {
					return valType{}, err
				}
				return method.ret, nil
			}
			return valType{}, g.fail(n, "unknown function %s", id.Name)
		}
		return g.functionReturn(sig)
	case *ast.SpawnExpression:
		return g.spawnType(n)
	case *ast.AwaitExpression:
		return g.awaitResultType(n)
	case *ast.StructLiteral:
		layout, err := g.structLayoutOf(n)
		if err != nil {
			return valType{}, err
		}
		if primitiveStringLayout(layout) {
			return stringType(), nil
		}
		return g.structLiteralType(n, layout), nil
	case *ast.BreakpointExpression:
		if err := g.scanBreakpoint(n, true); err != nil {
			return valType{}, err
		}
		info := g.bps[n]
		if !info.valued {
			return valType{}, g.fail(n, "breakpoint used as a value needs a result")
		}
		return info.result.typ, nil
	case *ast.LoopExpression:
		if err := g.scanLoop(n, true); err != nil {
			return valType{}, err
		}
		info := g.loops[n]
		if !info.valued {
			return valType{}, g.fail(n, "a loop used as a value needs a break value")
		}
		return info.result.typ, nil
	case *ast.RangeExpression:
		if err := g.noteRange(n); err != nil {
			return valType{}, err
		}
		return g.rangeValueType(n)
	case *ast.ArrayLiteral:
		return g.arrayLiteralType(n)
	case *ast.MapLiteral:
		return g.mapLiteralType(n)
	case *ast.IndexExpression:
		if g.openIndexReceiver(n) {
			return dynamicValueType(), nil
		}
		if candidate, _, found, err := g.indexReadMethod(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return candidate.ret, nil
		}
		obj, err := g.inferType(n.Object)
		if err != nil {
			return valType{}, err
		}
		if obj.kind != kindArray || obj.elem == nil {
			return valType{}, g.fail(n, "indexing requires an array")
		}
		return outcomeType(kindResult, *obj.elem), nil
	case *ast.MemberAccessExpression:
		if g.inDynamicRealm() && g.directDynamicResult(n.Object) {
			return g.loadedMemberType(fieldValueType(), n)
		}
		if plan, found, err := g.packageGenericValue(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return plan.typ, nil
		}
		if sig, found, err := g.packageFunctionValue(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return funcType(sig.params, sig.ret), nil
		}
		if plan, found, err := g.typeGenericMethodValue(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return plan.typ, nil
		}
		if sig, found, err := g.typeMethodValue(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return funcType(sig.params, sig.ret), nil
		}
		if field, found, err := g.packageGlobal(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			return field.typ, nil
		}
		obj, err := g.inferType(n.Object)
		if err != nil {
			return valType{}, err
		}
		if n.Safe && obj.kind == kindOption && obj.elem != nil && fieldReceiver(*obj.elem) {
			field, err := g.loadedMemberType(*obj.elem, n)
			if err != nil {
				return valType{}, err
			}
			if field.kind == kindOption || field.kind == kindFieldValue {
				return field, nil
			}
			return outcomeType(kindOption, field), nil
		}
		return g.loadedMemberType(obj, n)
	case *ast.BlockExpression:
		if err := g.scanStmt(n); err != nil {
			return valType{}, err
		}
		return g.blockValueType(n)
	case *ast.IfExpression:
		if err := g.scanStmt(n); err != nil {
			return valType{}, err
		}
		return g.ifValueType(n)
	case *ast.TypeCastExpression:
		return g.castType(n)
	}
	return valType{}, g.fail(expr, "cannot infer the type of this expression yet")
}

func isComparison(op string) bool {
	switch op {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	default:
		return false
	}
}

var longTrueBranch = map[string]byte{
	"==": 0x99,
	"!=": 0x9a,
	"<":  0x9b,
	">=": 0x9c,
	">":  0x9d,
	"<=": 0x9e,
}

func emitStructClass(layout *structLayout) ([]byte, error) {
	pool := newConstPool()
	fields := make([]fieldInfo, len(layout.fields))
	for i, field := range layout.fields {
		fields[i] = fieldInfo{access: 0x0001, name: field.name, desc: field.typ.descriptor()}
		if kernelHashHandleFields[layout.className][field.name] {
			fields[i].access |= 0x0040 // volatile: internal lazy identity publication
		}
	}
	fields = append(fields, hashHandleCacheFields(layout)...)
	if layout.className == futureErrorClass {
		// A status() error's raised value, until message() reports it.
		fields = append(fields, fieldInfo{access: 0x0001, name: futureErrorPendingField, desc: "Ljava/lang/Object;"})
	}
	if keepsImplementations(layout) {
		fields = append(fields, fieldInfo{access: 0x0001, name: captureField, desc: captureFieldDesc})
	}
	init, err := emitStructInit(pool, layout)
	if err != nil {
		return nil, err
	}
	methods, ifaces, err := emitStructMembers(pool, layout, init)
	if err != nil {
		return nil, err
	}
	handles, err := emitHashHandleMembers(pool, layout)
	if err != nil {
		return nil, err
	}
	methods = append(methods, handles...)
	projections, err := emitNominalFields(pool, layout)
	if err != nil {
		return nil, err
	}
	methods = append(methods, projections...)
	if payload, found, err := emitErrorPayload(pool, layout); err != nil {
		return nil, err
	} else if found {
		methods = append(methods, payload)
	}
	ifaces = append(ifaces, nominalFieldsClass)
	image := &classImage{
		name:       layout.className,
		super:      "java/lang/Object",
		interfaces: ifaces,
		fields:     fields,
		methods:    methods,
		pool:       pool,
	}
	return image.bytes(), nil
}

func emitStructInit(pool *constPool, layout *structLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	for _, field := range layout.fields {
		a.aload(0)
		switch field.typ.kind {
		case kindWide:
			a.getstatic(wideClass, "ZERO", wideDesc)
		case kindUnit:
			a.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
		case kindNil:
			a.aconstNull()
			a.checkcast("java/lang/Object")
		case kindFloat, kindDouble:
			a.floatConst(0, field.typ.vinfo())
		case kindLong:
			a.lconst(0)
		case kindBool:
			a.iconst(0)
		case kindString:
			message := ""
			if layout.className == matchErrorClass {
				message = "Non-exhaustive match"
			}
			a.ldcString(message)
		case kindStruct:
			a.newObject(field.typ.class)
			a.dup()
			a.invoke(0xb7, field.typ.class, "<init>", "()V", true)
		case kindArray:
			a.newObject(field.typ.class)
			a.dup()
			a.iconst(0)
			a.invoke(0xb7, field.typ.class, "<init>", "(I)V", true)
		case kindResult, kindOption:
			a.newObject(outcomeClass)
			a.dup()
			a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
		case kindHostHandle, kindFieldValue, kindInterface, kindFuture, kindChannel, kindMutex, kindFunc, kindPolyFunc, kindIter, kindRange, kindDyn, kindDefinition:
			a.aconstNull()
			a.checkcast(field.typ.class)
		case kindUnion:
			a.newObject(field.typ.class)
			a.dup()
			a.invoke(0xb7, field.typ.class, "<init>", "()V", true)
		}
		a.putfield(layout.className, field.name, field.typ.descriptor())
	}
	a.retV()
	return a.finish(0x0001, "<init>", "()V")
}

func (g *gen) singletonByName(name string) (valType, bool) {
	if g == nil || name == "" || name == "_" || g.structs == nil {
		return valType{}, false
	}
	layout := g.namedStruct(name)
	if layout == nil || !layout.singleton {
		return valType{}, false
	}
	return valType{kind: kindStruct, class: layout.className}, true
}

func (g *gen) emitSingleton(typ valType) {
	g.a.newObject(typ.class)
	g.a.dup()
	g.a.invoke(0xb7, typ.class, "<init>", "()V", true)
}
