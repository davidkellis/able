package graal

import "able/interpreter-go/pkg/ast"

// Only a fresh handle followed directly by its explicit value() observation
// qualifies. Do not move a task across caller effects, cancellation, branching,
// argument evaluation, or a potentially blocking observation of another task.
func (g *gen) noteImmediateSpawnJoin(stmt ast.Statement, following []ast.Statement) {
	decl, ok := stmt.(*ast.AssignmentExpression)
	if !ok || decl.Operator != ast.AssignmentDeclare || len(following) == 0 {
		return
	}
	id, ok := decl.Left.(*ast.Identifier)
	if !ok {
		return
	}
	spawn, ok := decl.Right.(*ast.SpawnExpression)
	if !ok {
		return
	}
	var next ast.Node = following[0]
	for {
		switch node := next.(type) {
		case *ast.PropagationExpression:
			next = node.Expression
		case *ast.OrElseExpression:
			next = node.Expression
		default:
			call, ok := next.(*ast.FunctionCall)
			if !ok || len(call.Arguments) != 0 || len(call.TypeArguments) != 0 {
				return
			}
			member, ok := call.Callee.(*ast.MemberAccessExpression)
			if !ok || member.Safe {
				return
			}
			name, named := member.Member.(*ast.Identifier)
			receiver, local := member.Object.(*ast.Identifier)
			if !named || name.Name != "value" || !local || receiver.Name != id.Name {
				return
			}
			if g.immediateJoins == nil {
				g.immediateJoins = map[*ast.SpawnExpression]bool{}
			}
			g.immediateJoins[spawn] = true
			return
		}
	}
}

func (g *gen) canJoinNativeSpawn(expr *ast.SpawnExpression, sig *fnSig) bool {
	if !g.immediateJoins[expr] || sig.spawnTarget == nil {
		return false
	}
	target := sig.spawnTarget.sig
	return target != nil && target.nativeNonSuspending
}

// These are existing language/kernel carrier boundaries, selected only after
// ordinary field, method, overload and UFCS resolution. No source nominal type
// or user-defined method inherits this property from its name.
func nonSuspendingCarrierOperation(receiver valType, name string) bool {
	if receiver.integer() && !receiver.character {
		_, _, intrinsic := splitIntOp(name)
		return intrinsic
	}
	if receiver.kind == kindArray {
		switch name {
		case "size", "len", "capacity", "is_empty", "push", "pop", "first", "last", "get", "set", "read_slot", "write_slot", "slice":
			return true
		}
	}
	if receiver.kind == kindString {
		switch name {
		case "len_bytes", "len_chars", "contains", "starts_with", "ends_with":
			return true
		}
	}
	return false
}
