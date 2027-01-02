package graal

import "able/interpreter-go/pkg/ast"

// Return inference needs a stable identity before recursive closure slots have
// concrete types. This metadata never supplies a runtime value or hoists a
// declaration's initialization.
type localReturnScope struct {
	function     *fnSig
	owner        *gen
	parent       *localReturnScope
	declarations map[string]*localReturnDeclaration
	capturing    map[string]bool
}

type localReturnDeclaration struct {
	lambda    *ast.LambdaExpression
	signature *fnSig
	prefix    []ast.Statement
}

func (g *gen) localReturnContext() *localReturnScope {
	if g.fn == nil {
		return nil
	}
	if scope := g.fn.localReturns; scope != nil && scope.function == g.fn {
		return scope
	}
	return g.fn.lexicalReturns
}

func (g *gen) registerLocalReturns(statements []ast.Statement) {
	if len(statements) == 0 || len(localFunctionGroups[statements[0]]) == 0 {
		return
	}
	scope := g.fn.localReturns
	if scope == nil || scope.function != g.fn {
		scope = &localReturnScope{function: g.fn, parent: g.fn.lexicalReturns, declarations: map[string]*localReturnDeclaration{}, capturing: map[string]bool{}}
		g.fn.localReturns = scope
	}
	scope.owner = g
	for index, statement := range statements {
		declaration, ok := statement.(*ast.AssignmentExpression)
		if !ok {
			continue
		}
		lambda, named := localFunctionDeclaration(declaration)
		if !named {
			continue
		}
		if lambda.ReturnType != nil || len(lambda.GenericParams) != 0 {
			continue
		}
		name := localFunctionNames[lambda]
		if scope.declarations[name] == nil {
			scope.declarations[name] = &localReturnDeclaration{lambda: lambda, prefix: statements[:index]}
		}
	}
}

func (g *gen) localReturnFunction(name string) (*fnSig, bool, error) {
	for scope := g.localReturnContext(); scope != nil; scope = scope.parent {
		declaration := scope.declarations[name]
		if declaration == nil {
			continue
		}
		if declaration.signature != nil {
			return declaration.signature, true, nil
		}
		owner := scope.owner
		lambda := declaration.lambda
		params := make([]valType, len(lambda.Params))
		for i, parameter := range lambda.Params {
			_, typ, err := paramType(parameter, owner.structs, owner.fn.self, owner.ifaces, owner.subst)
			if err != nil {
				return nil, true, err
			}
			params[i] = valueType(typ)
		}
		def := ast.NewFunctionDefinition(ast.ID(name), lambda.Params, lambdaBlock(lambda), nil, nil, lambda.WhereClause, false, false)
		ast.SetSpan(def, lambda.Span())
		sourceOrigins[def] = sourceFile(lambda, owner.file)
		sig := &fnSig{name: name, fn: def, params: params, self: owner.fn.self, subst: owner.subst,
			inferReturn: true, dynImports: owner.capturedDynImports(), home: owner.fn.home,
			defaultIface: owner.fn.defaultIface, defaultOwner: owner.fn.defaultOwner, lexicalReturns: scope}
		sig.desc = methodDesc(params, sig.ret)
		for _, free := range lambdaFree(lambda) {
			if bound, found := owner.lookupBinding(free); found {
				sig.captureNames = append(sig.captureNames, free)
				sig.captureTypes = append(sig.captureTypes, bound.typ)
			} else if typ, found, err := g.localReturnCapture(scope, declaration.prefix, free); err != nil {
				return nil, true, err
			} else if found {
				sig.captureNames = append(sig.captureNames, free)
				sig.captureTypes = append(sig.captureTypes, typ)
			}
		}
		declaration.signature = sig
		return sig, true, nil
	}
	return nil, false, nil
}

func (g *gen) localReturnValue(name string) (valType, bool, error) {
	sig, found, err := g.localReturnFunction(name)
	if !found || err != nil {
		return valType{}, found, err
	}
	ret, err := g.functionReturn(sig)
	if err != nil {
		return valType{}, true, err
	}
	return funcType(sig.params, ret), true, nil
}
