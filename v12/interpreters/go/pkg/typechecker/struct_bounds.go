package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Struct where-constraints (spec §4.5.1, kernel types): they must hold
// wherever the struct is named with concrete type arguments, and naming the
// struct with a declaration's own type parameter implies them inside that
// declaration (implied bounds), so its callers must satisfy them.

// structBoundUse is one argument of a constrained struct named in a type
// expression: `HashMap f64 i32` yields K with argument `f64`.
type structBoundUse struct {
	owner       string
	param       string
	constraints []Type
	nodes       []ast.TypeExpression
	arg         ast.TypeExpression
	// For a struct named through an alias (`Table Vec` for `type Table V =
	// Two String V`), written is its argument in the alias target and inputs
	// the alias arguments the target's parameters stand for.
	written Type
	inputs  map[string]ast.TypeExpression
	applied bool // the bound is on written, a type made with the struct's parameters
}

// subject is the argument's type; resolve gives the types of written
// expressions.
func (use structBoundUse) subject(resolve func(ast.TypeExpression) Type) Type {
	if use.written == nil {
		return resolve(use.arg)
	}
	bound := map[string]Type{}
	for name, input := range use.inputs {
		if bound[name] = resolve(input); bound[name] == nil {
			bound[name] = UnknownType{}
		}
	}
	return substituteType(use.written, bound)
}

// requirements are the interfaces asked of the subject. Those of a bound on a
// type made with the struct's parameters may name these too.
func (use structBoundUse) requirements(resolve func(ast.TypeExpression) Type) []Type {
	if !use.applied {
		return use.constraints
	}
	bound := map[string]Type{}
	for name, input := range use.inputs {
		if bound[name] = resolve(input); bound[name] == nil {
			bound[name] = UnknownType{}
		}
	}
	return substituteTypes(use.constraints, bound)
}

// appliedStructBounds are a struct's bounds on types made with its parameters
// (`struct Shelf T where Array T: Label`, spec 4.1.5).
func appliedStructBounds(st StructType) []structBoundUse {
	var uses []structBoundUse
	for _, clause := range st.Where {
		if _, plain := clause.Subject.(TypeParameterType); plain || clause.Subject == nil || len(clause.Constraints) == 0 || !typeHasTypeParameter(clause.Subject) {
			continue
		}
		uses = append(uses, structBoundUse{owner: st.StructName, param: formatType(clause.Subject), constraints: clause.Constraints, written: clause.Subject, applied: true})
	}
	return uses
}

// aliasBoundUses lists the constrained struct arguments in an alias target
// that mention the alias's parameters; the others are checked at its
// declaration.
func aliasBoundUses(alias AliasType, args []ast.TypeExpression) []structBoundUse {
	inputs := map[string]ast.TypeExpression{}
	for i, param := range alias.TypeParams {
		if i < len(args) && param.Name != "" {
			inputs[param.Name] = args[i]
		}
	}
	var uses []structBoundUse
	constrainedArguments(alias.Target, func(use structBoundUse, written Type) {
		for _, name := range typeParameterNames(written) {
			if use.arg == nil {
				use.arg = inputs[name]
			}
		}
		if use.arg == nil {
			return
		}
		if _, direct := written.(TypeParameterType); !direct {
			use.written, use.inputs = written, inputs
		}
		uses = append(uses, use)
	})
	return uses
}

// constrainedArguments visits the arguments in t of structs that constrain
// them.
func constrainedArguments(t Type, visit func(use structBoundUse, argument Type)) {
	walkType(t, func(t Type) {
		applied, ok := t.(AppliedType)
		if !ok {
			return
		}
		st, ok := applied.Base.(StructType)
		if !ok {
			return
		}
		constrained := structParamConstraints(st)
		for i, argument := range applied.Arguments {
			if i < len(st.TypeParams) {
				if use, ok := constrained[st.TypeParams[i].Name]; ok {
					visit(use, argument)
				}
			}
		}
		if bounds := appliedStructBounds(st); len(bounds) != 0 && len(applied.Arguments) == len(st.TypeParams) {
			subst := map[string]Type{}
			for i, param := range st.TypeParams {
				subst[param.Name] = applied.Arguments[i]
			}
			for _, use := range bounds {
				use.constraints = substituteTypes(use.constraints, subst)
				visit(use, substituteType(use.written, subst))
			}
		}
	})
}

// aliasBoundDiagnostics checks the arguments an alias target fixes itself
// (`type Table V = Two String V` fixes K); its uses give the others.
func (c *Checker) aliasBoundDiagnostics(def *ast.TypeAliasDefinition) []Diagnostic {
	alias, ok := lookupAliasInEnv(c.global, identifierName(def.ID))
	if !ok || alias.Definition != def {
		return nil
	}
	var obligations []ConstraintObligation
	constrainedArguments(alias.Target, func(use structBoundUse, argument Type) {
		if typeHasTypeParameter(argument) || typeMentionsUnknown(argument) {
			return
		}
		for _, constraint := range use.constraints {
			obligations = append(obligations, ConstraintObligation{
				Owner: fmt.Sprintf("struct %s", use.owner), TypeParam: use.param,
				Constraint: constraint, Subject: argument, Node: def.TargetType,
			})
		}
	})
	return c.evaluateObligations(obligations)
}

func lookupStructInEnv(env *Environment, name string) (StructType, bool) {
	if env == nil || name == "" {
		return StructType{}, false
	}
	decl, _ := env.Lookup(name)
	st, ok := decl.(StructType)
	return st, ok
}

func lookupAliasInEnv(env *Environment, name string) (AliasType, bool) {
	if env == nil || name == "" {
		return AliasType{}, false
	}
	decl, _ := env.Lookup(name)
	alias, ok := decl.(AliasType)
	return alias, ok
}

// structParamConstraints gathers each type parameter's inline and where-clause
// constraints.
func structParamConstraints(st StructType) map[string]structBoundUse {
	out := map[string]structBoundUse{}
	add := func(name string, constraints []Type, nodes []ast.TypeExpression) {
		if name == "" || len(constraints) == 0 {
			return
		}
		use := out[name]
		use.owner, use.param = st.StructName, name
		use.constraints = append(use.constraints, constraints...)
		use.nodes = append(use.nodes, nodes...)
		out[name] = use
	}
	for _, param := range st.TypeParams {
		add(param.Name, param.Constraints, param.ConstraintNodes)
	}
	for _, clause := range st.Where {
		add(clause.TypeParam, clause.Constraints, clause.ConstraintNodes)
	}
	return out
}

func structBoundUses(env *Environment, expr ast.TypeExpression) []structBoundUse {
	var uses []structBoundUse
	var walk func(ast.TypeExpression)
	walk = func(expr ast.TypeExpression) {
		switch t := expr.(type) {
		case *ast.GenericTypeExpression:
			if base, ok := t.Base.(*ast.SimpleTypeExpression); ok && base.Name != nil {
				if alias, found := lookupAliasInEnv(env, base.Name.Name); found {
					uses = append(uses, aliasBoundUses(alias, t.Arguments)...)
				}
				if st, found := lookupStructInEnv(env, base.Name.Name); found {
					constrained := structParamConstraints(st)
					for idx, arg := range t.Arguments {
						if idx >= len(st.TypeParams) {
							break
						}
						if use, ok := constrained[st.TypeParams[idx].Name]; ok {
							use.arg = arg
							uses = append(uses, use)
						}
					}
					for _, use := range appliedStructBounds(st) {
						use.inputs = map[string]ast.TypeExpression{}
						for i, arg := range t.Arguments {
							if i < len(st.TypeParams) {
								use.inputs[st.TypeParams[i].Name] = arg
							}
						}
						if use.arg = use.inputs[typeParameterNames(use.written)[0]]; use.arg != nil {
							uses = append(uses, use)
						}
					}
				}
			}
			walk(t.Base)
			for _, arg := range t.Arguments {
				walk(arg)
			}
		case *ast.NullableTypeExpression:
			walk(t.InnerType)
		case *ast.ResultTypeExpression:
			walk(t.InnerType)
		case *ast.UnionTypeExpression:
			for _, member := range t.Members {
				walk(member)
			}
		case *ast.FunctionTypeExpression:
			for _, param := range t.ParamTypes {
				walk(param)
			}
			walk(t.ReturnType)
		}
	}
	walk(expr)
	return uses
}

// impliedStructBounds returns the where-specs implied for the declaration's
// own type parameters and the obligations for concrete arguments, which are
// checked once at the declaration rather than at each call.
func (c *declarationCollector) impliedStructBounds(exprs []ast.TypeExpression, params []GenericParamSpec, scope map[string]Type) ([]WhereConstraintSpec, []ConstraintObligation) {
	own := map[string]bool{}
	for _, param := range params {
		own[param.Name] = true
	}
	inScope := map[string]bool{}
	for name, typ := range scope {
		if _, ok := typ.(TypeParameterType); ok {
			inScope[name] = true
		}
	}
	var where []WhereConstraintSpec
	var concrete []ConstraintObligation
	for _, expr := range exprs {
		for _, use := range structBoundUses(c.env, expr) {
			if simple, ok := use.arg.(*ast.SimpleTypeExpression); ok && use.written == nil && simple.Name != nil && own[simple.Name.Name] {
				name := simple.Name.Name
				where = append(where, WhereConstraintSpec{TypeParam: name, Subject: TypeParameterType{ParameterName: name}, Constraints: use.constraints})
				continue
			}
			resolve := func(arg ast.TypeExpression) Type {
				return c.resolveTypeExpressionWithOptions(arg, scope, typeResolutionOptions{})
			}
			subject := use.subject(resolve)
			if use.applied && subject != nil && typeMentionsParameters(subject, own) {
				where = append(where, impliedAppliedBound(subject, use.requirements(resolve)))
				continue
			}
			if subject == nil || typeMentionsUnknown(subject) || typeMentionsParameters(subject, inScope) {
				continue
			}
			for _, constraint := range use.requirements(resolve) {
				concrete = append(concrete, ConstraintObligation{
					Owner:      fmt.Sprintf("struct %s", use.owner),
					TypeParam:  use.param,
					Constraint: constraint,
					Subject:    subject,
					Node:       use.arg,
				})
			}
		}
	}
	return where, concrete
}

func impliedAppliedBound(subject Type, constraints []Type) WhereConstraintSpec {
	return WhereConstraintSpec{TypeParam: constraintSubjectKey(subject), Subject: subject, Constraints: constraints}
}

// pushImplementationScope opens the bounds that hold inside an impl's methods:
// its own and those of a constrained struct it targets (`impl Display for
// SortedBag T`), which every such value satisfies.
func (c *Checker) pushImplementationScope(spec *ImplementationSpec) {
	where := append([]WhereConstraintSpec(nil), spec.Where...)
	own := map[string]bool{}
	for _, param := range spec.TypeParams {
		own[param.Name] = true
	}
	if spec.Definition != nil {
		parameters := &declarationCollector{env: c.global, localTypeNames: c.localTypeNames}
		scope := map[string]Type{}
		for name := range own {
			scope[name] = TypeParameterType{ParameterName: name}
		}
		resolve := func(arg ast.TypeExpression) Type {
			return parameters.resolveTypeExpressionWithOptions(arg, scope, typeResolutionOptions{})
		}
		for _, use := range structBoundUses(c.global, spec.Definition.TargetType) {
			if use.applied {
				if subject := use.subject(resolve); subject != nil && typeHasTypeParameter(subject) {
					where = append(where, impliedAppliedBound(subject, use.requirements(resolve)))
				}
				continue
			}
			if simple, ok := use.arg.(*ast.SimpleTypeExpression); ok && use.written == nil && simple.Name != nil && own[simple.Name.Name] {
				where = append(where, WhereConstraintSpec{
					TypeParam: simple.Name.Name, Subject: TypeParameterType{ParameterName: simple.Name.Name}, Constraints: use.constraints,
				})
			}
		}
	}
	c.pushConstraintScope(spec.TypeParams, where)
}

// concreteStructBoundDiagnostics checks a type annotation inside a body
// (`m: HashMap f64 i32 := ...`): each constrained struct named with concrete
// arguments must satisfy its constraints. Arguments that mention a type
// parameter are checked where that parameter is bound instead.
func (c *Checker) concreteStructBoundDiagnostics(expr ast.TypeExpression) []Diagnostic {
	if expr == nil || c.structBoundsChecked[expr] {
		return nil
	}
	if c.structBoundsChecked == nil {
		c.structBoundsChecked = map[ast.TypeExpression]bool{}
	}
	c.structBoundsChecked[expr] = true
	var obligations []ConstraintObligation
	for _, use := range structBoundUses(c.global, expr) {
		subject := use.subject(c.resolveTypeReference)
		if subject == nil || typeMentionsUnknown(subject) || typeHasTypeParameter(subject) {
			continue
		}
		for _, constraint := range use.requirements(c.resolveTypeReference) {
			obligations = append(obligations, ConstraintObligation{
				Owner:      fmt.Sprintf("struct %s", use.owner),
				TypeParam:  use.param,
				Constraint: constraint,
				Subject:    subject,
				Node:       use.arg,
			})
		}
	}
	diags := c.evaluateObligations(obligations)
	if len(diags) > 0 {
		if c.structBoundFailures == nil {
			c.structBoundFailures = map[string]bool{}
		}
		for _, ob := range obligations {
			c.structBoundFailures[structBoundFailureKey(ob)] = true
		}
	}
	return diags
}

// structBoundFailureKey identifies an unmet constraint already reported at a
// type annotation, so method calls on the badly typed value do not repeat it.
func structBoundFailureKey(ob ConstraintObligation) string {
	return typeName(ob.Constraint) + "|" + typeName(ob.Subject)
}

func typeHasTypeParameter(t Type) bool {
	return len(typeParameterNames(t)) != 0
}

// typeParameterNames lists the type parameters named in t.
func typeParameterNames(t Type) []string {
	var names []string
	walkType(t, func(t Type) {
		if param, ok := t.(TypeParameterType); ok {
			names = append(names, param.ParameterName)
		}
	})
	return names
}

// walkType visits t and the types it is made of.
func walkType(t Type, visit func(Type)) {
	visit(t)
	walk := func(parts ...Type) {
		for _, part := range parts {
			walkType(part, visit)
		}
	}
	switch v := t.(type) {
	case AppliedType:
		walk(v.Base)
		walk(v.Arguments...)
	case NullableType:
		walk(v.Inner)
	case UnionLiteralType:
		walk(v.Members...)
	case UnionType:
		if len(v.TypeParams) == 0 { // an instantiated generic union, or a plain one
			walk(v.Variants...)
		}
	case FunctionType:
		walk(v.Params...)
		walk(v.Return)
	case ArrayType:
		walk(v.Element)
	case IteratorType:
		walk(v.Element)
	case RangeType:
		walk(v.Element)
	case MapType:
		walk(v.Key, v.Value)
	case FutureType:
		walk(v.Result)
	case StructInstanceType:
		walk(v.TypeArgs...)
	}
}
