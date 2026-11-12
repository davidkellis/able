package graal

import "able/interpreter-go/pkg/ast"

// A forward peer can capture a value declared between the two functions. Infer
// that value through the existing declaration/pattern scanner in a separate
// frame; do not allocate or initialize it in the real enclosing frame early.
func (g *gen) localReturnCapture(scope *localReturnScope, prefix []ast.Statement, name string) (valType, bool, error) {
	owner := scope.owner
	if bound, found := owner.lookupBinding(name); found {
		return bound.typ, true, nil
	}
	for index, statement := range prefix {
		assignment, ok := statement.(*ast.AssignmentExpression)
		if !ok {
			continue
		}
		if _, named := localFunctionDeclaration(assignment); named {
			continue
		}
		matches := false
		for _, id := range globalPatternNames(assignment.Left) {
			matches = matches || id.Name == name
		}
		if !matches {
			continue
		}
		defer enterFunctionTypes(owner.fn)()
		if typed, ok := assignment.Left.(*ast.TypedPattern); ok {
			if id, ok := typed.Pattern.(*ast.Identifier); ok && id.Name == name {
				typ, err := resolveTypeEnv(typed.TypeAnnotation, owner.structs, owner.ifaces, owner.subst)
				return valueType(typ), true, err
			}
		}
		if scope.capturing[name] {
			return valType{}, true, g.fail(assignment, "recursive capture inference for %s needs a type annotation", name)
		}
		scope.capturing[name] = true
		defer delete(scope.capturing, name)
		function := *owner.fn
		function.localReturns, function.lexicalReturns = nil, scope
		probe := owner.inferenceContext(&function)
		probe.returnInference = g.returnInference
		for key, bound := range owner.bindings {
			probe.bindings[key] = bound
		}
		probe.initScanState(function.fn)
		probe.nonNilReads = make(map[string]bool, len(owner.nonNilReads))
		for key, known := range owner.nonNilReads {
			probe.nonNilReads[key] = known
		}
		probe.paramSlots, probe.nextSlot = owner.paramSlots, owner.nextSlot
		probe.returnedBindings = owner.returnedBindings
		probe.followingStmts = prefix[index+1:]
		probe.overlay = map[string]binding{}
		for key, bound := range owner.overlay {
			probe.overlay[key] = bound
		}
		for _, free := range lambdaFree(&ast.LambdaExpression{Body: assignment.Right}) {
			if _, exists := probe.lookupBinding(free); exists {
				continue
			}
			typ, found, err := g.localReturnCapture(scope, prefix[:index], free)
			if err != nil {
				return valType{}, true, err
			}
			if found {
				probe.overlay[free] = binding{slot: -1, typ: typ}
			}
		}
		if err := probe.scanStmt(assignment); err != nil {
			return valType{}, true, err
		}
		bound, found := probe.lookupBinding(name)
		return bound.typ, found, nil
	}
	return valType{}, false, nil
}
