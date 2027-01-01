package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Index forms as later uses (spec §5.1.2): `m[k]` and `m[k] = v` stand for
// Index.get and IndexMut.set, so they determine the type of a pending local
// as those calls would, through the implementations its type has.

// indexUse is one index form on a pending local. Types not known yet are nil.
type indexUse struct {
	iface, method string
	args          []ast.Expression
	types         []Type
	result        Type // what the context expects of a read, or nil
}

// solveIndexUse returns the type that use gives a local of type declared. The
// parameters it leaves open are unknown in it; complete reports none.
func (c *Checker) solveIndexUse(declared Type, use indexUse) (solved Type, complete, weak bool) {
	if _, array := arrayElementType(declared); array {
		element := TypeParameterType{ParameterName: "T"}
		result := AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{element}}
		return c.solveIndexSignature([]GenericParamSpec{{Name: "T"}}, ArrayType{Element: element},
			[]Type{IntegerType{Suffix: "i64"}, element}, result, use)
	}
	for _, candidate := range c.protocolCandidates(declared, use.iface, use.method) {
		spec := candidate.match.spec
		method, ok := spec.Methods[use.method]
		if !ok || len(spec.TypeParams) == 0 || len(method.Params) < len(use.types) {
			continue
		}
		params := method.Params[len(method.Params)-len(use.types):]
		typ, all, literal := c.solveIndexSignature(spec.TypeParams, spec.Target, params, method.Return, use)
		if solved != nil && !sameBindingType(solved, typ) {
			return nil, false, false // implementations for several key types; the use fits more than one
		}
		solved, complete, weak = typ, all, literal
	}
	return solved, complete, weak
}

func (c *Checker) solveIndexSignature(params []GenericParamSpec, target Type, fnParams []Type, ret Type, use indexUse) (Type, bool, bool) {
	c.pushConstraintScope(params, nil)
	defer c.popConstraintScope()
	expected := c.outcomeExpectation(use.result, FunctionType{Return: ret})
	subst, weak := c.solveReceiverParameters(fnParams, ret, use.args, use.types, expected)
	complete := true
	for _, param := range params {
		if bound := subst[param.Name]; bound == nil || typeMentionsUnknown(bound) {
			subst[param.Name] = UnknownType{}
			complete = false
		}
	}
	return substituteType(target, subst), complete, weak
}

// pendingIndexed returns the pending local that an index form indexes.
func (c *Checker) pendingIndexed(env *Environment, object ast.Expression) (*ast.Identifier, *pendingLocal) {
	ident, ok := object.(*ast.Identifier)
	if !ok || ident == nil {
		return nil, nil
	}
	pending, _ := c.pendingLocalRecord(env, ident.Name)
	return ident, pending
}

// narrowLocalFromIndexRead determines a pending local from `name[index]` where
// its value has the expected type (nil: no expectation).
func (c *Checker) narrowLocalFromIndexRead(env *Environment, expr *ast.IndexExpression, expected Type) {
	ident, pending := c.pendingIndexed(env, expr.Object)
	if pending == nil {
		return
	}
	indexType := c.trialIndex(env, expr.Index)
	solved, complete, weak := c.solveIndexUse(pending.declared, indexUse{
		iface: "Index", method: "get", args: []ast.Expression{expr.Index}, types: []Type{indexType}, result: expected,
	})
	if complete {
		c.narrowLocal(pending, ident, solved, weak)
	}
}

// narrowLocalFromIndexAssignment determines a pending local from
// `name[index] = value` or a compound form of it.
func (c *Checker) narrowLocalFromIndexAssignment(env *Environment, assignment *ast.AssignmentExpression, expr *ast.IndexExpression) {
	ident, pending := c.pendingIndexed(env, expr.Object)
	if pending == nil {
		return
	}
	use := indexUse{
		iface: "IndexMut", method: "set",
		args:  []ast.Expression{expr.Index, assignment.Right},
		types: []Type{c.trialIndex(env, expr.Index), nil},
	}
	// The value may read the local (`m[k] = (m[k] or { 0 }) + 1`), whose key
	// type is known by now.
	current, _ := env.Lookup(ident.Name)
	if partial, _, _ := c.solveIndexUse(pending.declared, use); partial != nil && pending.weak == nil {
		pending.env.Assign(ident.Name, partial)
	}
	use.types[1] = c.trialType(env, assignment.Right)
	pending.env.Assign(ident.Name, current)
	if op, compound := compoundBinaryOperator(assignment.Operator); compound && !c.closedUnderOperator(op, use.types[1]) {
		return
	}
	if solved, complete, weak := c.solveIndexUse(pending.declared, use); complete {
		c.narrowLocal(pending, ident, solved, weak)
	}
}

// closedUnderOperator reports that `typ op typ` is a typ: only then does
// `m[k] op= value` suggest that m holds values of the type of value.
func (c *Checker) closedUnderOperator(op string, typ Type) bool {
	if typ == nil || c.typeUndetermined(typ) {
		return false
	}
	operand := ast.NewIdentifier("_")
	diags, result := c.checkBinaryOperator(ast.NewBinaryExpression(op, operand, operand), typ, typ)
	return len(diags) == 0 && result != nil && !isUnknownType(result) && c.typeAssignableInExpectedContext(result, typ)
}

// trialType is the type of expr without its context. The check leaves nothing
// behind: the form is checked as usual once the local's type is known.
func (c *Checker) trialType(env *Environment, expr ast.Expression) Type {
	return c.trialTypeExpecting(env, expr, nil)
}

// indexTrial is one trialIndex in a statement. In `xs[xs[xs[0]!!]!!]!!` each
// index is tried and then checked: without the answers every level would double
// the work.
type indexTrial struct {
	env    *Environment
	index  ast.Expression
	locals string // what the pending locals were
}

// trialIndex is trialType for an index, asked once per statement.
func (c *Checker) trialIndex(env *Environment, index ast.Expression) Type {
	var locals strings.Builder
	for _, pending := range c.pendingLocals {
		locals.WriteString(typeName(pending.env.symbols[pending.name]))
		locals.WriteByte(';')
	}
	key := indexTrial{env: env, index: index, locals: locals.String()}
	if typ, known := c.indexTrials[key]; known {
		return typ
	}
	typ := c.trialType(env, index)
	if c.indexTrials == nil {
		c.indexTrials = map[indexTrial]Type{}
	}
	c.indexTrials[key] = typ
	return typ
}

// trialTypeExpecting is the type of expr where want is expected, or nil when
// the check fails.
func (c *Checker) trialTypeExpecting(env *Environment, expr ast.Expression, want Type) Type {
	spec := c.speculativeChecker()
	saved := saveCallAnnotations(expr)
	defer saved.restore()
	locals := make([]Type, len(c.pendingLocals))
	for i, pending := range c.pendingLocals {
		locals[i] = pending.env.symbols[pending.name]
	}
	defer func() {
		for i, pending := range c.pendingLocals {
			if locals[i] != nil {
				pending.env.symbols[pending.name] = locals[i]
			}
		}
	}()
	diags, typ := spec.checkExpressionWithExpectedType(env, expr, want)
	if len(diags) != 0 {
		return nil
	}
	return typ
}
