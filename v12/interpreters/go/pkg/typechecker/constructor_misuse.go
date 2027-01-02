package typechecker

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// constructorMisuse reports declarations and uses of constructor parameters
// that spec 7.1.6 rules out: on anything but a function or method, standing
// alone as the type of a value, applied to different numbers of types, or
// bounded by an interface that is not for such constructors.
func (c *Checker) constructorMisuse(module *ast.Module) []Diagnostic {
	w := &constructorUseWalk{c: c, places: map[string]int{}, mixed: map[string]bool{}}
	for _, stmt := range module.Body {
		w.walk(stmt)
	}
	return w.diags
}

type constructorUseWalk struct {
	c      *Checker
	places map[string]int  // of the parameters in scope, 0 for ordinary ones
	mixed  map[string]bool // parameters already reported
	diags  []Diagnostic
}

func (w *constructorUseWalk) report(node ast.Node, format string, args ...any) {
	w.diags = append(w.diags, Diagnostic{Message: "typechecker: " + fmt.Sprintf(format, args...) + " (spec 7.1.6)", Node: node})
}

// walk visits node in the current scope of type parameters.
func (w *constructorUseWalk) walk(node ast.Node) {
	ast.Walk(node, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition:
			w.function(n.GenericParams, ast.SignatureTypes(n.Params, n.ReturnType), n.WhereClause, n.Body)
			return false
		case *ast.FunctionSignature:
			w.function(n.GenericParams, ast.SignatureTypes(n.Params, n.ReturnType), n.WhereClause, n.DefaultImpl)
			return false
		case *ast.LambdaExpression:
			w.onlyFunctions("a lambda", n.GenericParams)
		case *ast.StructDefinition:
			w.onlyFunctions("a struct", n.GenericParams)
		case *ast.UnionDefinition:
			w.onlyFunctions("a union", n.GenericParams)
		case *ast.TypeAliasDefinition:
			w.onlyFunctions("a type alias", n.GenericParams)
		case *ast.InterfaceDefinition:
			w.onlyFunctions("an interface", n.GenericParams)
		case *ast.MethodsDefinition:
			w.onlyFunctions("a `methods` block", n.GenericParams)
		case *ast.ImplementationDefinition:
			w.onlyFunctions("an implementation", n.GenericParams)
		case *ast.FunctionCall:
			w.walk(n.Callee)
			for _, argument := range n.Arguments {
				w.walk(argument)
			}
			for _, argument := range n.TypeArguments {
				w.argument(argument)
			}
			return false
		case ast.TypeExpression:
			w.uses(n)
			return false
		}
		return true
	})
}

func (w *constructorUseWalk) onlyFunctions(what string, params []*ast.GenericParameter) {
	for _, param := range params {
		if param != nil && param.Places != 0 && param.Name != nil {
			w.report(param, "%s cannot declare the parameter `%s`: only functions and methods have parameters for constructors", what, ast.ParameterLabel(param))
		}
	}
}

func (w *constructorUseWalk) function(params []*ast.GenericParameter, signature []ast.TypeExpression, where []*ast.WhereClauseConstraint, body ast.Node) {
	outer, mixed := w.places, w.mixed
	w.places, w.mixed = maps.Clone(outer), maps.Clone(mixed)
	defer func() { w.places, w.mixed = outer, mixed }()
	for _, param := range params {
		if param != nil && param.Name != nil {
			w.places[param.Name.Name] = param.Places
			delete(w.mixed, param.Name.Name)
		}
	}
	for _, param := range params {
		if param == nil || param.Name == nil {
			continue
		}
		w.bounds(param.Name.Name, param.Constraints)
		if param.Places == 0 {
			w.standsAndApplied(param.Name.Name, signature)
		}
	}
	for _, expr := range signature {
		w.uses(expr)
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		name, simple := clause.TypeParam.(*ast.SimpleTypeExpression)
		if !simple {
			w.uses(clause.TypeParam)
			continue
		}
		w.bounds(identifierName(name.Name), clause.Constraints)
	}
	if body != nil {
		w.walk(body)
	}
}

// standsAndApplied reports a parameter without places that the signature uses
// both ways.
func (w *constructorUseWalk) standsAndApplied(name string, signature []ast.TypeExpression) {
	uses := ast.ParameterUses{Name: name}
	for _, expr := range signature {
		uses.Read(expr)
	}
	if uses.Alone == nil || len(uses.Applied) == 0 {
		return
	}
	w.mixed[name] = true
	w.report(uses.Alone, "%s is applied in `%s`, so it stands for a constructor and is no type of a value on its own here", name, formatTypeExpressionNode(uses.Applied[0]))
}

func (w *constructorUseWalk) uses(expr ast.TypeExpression) {
	ast.EachTypeUse(expr, func(name *ast.SimpleTypeExpression, applied *ast.GenericTypeExpression) {
		text := identifierName(name.Name)
		places := w.places[text]
		switch {
		case places == 0 || w.mixed[text]:
		case applied == nil:
			w.report(name, "%s stands for a constructor with %s, which is no type of a value; apply it, like `%s`", text, countedPlaces(places), text+strings.Repeat(" i32", places))
		case len(applied.Arguments) != places:
			w.report(applied, "%s has %s, and `%s` applies it to %d", text, countedPlaces(places), formatTypeExpressionNode(applied), len(applied.Arguments))
		}
	})
}

// argument checks a type argument of a call, which may be a constructor.
func (w *constructorUseWalk) argument(expr ast.TypeExpression) {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
	case *ast.GenericTypeExpression:
		for _, argument := range t.Arguments {
			w.uses(argument)
		}
	default:
		w.uses(expr)
	}
}

// bounds checks that the interfaces bounding a parameter are for what it
// stands for.
func (w *constructorUseWalk) bounds(name string, bounds []*ast.InterfaceConstraint) {
	places, declared := w.places[name]
	if !declared || w.mixed[name] {
		return
	}
	for _, bound := range bounds {
		if bound == nil {
			continue
		}
		expr, written := bound.InterfaceType, 0
		if applied, ok := expr.(*ast.GenericTypeExpression); ok {
			expr, written = applied.Base, len(applied.Arguments)
			for _, argument := range applied.Arguments {
				w.uses(argument)
			}
		}
		simple, ok := expr.(*ast.SimpleTypeExpression)
		if !ok {
			continue
		}
		decl, _ := lookupTypeNameIn(w.c.global, identifierName(simple.Name))
		iface, _, ok := resolveInterfaceDecl(decl, nil)
		if !ok {
			continue
		}
		label := formatTypeExpressionNode(expr)
		open := interfaceConstructorArity(iface)
		needed := len(iface.TypeParams) - open
		switch {
		case places == 0 && open != 0 && written == needed:
			w.report(bound.InterfaceType, "%s is an interface for constructors with %s, and %s stands for a complete type here; apply %s where it is the type of a value, like `%s`", label, countedPlaces(open), name, name, name+strings.Repeat(" i32", open))
		case places == 0:
		case open == 0:
			w.report(bound.InterfaceType, "%s stands for a constructor, and %s is an interface for complete types; bound what %s is applied to, like `where %s: %s`", name, label, name, name+strings.Repeat(" i32", places), formatTypeExpressionNode(bound.InterfaceType))
		case open != places:
			w.report(bound.InterfaceType, "%s has %s, and %s is an interface for constructors with %d", name, countedPlaces(places), label, open)
		case written == len(iface.TypeParams):
			last := "last type argument"
			if open > 1 {
				last = fmt.Sprintf("last %d type arguments", open)
			}
			w.report(bound.InterfaceType, "leave out the %s of %s in this bound: %s stands for the constructor, and the body puts in the type", last, label, name)
		case written != needed:
			names := make([]string, 0, needed)
			for _, param := range iface.TypeParams[:needed] {
				names = append(names, param.Name)
			}
			w.report(bound.InterfaceType, "%s needs %s before its open places here: `%s: %s`", label, plural(needed, "type argument"), name, strings.Join(slices.Insert(names, 0, label), " "))
		}
	}
}
