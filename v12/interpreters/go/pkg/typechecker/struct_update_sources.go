package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkUpdateSources checks the `...source` parts of a struct literal
// (§4.5.2). Every source has the literal's struct type with the same type
// arguments, so the first source whose arguments are known fixes them when
// the literal writes none. It returns those arguments and copies the
// sources' field types into fields.
func (c *Checker) checkUpdateSources(env *Environment, expr *ast.StructLiteral, info StructType, name string, args []Type, fields map[string]Type) ([]Diagnostic, []Type) {
	var diags []Diagnostic
	for _, src := range expr.FunctionalUpdateSources {
		sourceDiags, sourceType := c.checkExpression(env, src)
		diags = append(diags, sourceDiags...)
		if isUnknownType(sourceType) {
			continue
		}
		source, sourceArgs, ok := structUpdateSource(sourceType)
		if !ok || name != "" && source.StructName != name {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: functional update expects struct %s, got %s", name, describeStructSource(sourceType)),
				Node:    src,
			})
			continue
		}
		if len(sourceArgs) != 0 && len(sourceArgs) == len(info.TypeParams) && !anyContainsUnknown(sourceArgs) {
			if len(args) == 0 {
				args = append([]Type(nil), sourceArgs...)
			} else if !sameTypeArguments(args, sourceArgs) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: functional update expects %s, got %s",
						typeName(AppliedType{Base: info, Arguments: args}), typeName(AppliedType{Base: info, Arguments: sourceArgs})),
					Node: src,
				})
			}
			subst := make(map[string]Type, len(sourceArgs))
			for i, param := range info.TypeParams {
				subst[param.Name] = sourceArgs[i]
			}
			for field, declared := range info.Fields {
				fields[field] = substituteType(declared, subst)
			}
			continue
		}
		for field, typ := range source.Fields {
			fields[field] = typ
		}
	}
	return diags, args
}

// structUpdateSource is the struct a value of type t is, with its arguments.
func structUpdateSource(t Type) (StructInstanceType, []Type, bool) {
	switch typ := t.(type) {
	case AliasType:
		return structUpdateSource(typ.Target)
	case StructInstanceType:
		return typ, typ.TypeArgs, true
	case StructType:
		return StructInstanceType{StructName: typ.StructName, Package: typ.Package, Fields: typ.Fields}, nil, true
	}
	base, args, ok := flattenAppliedType(t)
	if !ok {
		return StructInstanceType{}, nil, false
	}
	if alias, isAlias := base.(AliasType); isAlias {
		target, _ := instantiateAlias(alias, args)
		return structUpdateSource(target)
	}
	st, ok := base.(StructType)
	return StructInstanceType{StructName: st.StructName, Package: st.Package, Fields: st.Fields}, args, ok
}

func anyContainsUnknown(types []Type) bool {
	for _, t := range types {
		if t == nil || containsUnknownType(t) {
			return true
		}
	}
	return false
}

func sameTypeArguments(a, b []Type) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] == nil || isUnknownType(a[i]) || typeName(a[i]) == typeName(b[i]) {
			continue
		}
		if !exactTypeEquivalent(a[i], b[i]) {
			return false
		}
	}
	return true
}
