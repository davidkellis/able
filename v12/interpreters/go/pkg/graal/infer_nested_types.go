package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func sourceTypeParameters(fn *fnSig) []string {
	var names []string
	for _, name := range fn.typeParams {
		if !strings.HasPrefix(name, "$argument_") {
			names = append(names, name)
		}
	}
	return names
}

func bindNestedType(expr ast.TypeExpression, got valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (bool, error) {
	bind := func(expr ast.TypeExpression, typ valType) error {
		return bindTypeExpr(expr, typ, bound, params, structs, ifaces, subst)
	}
	switch t := expr.(type) {
	case *ast.UnionTypeExpression:
		return true, bindUnionTypePattern(t, got, bound, params, structs, ifaces, subst)
	case *ast.ResultTypeExpression:
		if got.kind == kindResult && got.elem != nil {
			return true, bind(t.InnerType, *got.elem)
		}
		// Error is the fixed failure alternative; a success value supplies
		// evidence for the inner parameters without an explicit Result tag.
		success, found := unionSuccess(got, structs)
		if !found {
			return true, nil
		}
		return true, bind(t.InnerType, success)
	case *ast.NullableTypeExpression:
		// Nil is the fixed failure alternative and supplies no evidence for
		// the inner parameters. The completed signature still validates them.
		if got.kind == kindNil {
			return true, nil
		}
		if got.kind == kindOption && got.elem != nil {
			return true, bind(t.InnerType, *got.elem)
		}
		if got.kind == kindResult && got.elem != nil && got.elem.kind == kindOption {
			got = outcomeType(kindResult, *got.elem.elem) // `!(?U)` is `?(!U)`
		}
		return true, bind(t.InnerType, got)
	case *ast.FunctionTypeExpression:
		if got.kind == kindFunc {
			shape := functionShape(got)
			if len(t.ParamTypes) != len(shape.params) {
				return true, fmt.Errorf("function argument has the wrong parameter count")
			}
			for i, expr := range t.ParamTypes {
				if err := bind(expr, shape.params[i]); err != nil {
					// A function whose parameter accepts what the caller
					// passes converts (spec 7.2.4).
					passed, known := resolveTypeEnv(expr, structs, ifaces, bound)
					if known != nil || !assignableType(passed, shape.params[i], structs) {
						return true, err
					}
				}
			}
			return true, bind(t.ReturnType, shape.ret)
		}
	case *ast.GenericTypeExpression:
		name, ok := typeNameOf(t.Base)
		if !ok {
			return false, nil
		}
		if constructor := constructorBinding(name, bound, subst); constructor != nil {
			args := constructor.appliedArguments(got)
			if args == nil && len(t.Arguments) == constructor.arity {
				// `Self B` for a union, optional or Result also takes a value
				// of one member.
				switch {
				case constructor.union != nil:
					return true, bindGenericUnionMember(t.Arguments, constructor.union, constructor.prefix, got, bound, params, structs, ifaces, subst)
				case constructor.kernel == kindOption:
					return true, bind(ast.NewNullableTypeExpression(t.Arguments[0]), got)
				case constructor.kernel == kindResult:
					return true, bind(ast.NewResultTypeExpression(t.Arguments[0]), got)
				}
			}
			if args == nil || len(args) != len(t.Arguments) {
				return false, nil
			}
			for i, arg := range t.Arguments {
				if err := bind(arg, args[i]); err != nil {
					return true, err
				}
			}
			return true, nil
		}
		if _, taken := bound[name]; params[name] && !taken {
			args := bindConstructorParameter(name, got, len(t.Arguments), bound)
			if args == nil {
				return true, &noOpenPlace{value: got, pattern: t}
			}
			for i, arg := range t.Arguments {
				if err := bind(arg, args[i]); err != nil {
					return true, err
				}
			}
			return true, nil
		}
		var args []valType
		if template := structTemplates[name]; template != nil && template.kernelKind != kindVoid && got.elem != nil && template.kernelKind == got.kind {
			args = []valType{*got.elem}
		}
		// These are language/kernel type constructors, not nominal names.
		if args != nil {
			// Canonical kernel identity also works through import renames.
		} else if len(t.Arguments) == 1 && got.elem != nil &&
			((name == "Future" && got.kind == kindFuture) ||
				(name == "Channel" && got.kind == kindChannel) ||
				(name == "Iterator" && got.kind == kindIter) ||
				(name == "Array" && got.kind == kindArray)) {
			args = []valType{*got.elem}
		} else if element, ok := rangeArgument(got); ok && name == "Range" && structTemplates[name] == nil && len(t.Arguments) == 1 {
			args = []valType{element}
		} else if tmpl := structTemplates[name]; tmpl != nil && got.kind == kindStruct {
			layout := tmpl.specs[got.class]
			if layout != nil {
				args = nominalArguments(got, layout)
			}
		} else if tmpl := ifaces[name]; tmpl != nil && got.kind == kindInterface {
			if layout := tmpl.specs[got.class]; layout != nil {
				args = interfaceArguments(got, layout)
			}
		} else if tmpl := unionTemplates[name]; tmpl != nil {
			if layout := allUnions[got.class]; got.kind == kindUnion && layout != nil && layout.declaration == tmpl {
				args = unionArguments(got, layout)
			} else {
				return true, bindGenericUnionMember(t.Arguments, tmpl, nil, got, bound, params, structs, ifaces, subst)
			}
		}
		if args == nil {
			args = implementedInterfaceArguments(name, got, structs, ifaces)
		}
		if args == nil {
			return false, nil
		}
		if len(t.Arguments) != len(args) {
			return true, fmt.Errorf("type %s has the wrong argument count", name)
		}
		for i, arg := range t.Arguments {
			if err := bind(arg, args[i]); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	return false, nil
}

// unionSuccess is what a value says about T where `!T` is expected: a union
// without its Error members (`BadText | i32` is an i32), or nothing when every
// value is an Error.
func unionSuccess(got valType, structs map[string]*structLayout) (valType, bool) {
	if got.kind != kindUnion || valueError(got, structs) {
		return got, !isError(got, structs)
	}
	variants := unionValueLayout(got).variants
	var successes []valType
	for _, variant := range variants {
		if !isError(variant, structs) {
			successes = append(successes, variant)
		}
	}
	if grouped := groupAlternatives(got, successes); len(grouped) == 1 {
		return grouped[0], true
	}
	switch len(successes) {
	case 0:
		return valType{}, false
	case 1:
		return successes[0], true
	case len(variants):
		return got, true
	}
	return withUnionGroups(internInlineUnion(successes), groupAlternatives(got, successes)), true
}
