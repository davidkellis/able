package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Binding types (spec 5.1.3): fixed where a binding is declared.

func (c *Checker) bindingMismatchDiagnostic(name string, value, binding Type, node ast.Node) Diagnostic {
	hint := widerAnnotationHint(name, value, binding)
	if hint == "" {
		hint = c.unhandledFailureNote(value, binding)
	}
	if hint != "" {
		return Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot assign %s to '%s' of type %s%s", typeName(value), name, typeName(binding), hint),
			Node:    node,
		}
	}
	return Diagnostic{
		Message: fmt.Sprintf("typechecker: cannot assign %s to '%s' of type %s (a binding keeps the type it was declared with; annotate a union to hold both)", typeName(value), name, typeName(binding)),
		Node:    node,
	}
}

// widerAnnotationHint suggests declaring a numeric binding with the wider type
// of the value assigned to it.
func widerAnnotationHint(name string, value, binding Type) string {
	wider, numeric := primitiveNumericTarget(value)
	if !numeric {
		return ""
	}
	if narrow, ok := primitiveNumericTarget(binding); !ok || sameType(narrow, wider) || isFloatType(narrow) && isIntegerType(wider) ||
		isFloatType(narrow) == isFloatType(wider) && !typeFits(narrow, wider) {
		return ""
	}
	return fmt.Sprintf("; give the declaration the wider type: %s: %s := ...", name, typeName(wider))
}

// bindingTypeDiagnostics checks a plain `x = v` against x's type and an
// unannotated declaration from `nil`.
func (c *Checker) bindingTypeDiagnostics(s *ast.AssignmentExpression, value, binding Type, reassigns bool) []Diagnostic {
	ident, ok := s.Left.(*ast.Identifier)
	if !ok || ident == nil || ident.Name == "" || value == nil || isUnknownType(value) {
		return nil
	}
	if reassigns {
		if binding == nil || isUnknownType(binding) || containsUnknownType(binding) {
			return nil
		}
		if _, compound := compoundBinaryOperator(s.Operator); compound {
			return nil
		}
		if genericFunctionType(value) || genericFunctionType(binding) {
			have, function := normalizeSpecialType(value).(FunctionType)
			want, generic := normalizeSpecialType(binding).(FunctionType)
			if function && generic && len(want.TypeParams) != 0 && !containsUnknownType(have) && !sameFunctionScheme(have, want) {
				return []Diagnostic{{
					Message: fmt.Sprintf("typechecker: cannot assign a function of type %s to '%s' of type %s (a binding keeps the type it was declared with)", functionLabel(have), ident.Name, functionLabel(want)),
					Node:    s,
				}}
			}
			return nil
		}
		// Coercion to void discards a value in expression position; a void
		// binding still holds only void.
		if isVoidType(binding) && !isVoidType(value) {
			return []Diagnostic{c.bindingMismatchDiagnostic(ident.Name, value, binding, s)}
		}
		// Member by member, so widening inside a nullable or union counts
		// (`?i32` into `?i64`).
		if !c.typeAssignableInExpectedContext(value, binding) && c.assignmentGuardCanFail(value, binding) {
			return []Diagnostic{c.bindingMismatchDiagnostic(ident.Name, value, binding, s)}
		}
		return nil
	}
	c.noteVoidBinding(ident.Name, s.Right, value)
	// Only a literal `nil`: a computed value typed nil may be one whose other
	// cases the checker could not type.
	if _, literal := s.Right.(*ast.NilLiteral); literal && !c.openBody {
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: cannot infer the type of '%s': it starts as nil, and nothing else is stored in it whose type is known here; annotate it (%s: ?Type := nil)", ident.Name, ident.Name),
			Node:    s,
		}}
	}
	return nil
}

// bindingTypeOf returns the type of the binding name resolves to: its
// declared type, else its current one.
func (e *Environment) bindingTypeOf(name string) (Type, bool) {
	existing, ok := e.Lookup(name)
	if !ok {
		return nil, false
	}
	if declared, ok := e.declaredBindingType(name); ok {
		return declared, true
	}
	return existing, true
}

// recordBindingConversion records the binding's type for an assignment whose
// value has another static type (`n := 0_i64; n = 7_i32` stores an i64).
func (c *Checker) recordBindingConversion(ident *ast.Identifier, value, binding Type) {
	if ident == nil || value == nil || binding == nil || isUnknownType(value) || isUnknownType(binding) ||
		containsUnknownType(binding) || typeHasTypeParameter(binding) || isVoidType(binding) ||
		genericFunctionType(binding) || sameType(value, binding) {
		return
	}
	c.infer.set(BindingTarget{ident}, binding)
}

// sameFunctionScheme reports equal function types up to the names of their type
// parameters, with the same bounds.
func sameFunctionScheme(a, b FunctionType) bool {
	// A lambda checked against the binding can have its parameters in the result.
	if result, parameter := a.Return.(TypeParameterType); parameter &&
		!slices.ContainsFunc(a.TypeParams, func(own GenericParamSpec) bool { return own.Name == result.ParameterName }) {
		return true
	}
	shape := func(fn FunctionType) FunctionType {
		params := make([]GenericParamSpec, len(fn.TypeParams))
		for i, param := range fn.TypeParams {
			params[i].Name = param.Name
		}
		return FunctionType{TypeParams: params, Params: fn.Params, Return: fn.Return}
	}
	if len(a.TypeParams) != len(b.TypeParams) || !exactTypeEquivalent(shape(a), shape(b)) {
		return false
	}
	bounds := func(fn FunctionType, param GenericParamSpec) []string {
		constraints := slices.Clone(param.Constraints)
		for _, where := range fn.Where {
			if where.TypeParam == param.Name {
				constraints = append(constraints, where.Constraints...)
			}
		}
		names := make([]string, 0, len(constraints))
		for _, constraint := range constraints {
			iface, _, _ := resolveInterfaceDecl(constraint, nil)
			names = append(names, iface.InterfaceName)
		}
		slices.Sort(names)
		return slices.Compact(names)
	}
	for i := range a.TypeParams {
		if !slices.Equal(bounds(a, a.TypeParams[i]), bounds(b, b.TypeParams[i])) {
			return false
		}
	}
	return true
}

func genericFunctionType(typ Type) bool {
	fn, ok := normalizeSpecialType(typ).(FunctionType)
	return ok && len(fn.TypeParams) > 0
}

// Literal initializers (spec 6.1.1: `offset := 0` defaults to i32 "until
// constrained later"): the first numeric assignment the literal fits fixes
// the binding's type; until then it is pending.

type literalInit struct {
	name  *ast.Identifier // where the binding is declared
	value ast.Expression
}

// LiteralType is the type that the first numeric assignment gave a binding
// declared from an unsuffixed literal, and the file of the declaration.
type LiteralType struct {
	File string
	Type Type
}

// LiteralTypeMap is keyed by the declared identifier. A binding that keeps
// its default type has no entry.
type LiteralTypeMap map[ast.Node]LiteralType

// LiteralTypes exposes the facts of the last checked module, for compilers
// lowering the source.
func (c *Checker) LiteralTypes() LiteralTypeMap { return c.literalTypes }

func (e *Environment) markLiteralInit(ident *ast.Identifier, value ast.Expression) {
	if e.literalInits == nil {
		e.literalInits = map[string]literalInit{}
	}
	e.literalInits[ident.Name] = literalInit{name: ident, value: value}
}

// takeLiteralInit returns and clears the pending literal initializer of the
// binding that name resolves to.
func (e *Environment) takeLiteralInit(name string) (literalInit, bool) {
	for owner := e; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; exists {
			init, ok := owner.literalInits[name]
			if ok {
				delete(owner.literalInits, name)
			}
			return init, ok
		}
	}
	return literalInit{}, false
}

// adoptLiteralInit reports whether a pending literal binding takes value's
// type; the pending state ends either way.
func (c *Checker) adoptLiteralInit(env *Environment, name string, value Type) bool {
	if value == nil || isUnknownType(value) {
		return false // A value not inferred yet decides nothing.
	}
	init, ok := env.takeLiteralInit(name)
	if !ok {
		return false
	}
	target, numeric := primitiveNumericTarget(value)
	if !numeric {
		return false
	}
	if node, _ := untypedLiteralFit(init.value, target); node != nil || floatLiteralInit(init.value) && isIntegerType(target) {
		return false
	}
	if !env.Assign(name, target) {
		return false
	}
	if c.literalTypes != nil {
		c.literalTypes[init.name] = LiteralType{File: c.nodeOrigins[init.name], Type: target}
	}
	return true
}

// floatLiteralInit reports a literal-only expression holding a float literal,
// which adopts no integer type.
func floatLiteralInit(init ast.Expression) bool {
	found := false
	ast.Walk(init, func(node ast.Node) bool {
		_, float := node.(*ast.FloatLiteral)
		found = found || float
		return !found
	})
	return found
}

// literalInitAccepts reports whether name is a pending literal binding whose
// literal fits value's numeric type, without ending the pending state.
func (e *Environment) literalInitAccepts(name string, value Type) bool {
	for owner := e; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; exists {
			init, ok := owner.literalInits[name]
			if !ok {
				return false
			}
			target, numeric := primitiveNumericTarget(value)
			if !numeric || floatLiteralInit(init.value) && isIntegerType(target) {
				return false
			}
			node, _ := untypedLiteralFit(init.value, target)
			return node == nil
		}
	}
	return false
}

// compoundLiteralPending reports whether `n OP= v` may set a pending literal
// binding's type: the operation's result must be a numeric type the literal
// fits.
func (c *Checker) compoundLiteralPending(env *Environment, s *ast.AssignmentExpression, name string, target, value Type) bool {
	if _, pending := lookupLiteralInit(env, name); !pending {
		return false
	}
	op, ok := compoundBinaryOperator(s.Operator)
	if !ok {
		return false
	}
	if operand, ok := c.pendingLiteralOperand(env, s, name, value); ok {
		target = operand
	} else if literalOperandDecides(s) {
		return false // The literal does not fit: the binding keeps its default type.
	}
	result := untypedBinaryResult(op, target, value)
	if result == nil || isUnknownType(result) {
		result = value
	}
	return env.literalInitAccepts(name, result)
}

// pendingLiteralOperand is the type a pending literal binding takes as the left
// operand of `n OP= v`: like a literal in `1 OP v` it adopts v's type when it
// fits (spec 5.1.3, 6.1.1). A shift count decides nothing.
func (c *Checker) pendingLiteralOperand(env *Environment, s *ast.AssignmentExpression, name string, value Type) (Type, bool) {
	if !literalOperandDecides(s) {
		return nil, false
	}
	target, numeric := primitiveNumericTarget(value)
	if !numeric || !env.literalInitAccepts(name, value) {
		return nil, false
	}
	return target, true
}

func literalOperandDecides(s *ast.AssignmentExpression) bool {
	return s.Operator != ast.AssignmentShiftL && s.Operator != ast.AssignmentShiftR && !untypedNumericExpression(s.Right)
}

func lookupLiteralInit(env *Environment, name string) (literalInit, bool) {
	for owner := env; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; exists {
			init, ok := owner.literalInits[name]
			return init, ok
		}
	}
	return literalInit{}, false
}
