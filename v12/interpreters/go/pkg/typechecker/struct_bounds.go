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
}

func lookupStructInEnv(env *Environment, name string) (StructType, bool) {
	if env == nil || name == "" {
		return StructType{}, false
	}
	decl, ok := env.Lookup(name)
	if !ok {
		return StructType{}, false
	}
	switch typed := decl.(type) {
	case StructType:
		return typed, true
	case AliasType:
		inst, _ := instantiateAlias(typed, nil)
		switch resolved := inst.(type) {
		case StructType:
			return resolved, true
		case AppliedType:
			if st, ok := resolved.Base.(StructType); ok {
				return st, true
			}
		}
	}
	return StructType{}, false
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
			if simple, ok := use.arg.(*ast.SimpleTypeExpression); ok && simple.Name != nil && own[simple.Name.Name] {
				name := simple.Name.Name
				where = append(where, WhereConstraintSpec{TypeParam: name, Subject: TypeParameterType{ParameterName: name}, Constraints: use.constraints})
				continue
			}
			subject := c.resolveTypeExpressionWithOptions(use.arg, scope, typeResolutionOptions{})
			if subject == nil || typeMentionsUnknown(subject) || typeMentionsParameters(subject, inScope) {
				continue
			}
			for _, constraint := range use.constraints {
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
		for _, use := range structBoundUses(c.global, spec.Definition.TargetType) {
			if simple, ok := use.arg.(*ast.SimpleTypeExpression); ok && simple.Name != nil && own[simple.Name.Name] {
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
		subject := c.resolveTypeReference(use.arg)
		if subject == nil || typeMentionsUnknown(subject) || typeHasTypeParameter(subject) {
			continue
		}
		for _, constraint := range use.constraints {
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
	var walk func(Type)
	walk = func(t Type) {
		switch v := t.(type) {
		case TypeParameterType:
			names = append(names, v.ParameterName)
		case AppliedType:
			walk(v.Base)
			for _, arg := range v.Arguments {
				walk(arg)
			}
		case NullableType:
			walk(v.Inner)
		case UnionLiteralType:
			for _, member := range v.Members {
				walk(member)
			}
		case UnionType:
			if len(v.TypeParams) == 0 { // an instantiated generic union, or a plain one
				for _, member := range v.Variants {
					walk(member)
				}
			}
		case FunctionType:
			for _, param := range v.Params {
				walk(param)
			}
			walk(v.Return)
		case ArrayType:
			walk(v.Element)
		case IteratorType:
			walk(v.Element)
		case RangeType:
			walk(v.Element)
		case MapType:
			walk(v.Key)
			walk(v.Value)
		case FutureType:
			walk(v.Result)
		case StructInstanceType:
			for _, arg := range v.TypeArgs {
				walk(arg)
			}
		}
	}
	walk(t)
	return names
}
