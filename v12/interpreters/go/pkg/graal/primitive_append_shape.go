package graal

import "able/interpreter-go/pkg/ast"

// primitiveAppendPlan describes a loop that appends the elements of source
// from the counter up to a bound to target. A nil bound is source.len().
type primitiveAppendPlan struct {
	source, target, counter binding
	bound                   *binding
	literal                 int64
	sourceLength            bool
}

type primitiveAppendNames struct {
	counter, bound, source, target string
	limit                          ast.Expression
	read                           *ast.FunctionCall
	push                           *ast.FunctionCall
	step                           *ast.AssignmentExpression
	optional                       bool // read is get, not read_slot
	value                          *ast.TypedPattern
}

// whileAppendProof accepts
//
//	while i < bound { target.push(source.read_slot(i)); i = i + 1 }
//
// and the same loop with source.get(i) matched to push the present value.
func (g *gen) whileAppendProof(loop *ast.WhileLoop) (primitiveAppendPlan, bool) {
	if loop.Body == nil || len(loop.Body.Body) != 2 {
		return primitiveAppendPlan{}, false
	}
	condition, ok := loop.Condition.(*ast.BinaryExpression)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	switch condition.Operator {
	case "<":
		return g.appendRangeProof(condition.Left, condition.Right, loop.Body.Body)
	case ">":
		return g.appendRangeProof(condition.Right, condition.Left, loop.Body.Body)
	}
	return primitiveAppendPlan{}, false
}

// loopAppendProof accepts the same body behind `if i >= bound { break }`.
func (g *gen) loopAppendProof(loop *ast.LoopExpression) (primitiveAppendPlan, bool) {
	if loop.Body == nil || len(loop.Body.Body) != 3 {
		return primitiveAppendPlan{}, false
	}
	guard, ok := loop.Body.Body[0].(*ast.IfExpression)
	if !ok || !appendPlainIf(guard) || len(guard.IfBody.Body) != 1 {
		return primitiveAppendPlan{}, false
	}
	stop, ok := guard.IfBody.Body[0].(*ast.BreakStatement)
	if !ok || stop.Label != nil || stop.Value != nil {
		return primitiveAppendPlan{}, false
	}
	condition, ok := guard.IfCondition.(*ast.BinaryExpression)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	switch condition.Operator {
	case ">=":
		return g.appendRangeProof(condition.Left, condition.Right, loop.Body.Body[1:])
	case "<=":
		return g.appendRangeProof(condition.Right, condition.Left, loop.Body.Body[1:])
	}
	return primitiveAppendPlan{}, false
}

// appendRangeProof proves that an iteration reads one element, appends it and
// steps the counter, with no other effect. It depends on neither the function
// nor its package; the members selected are checked, not their names alone.
func (g *gen) appendRangeProof(counter, limit ast.Expression, body []ast.Statement) (primitiveAppendPlan, bool) {
	fn := g.fn
	if fn == nil || g.schedulerBudget < 0 || g.inDynamicRealm() || fn.importedProducer != nil || len(g.dynNames) != 0 {
		return primitiveAppendPlan{}, false
	}
	index, ok := counter.(*ast.Identifier)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	names := primitiveAppendNames{counter: index.Name, limit: limit}
	if !names.transfer(body[0]) || !names.advance(body[1]) || names.source == names.counter || names.target == names.counter {
		return primitiveAppendPlan{}, false
	}
	plan := primitiveAppendPlan{}
	if plan.source, ok = g.appendArray(names.source); !ok {
		return primitiveAppendPlan{}, false
	}
	if plan.target, ok = g.appendArray(names.target); !ok || !plan.source.typ.same(plan.target.typ) {
		return primitiveAppendPlan{}, false
	}
	if !g.appendPrivateCounter(names.counter) {
		return primitiveAppendPlan{}, false
	}
	plan.counter, _ = g.lookupBinding(names.counter)
	if next, found := g.assignmentBinding(names.step, names.counter); !found || next.slot != plan.counter.slot {
		return primitiveAppendPlan{}, false
	}
	array := plan.source.typ
	if !g.appendBound(&plan, &names) || !g.appendNativeCall(names.push, array, valType{kind: kindVoid}) {
		return primitiveAppendPlan{}, false
	}
	if !names.optional {
		return plan, g.appendNativeCall(names.read, array, *array.elem)
	}
	value := names.value.Pattern.(*ast.Identifier).Name
	if value == names.counter || value == names.bound || value == names.source || value == names.target {
		return primitiveAppendPlan{}, false
	}
	element, err := resolveTypeEnv(names.value.TypeAnnotation, g.structs, g.ifaces, g.subst)
	if err != nil || !valueType(element).same(*array.elem) {
		return primitiveAppendPlan{}, false
	}
	return plan, g.appendGetter(names.read, array)
}

// appendArray returns a local array of primitive elements.
func (g *gen) appendArray(name string) (binding, bool) {
	array, found := g.lookupBinding(name)
	if !found || array.slot < 0 || array.typ.kind != kindArray || array.typ.elem == nil || dictionarySpecKey(array.typ) != "" ||
		g.undefinedSlots[array.slot] != "" || g.scalarArrays != nil && g.scalarArrays.elided[array.slot] {
		return binding{}, false
	}
	switch array.typ.elem.kind {
	case kindLong, kindBool, kindFloat, kindDouble:
	default:
		return binding{}, false
	}
	_, cell := g.cellSlot(array.slot)
	return array, !cell
}

// appendBound accepts a local the body does not write, a literal and the
// current length of the source.
func (g *gen) appendBound(plan *primitiveAppendPlan, names *primitiveAppendNames) bool {
	switch limit := names.limit.(type) {
	case *ast.Identifier:
		names.bound = limit.Name
		if limit.Name == names.counter || !g.appendPrivateCounter(limit.Name) {
			return false
		}
		bound, _ := g.lookupBinding(limit.Name)
		plan.bound = &bound
		return true
	case *ast.FunctionCall:
		plan.sourceLength = true
		return appendMember(limit, names.source, "len", 0) && g.appendNativeCall(limit, plan.source.typ, sizeType())
	}
	number := integerLiteralValue(names.limit)
	if number == nil || !number.IsInt64() || !g.signedIndexLiteral(names.limit) {
		return false
	}
	plan.literal = number.Int64()
	return true
}

// transfer matches the statement that moves one element.
func (n *primitiveAppendNames) transfer(statement ast.Statement) bool {
	switch move := statement.(type) {
	case *ast.FunctionCall: // target.push(source.read_slot(i))
		if len(move.Arguments) != 1 {
			return false
		}
		read, ok := move.Arguments[0].(*ast.FunctionCall)
		return ok && n.member(move, &n.target, "push") && n.reads(read, "read_slot")
	case *ast.MatchExpression: // source.get(i) match { nil => {}, value: T => target.push(value) }
		read, ok := move.Subject.(*ast.FunctionCall)
		if !ok || len(move.Clauses) != 2 || !n.reads(read, "get") {
			return false
		}
		n.optional = true
		absent, present := move.Clauses[0], move.Clauses[1]
		if absent == nil || present == nil || absent.Guard != nil || present.Guard != nil {
			return false
		}
		pattern, ok := absent.Pattern.(*ast.LiteralPattern)
		if !ok || !appendEmpty(absent.Body) {
			return false
		}
		if _, ok := pattern.Literal.(*ast.NilLiteral); !ok {
			return false
		}
		if n.value, ok = present.Pattern.(*ast.TypedPattern); !ok {
			return false
		}
		value, ok := n.value.Pattern.(*ast.Identifier)
		if !ok {
			return false
		}
		push, ok := present.Body.(*ast.FunctionCall)
		return ok && n.member(push, &n.target, "push") && appendIdentifier(push.Arguments[0], value.Name)
	}
	return false
}

func (n *primitiveAppendNames) reads(call *ast.FunctionCall, name string) bool {
	n.read = call
	return n.member(call, &n.source, name) && appendIdentifier(call.Arguments[0], n.counter)
}

// member matches receiver.name(argument) and records the receiver.
func (n *primitiveAppendNames) member(call *ast.FunctionCall, receiver *string, name string) bool {
	access, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return false
	}
	object, ok := access.Object.(*ast.Identifier)
	if !ok || !appendMember(call, object.Name, name, 1) {
		return false
	}
	*receiver = object.Name
	if name == "push" {
		n.push = call
	}
	return true
}

// advance matches `i = i + 1` and the block that `i += 1` expands to.
func (n *primitiveAppendNames) advance(statement ast.Statement) bool {
	if !phaseUnitStep(statement, n.counter) {
		return false
	}
	if block, ok := statement.(*ast.BlockExpression); ok {
		if len(block.Body) != 3 {
			return false
		}
		statement = block.Body[2]
	}
	n.step = statement.(*ast.AssignmentExpression)
	return true
}

func (g *gen) appendPrivateCounter(name string) bool {
	b, found := g.lookupBinding(name)
	if !found || b.slot < 0 || !b.typ.same(integerType(32, false)) && !b.typ.same(sizeType()) || g.undefinedSlots[b.slot] != "" {
		return false
	}
	_, captured := g.cellSlot(b.slot)
	return !captured
}

func appendDeclaration(statement ast.Statement) (*ast.AssignmentExpression, string) {
	a, ok := statement.(*ast.AssignmentExpression)
	if !ok || a.Operator != ast.AssignmentDeclare {
		return nil, ""
	}
	id := scalarDeclaredName(a.Left)
	if id == nil {
		return nil, ""
	}
	return a, id.Name
}

func appendMember(call *ast.FunctionCall, receiver, name string, argc int) bool {
	m, ok := call.Callee.(*ast.MemberAccessExpression)
	return ok && !m.Safe && len(call.TypeArguments) == 0 && len(call.Arguments) == argc && appendIdentifier(m.Object, receiver) && appendIdentifier(m.Member, name)
}

func appendIdentifier(expression ast.Expression, name string) bool {
	id, ok := expression.(*ast.Identifier)
	return ok && id.Name == name
}

func appendInteger(expression ast.Expression, value int64) bool {
	number := integerLiteralValue(expression)
	return number != nil && number.IsInt64() && number.Int64() == value
}

func appendBinary(expression ast.Expression, op, left, right string) bool {
	binary, ok := expression.(*ast.BinaryExpression)
	return ok && binary.Operator == op && appendIdentifier(binary.Left, left) && appendIdentifier(binary.Right, right)
}

func appendPlainIf(guard *ast.IfExpression) bool {
	return guard.IfBody != nil && len(guard.ElseIfClauses) == 0 && guard.ElseBody == nil
}

func appendEmpty(expression ast.Expression) bool {
	body, ok := expression.(*ast.BlockExpression)
	return ok && len(body.Body) == 0
}
