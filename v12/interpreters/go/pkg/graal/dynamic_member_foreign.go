package graal

import "able/interpreter-go/pkg/ast"

// foreignReceiver reports a struct value whose declaration this program holds
// only as a layout: a package defined at run time received it from another
// program. Its methods are in the package that declares it, so a member that
// is not a field is looked up there when the code runs.
func (g *gen) foreignReceiver(value valType, name string) bool {
	if value.kind == kindUnion {
		scope := g.unionScope(value)
		return scope != nil && scope.producerServes(allUnions[value.class].name, name)
	}
	if !g.foreignStruct(value) {
		return false
	}
	for _, field := range g.layoutByClass(value.class).fields {
		if field.name == name {
			return false
		}
	}
	return true
}

// declaredMember reports a member that this program itself declares for the
// type of a foreign receiver, such as an implementation in the package that
// the dynimport is in. The ordinary lookup serves it.
func (g *gen) declaredMember(value valType, member *ast.MemberAccessExpression, call *ast.FunctionCall) bool {
	access := *member
	if g.memberFallbacks == nil {
		g.memberFallbacks = map[ast.Expression]bool{}
	}
	g.memberFallbacks[&access] = true
	defer delete(g.memberFallbacks, &access)
	if call == nil {
		partial, err := g.partialValue(&access)
		return err == nil && partial != nil
	}
	derived := *call
	derived.Callee = &access
	g.memberFallbacks[&derived] = true
	defer delete(g.memberFallbacks, &derived)
	if partial, err := g.partialValue(&derived); err != nil || partial != nil {
		return err == nil
	}
	_, matched, err := g.memberCallable(value, member.Member.(*ast.Identifier).Name, call.Arguments, call.TypeArguments, &access)
	return err == nil && matched
}

func (g *gen) foreignStruct(value valType) bool {
	if value.kind != kindStruct {
		return false
	}
	layout := g.layoutByClass(value.class)
	return layout != nil && (layout.retained || layout.restored())
}

// restored reports a type that a dynimport brings: only its declaration is here.
func (layout *structLayout) restored() bool {
	return layout.owner != nil && layout.owner.home != nil && layout.owner.home.producer != ""
}

// openOperand reports an operand whose operators are found when the code
// runs: an open value, or a struct of another program, whose implementations
// are in the package that declares it.
func (g *gen) openOperand(value valType) bool {
	return containsOpenFieldCarrier(value, nil) || g.foreignStruct(value)
}

// emitForeignMember looks for the method in the package that declares the
// receiver's type before a generic candidate of this program takes it: that
// package's method set is visible wherever the value is (spec 9.4), and its
// types need not be known here. The same holds for the implementations it
// declares at home, for an interface that this code depends on (spec 13.5);
// they yield to a candidate found here. A bound method goes to present.
func (g *gen) emitForeignMember(plan *openMemberCallPlan, present string) error {
	name := plan.member.Member.(*ast.Identifier).Name
	packages := map[string]bool{}
	for _, method := range methodTargetsNamed(name) {
		if !method.static && method.site != nil && method.site.home != nil {
			packages[method.site.home.full] = true
		}
	}
	var contracts []string
	if !plan.hasFallback {
		contracts = append(contracts, kernelPackage)
		contracts = append(contracts, plan.contracts...)
		implementingPackages(name, packages)
	}
	_, err := g.emitKernelOperation(func() (valType, error) {
		g.load(plan.receiver.slot, fieldValueType())
		g.a.ldcString(name)
		g.a.ldcString(joinedLines(sortedNames(packages)))
		g.a.ldcString(joinedLines(contracts))
		g.a.ldcClass(programClass)
		g.a.invoke(0xb8, "able/prog/DynReferences", "foreignMethod",
			"("+fieldValueType().descriptor()+"Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;)"+fieldValueType().descriptor(), false)
		return fieldValueType(), nil
	})
	if err != nil {
		return err
	}
	g.a.dup()
	g.a.ifNonNull(present)
	g.a.popCat1()
	return nil
}

// openLambdaParameters types the unannotated parameters and result of lambda
// arguments as open values in code defined at run time. The callable that takes
// the lambda is known only when the call runs, and a candidate that did not
// apply has no say in their types. Its parameter type converts the result, or
// drops it when it is void.
func (g *gen) openLambdaParameters(arguments []ast.Expression) {
	if home := g.scopedMemberHome(); home == nil || !home.dynamicSource {
		return
	}
	for _, argument := range arguments {
		if lambda, ok := argument.(*ast.LambdaExpression); ok && len(lambda.GenericParams) == 0 {
			delete(g.contextualLambdas, lambda)
			g.openLambda(lambda)
		}
	}
}

// openLambda gives the parameters and the result of lambda that have no
// written type the open type.
func (g *gen) openLambda(lambda *ast.LambdaExpression) *ast.LambdaExpression {
	open, ok := typeExprOf(dynamicValueType())
	if !ok {
		return lambda
	}
	typed := *lambda
	typed.Params = append([]*ast.FunctionParameter(nil), lambda.Params...)
	changed := lambda.ReturnType == nil
	for i, parameter := range lambda.Params {
		if parameter != nil && parameter.ParamType == nil {
			copied := *parameter
			copied.ParamType, typed.Params[i], changed = open, &copied, true
		}
	}
	if lambda.ReturnType == nil {
		typed.ReturnType = open
	}
	if !changed {
		return lambda
	}
	if g.contextualLambdas == nil {
		g.contextualLambdas = map[*ast.LambdaExpression]*ast.LambdaExpression{}
	}
	g.contextualLambdas[lambda] = &typed
	return &typed
}

// openFunctionFits reports a function with open parameters or result (see
// openLambdaParameters) that takes what want does. The conversion to want
// checks its result.
func openFunctionFits(typ, want valType) bool {
	have, known := knownFunctionShape(typ)
	shape, ok := knownFunctionShape(want)
	if typ.kind != kindFunc || want.kind != kindFunc || !known || !ok || len(have.params) != len(shape.params) {
		return false
	}
	open := have.ret.kind == kindFieldValue
	for i, parameter := range have.params {
		if parameter.kind == kindFieldValue {
			open = true
		} else if !parameter.same(shape.params[i]) {
			return false
		}
	}
	return open
}
