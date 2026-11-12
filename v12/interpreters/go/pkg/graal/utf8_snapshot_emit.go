package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitUTF8SnapshotDeclaration(expr *ast.AssignmentExpression) (bool, error) {
	if g.utf8Snapshots == nil {
		return false, nil
	}
	plan := g.utf8Snapshots.decls[expr]
	if plan == nil {
		return false, nil
	}
	array := g.trackArray(plan.source.typ)
	got, err := g.emitExpected(plan.call.Arguments[0], array)
	if err != nil {
		return true, err
	}
	got, err = g.fitUnion(got, array)
	if err != nil {
		return true, err
	}
	if err := g.coerce(got, array, plan.call.Arguments[0]); err != nil {
		return true, err
	}
	g.store(plan.source.slot, array)
	name := g.fresh("utf8_argument")
	g.bindings[name] = plan.source
	defer delete(g.bindings, name)
	call := *plan.call
	call.Arguments = []ast.Expression{ast.ID(name)}
	if origin, ok := sourceOrigins[plan.call]; ok {
		sourceOrigins[&call] = origin
		defer delete(sourceOrigins, &call)
	}
	// Execute the ordinary constructor so all validation and logical error frames
	// remain. Its String is unobservable; Graal may eliminate the unused object.
	if !plan.validated {
		value, err := g.emitHandle(&call)
		if err != nil {
			return true, err
		}
		g.discard(value)
	}
	g.a.newObject(array.class)
	g.a.dup()
	g.load(plan.source.slot, array)
	g.a.getfield(array.class, "data", "[B")
	g.load(plan.source.slot, array)
	g.a.getfield(array.class, "size", "I")
	g.a.invoke(0xb8, "java/util/Arrays", "copyOf", "([BI)[B", false)
	g.a.invoke(0xb7, array.class, "<init>", "([B)V", true)
	g.store(plan.snapshot.slot, array)
	return true, nil
}

func (g *gen) emitUTF8SnapshotProjection(call *ast.FunctionCall) bool {
	if g.utf8Snapshots == nil || len(call.Arguments) != 1 {
		return false
	}
	arg, ok := call.Arguments[0].(*ast.Identifier)
	if !ok {
		return false
	}
	plan := g.utf8Snapshots.uses[arg]
	if plan == nil {
		return false
	}
	g.load(plan.snapshot.slot, plan.snapshot.typ)
	return true
}
