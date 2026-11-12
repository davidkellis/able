package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitDynEvaluation(args []ast.Expression, at ast.Node) (valType, error) {
	if len(args) != 1 {
		return valType{}, g.fail(at, "eval expects source")
	}
	if err := g.emitStringArg(args[0]); err != nil {
		return valType{}, err
	}
	g.a.ldcClass(programClass)
	g.a.invoke(0xb8, dynClass, "tryEval", "(L"+dynPackageClass+";Ljava/lang/String;Ljava/lang/Class;)Ljava/lang/Object;", false)
	stack := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	failed, done := g.fresh("dyn_eval_failed"), g.fresh("dyn_eval_done")
	g.a.dup()
	g.a.instanceof(fieldValueClass)
	g.a.ifBranch(0x99, failed)
	g.a.checkcast(fieldValueClass)
	g.packSuccess(fieldValueType())
	g.a.gotoLabel(done)
	g.a.setStack(stack)
	g.a.label(failed)
	g.packDynFailure()
	g.a.locals = locals
	g.a.label(done)
	return outcomeType(kindResult, dynamicValueType()), nil
}

func (g *gen) emitDynPackageLookup(at ast.Node, args []ast.Expression) (valType, bool, error) {
	if len(args) != 1 {
		return valType{}, true, g.fail(at, "dyn.package expects a package name")
	}
	if err := g.emitStringArg(args[0]); err != nil {
		return valType{}, true, err
	}
	g.a.dup()
	g.a.ldcClass(programClass)
	g.a.invoke(0xb8, "able/prog/DynSource", "lookup", "(Ljava/lang/String;Ljava/lang/Class;)Ljava/lang/String;", false)
	stack := append([]vinfo(nil), g.a.stack...)
	failed, done := g.fresh("dyn_package_failed"), g.fresh("dyn_package_done")
	g.a.dup()
	g.a.ifNonNull(failed)
	g.a.popCat1()
	g.a.invoke(0xb8, dynClass, "findPackage", "(Ljava/lang/String;)L"+dynPackageClass+";", false)
	g.packSuccess(dynType())
	g.a.gotoLabel(done)
	g.a.setStack(stack)
	g.a.label(failed)
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.popCat1()
	g.a.aload(g.scratchRef)
	g.packDynFailureMessage()
	g.a.label(done)
	return outcomeType(kindResult, dynType()), true, nil
}

// tryDefine returns a nullable failure, avoiding an exceptional JVM edge
// that would discard operands evaluated before this expression.
func (g *gen) packDynDefinitionResult() valType {
	stack := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	failed, done := g.fresh("dyn_def_failed"), g.fresh("dyn_def_done")
	g.a.dup()
	g.a.ifNonNull(failed)
	g.a.popCat1()
	g.emitUnit()
	g.packSuccess(unitType())
	g.a.gotoLabel(done)
	g.a.setStack(stack)
	g.a.label(failed)
	g.packDynFailure()
	g.a.locals = locals
	g.a.label(done)
	return outcomeType(kindResult, unitType())
}

func (g *gen) packDynFailureMessage() {
	g.emitDynMessageError()
	g.packFailure()
}

func (g *gen) emitDynMessageError() {
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.newObject("able/prog/MessageError")
	g.a.dup()
	g.a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchRef)
	g.a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
}
