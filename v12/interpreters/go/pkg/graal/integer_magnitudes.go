package graal

import (
	"math"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// An i64 sum or difference needs no overflow check when both operands are known
// to be small: a value of a type of at most 32 bits, a literal, the size of an
// Array, or a local that is assigned once from such a value. With i64 sizes this
// is what keeps `xs.len() - 1` as cheap as the i32 subtraction it replaces.
// When the result is known to fit in an i32 the i32 operation is used. Its range
// check never fails, but it tells the JIT what the bound here tells us: the JIT
// cannot see that a size is not negative, and without the check a loop up to
// `n - 1` compiles to more code (2% more instructions in nbody).
// Nothing here infers a range from control flow (see while_step_proof.go).

const magnitudeDepth = 6

// emitSmallSum adds or subtracts the two i64 on the stack when the operation
// cannot overflow, and reports whether it did.
func (g *gen) emitSmallSum(op string, at ast.Node) bool {
	expr, ok := at.(*ast.BinaryExpression)
	if !ok || op != expr.Operator || op != "+" && op != "-" {
		return false
	}
	bound, ok := g.integerMagnitude(expr, magnitudeDepth)
	if !ok {
		return false
	}
	switch {
	case bound <= math.MaxInt32:
		g.integerShape(integerType(32, false))
		g.a.invoke(0xb8, "able/prog/Numerics", map[string]string{"+": "add", "-": "subtract"}[op], "(JJIZ)J", false)
	case op == "+":
		g.a.ladd()
	default:
		g.a.lsub()
	}
	return true
}

// integerMagnitude returns a bound on the absolute value of expr.
func (g *gen) integerMagnitude(expr ast.Expression, depth int) (int64, bool) {
	if depth == 0 {
		return 0, false
	}
	if value := integerLiteralValue(expr); value != nil {
		if !value.IsInt64() || value.Int64() == math.MinInt64 {
			return 0, false
		}
		return max(value.Int64(), -value.Int64()), true
	}
	typ, err := g.inferType(expr)
	if err != nil || !typ.integer() || typ.character || typ.kind != kindLong {
		return 0, false
	}
	if typ.bits() <= 32 {
		return 1 << 32, true
	}
	if typ.unsigned {
		return 0, false
	}
	switch n := expr.(type) {
	case *ast.BinaryExpression:
		if n.Operator != "+" && n.Operator != "-" {
			return 0, false
		}
		left, ok := g.integerMagnitude(n.Left, depth-1)
		if !ok {
			return 0, false
		}
		right, ok := g.integerMagnitude(n.Right, depth-1)
		if !ok || left > math.MaxInt64-right {
			return 0, false
		}
		return left + right, true
	case *ast.TypeCastExpression:
		if n.Optional {
			return 0, false
		}
		return g.integerMagnitude(n.Expression, depth-1)
	case *ast.Identifier:
		if value := g.onlyAssignment(n.Name); value != nil {
			return g.integerMagnitude(value, depth-1)
		}
	case *ast.FunctionCall:
		if g.arraySizeCall(n) {
			return arraySizeLimit, true
		}
	}
	return 0, false
}

// arraySizeCall reports a call of the kernel's own Array size methods.
func (g *gen) arraySizeCall(call *ast.FunctionCall) bool {
	return len(call.Arguments) == 0 && g.kernelArrayCall(call, "len", "size", "capacity")
}

// kernelArrayCall reports a call of one of the kernel's own Array methods.
func (g *gen) kernelArrayCall(call *ast.FunctionCall, names ...string) bool {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return false
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok || !slices.Contains(names, name.Name) {
		return false
	}
	receiver, err := g.inferMemberReceiver(member, call)
	if err != nil || receiver.kind != kindArray {
		return false
	}
	method, found, err := g.memberCallable(receiver, name.Name, call.Arguments, nil, member)
	if err != nil {
		return false
	}
	return !found || method != nil && method.sig != nil && method.sig.home != nil && method.sig.home.full == kernelPackage
}

// onlyAssignment returns the value of a local that its declaration alone
// assigns. Resolved bindings have distinct lexical names.
func (g *gen) onlyAssignment(name string) ast.Expression {
	local, ok := g.lookupBinding(name)
	if !ok || local.slot < 0 || g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return nil
	}
	var value ast.Expression
	writes := 0
	mentions := func(node ast.Node) {
		ast.Walk(node, func(child ast.Node) bool {
			if id, ok := child.(*ast.Identifier); ok && id.Name == name {
				writes++
			}
			return true
		})
	}
	for _, param := range g.fn.fn.Params {
		mentions(param)
	}
	ast.Walk(g.fn.fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignmentExpression:
			if id, ok := declaredName(n.Left); ok && id == name && n.Operator == ast.AssignmentDeclare {
				value = n.Right
			}
			mentions(n.Left)
		case *ast.ForLoop:
			mentions(n.Pattern)
		case *ast.MatchClause:
			mentions(n.Pattern)
		case *ast.FunctionParameter:
			mentions(n)
		case *ast.OrElseExpression:
			if n.ErrorBinding != nil {
				mentions(n.ErrorBinding)
			}
		case *ast.IteratorLiteral:
			if n.Binding != nil {
				mentions(n.Binding)
			}
		}
		return true
	})
	if writes != 1 {
		return nil
	}
	return value
}
