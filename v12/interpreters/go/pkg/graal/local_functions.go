package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// This is compiler metadata; the parser and canonical AST remain unchanged.
var localFunctionNames map[*ast.LambdaExpression]string

// assignedLocals are the local functions whose names are given another value.
var assignedLocals = map[*ast.LambdaExpression]bool{}

// fixedLocalName is the name that means this local function wherever it is in
// scope, or "".
func fixedLocalName(source ast.Node) string {
	if lambda, ok := source.(*ast.LambdaExpression); ok && !assignedLocals[lambda] {
		return localFunctionNames[lambda]
	}
	return ""
}

var localFunctionGroups map[ast.Statement][]*ast.AssignmentExpression

func localFunctionDeclaration(declaration *ast.AssignmentExpression) (*ast.LambdaExpression, bool) {
	lambda, ok := declaration.Right.(*ast.LambdaExpression)
	return lambda, ok && localFunctionNames[lambda] != ""
}

func localFunctionContext(fn *fnSig) string {
	var key strings.Builder
	for _, types := range [][]valType{fn.params, fn.captureTypes} {
		key.WriteByte('|')
		for _, typ := range types {
			fmt.Fprintf(&key, "%q:%q;", typeKey(typ), dictionarySpecKey(typ))
		}
	}
	return key.String()
}

func (g *gen) declareLocalFunctions(stmts []ast.Statement) error {
	if len(stmts) == 0 {
		return nil
	}
	for _, declaration := range localFunctionGroups[stmts[0]] {
		lambda, _ := localFunctionDeclaration(declaration)
		g.prepareLocalFunction(lambda)
	}
	g.registerLocalReturns(stmts)
	for _, declaration := range localFunctionGroups[stmts[0]] {
		lambda, _ := localFunctionDeclaration(declaration)
		name := localFunctionNames[lambda]
		if _, exists := g.bindings[name]; exists {
			continue
		}
		if lambda.ReturnType == nil && len(lambda.GenericParams) == 0 {
			continue
		}
		typ, err := g.lambdaType(lambda)
		if err != nil {
			return err
		}
		bound := g.allocSlot(typ)
		g.bindings[name] = bound
		g.undefinedSlots[bound.slot] = name
	}
	return nil
}

func (g *gen) scanLocalFunction(lambda *ast.LambdaExpression) error {
	if _, ok := g.lookupBinding(localFunctionNames[lambda]); !ok {
		typ, err := g.lambdaType(lambda)
		if err != nil {
			return err
		}
		bound := g.allocSlot(typ)
		g.bindings[localFunctionNames[lambda]] = bound
		g.undefinedSlots[bound.slot] = localFunctionNames[lambda]
	}
	if len(lambda.GenericParams) == 0 {
		return nil
	}
	plan, err := g.genericLambda(lambda)
	if err != nil {
		return err
	}
	var captures []captured
	for _, name := range lambdaFree(lambda) {
		if bound, ok := g.lookupBinding(name); ok && bound.slot >= 0 {
			captures = append(captures, captured{name: name, typ: bound.typ, undefined: g.undefinedSlots[bound.slot]})
		}
	}
	plan.captures = captures
	for _, sig := range plan.specs {
		sig.captureNames, sig.captureTypes = captureNames(captures), captureTypes(captures)
		sig.undefinedCaptures = captureUndefined(captures)
		sig.desc = closureDesc(captures, sig.params, sig.ret)
	}
	return nil
}

// All peers receive fresh cells at block entry. A later declaration updates the
// same cell already held by a recursive or mutually recursive closure.
func (g *gen) initializeLocalFunctions(stmts []ast.Statement) {
	if len(stmts) == 0 {
		return
	}
	for _, declaration := range localFunctionGroups[stmts[0]] {
		lambda, _ := localFunctionDeclaration(declaration)
		bound, ok := g.lookupBinding(localFunctionNames[lambda])
		if !ok {
			continue
		}
		g.freshHandlerCell(bound)
		cell, _ := g.cellSlot(bound.slot)
		g.a.aload(cell)
		g.a.ldcString("Undefined variable '" + sourceVariableName(g.undefinedSlots[bound.slot]) + "'")
		g.a.putfield(cellClass(bound.typ), "undefined", "Ljava/lang/String;")
	}
}

// Use the same inferred-parameter and free-binder rules as module functions.
func (g *gen) prepareLocalFunction(lambda *ast.LambdaExpression) {
	def := ast.NewFunctionDefinition(ast.ID(localFunctionNames[lambda]), lambda.Params, lambdaBlock(lambda), lambda.ReturnType, lambda.GenericParams, lambda.WhereClause, false, false)
	def = inferFunctionParameters(def)
	var bound []string
	for name := range g.subst {
		bound = append(bound, name)
	}
	inferFreeGenerics(def, bound, g.structs, g.ifaces)
	lambda.Params, lambda.GenericParams = def.Params, def.GenericParams
}
