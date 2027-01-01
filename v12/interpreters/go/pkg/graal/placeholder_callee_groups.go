package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// groupArgumentContexts covers free-function callees that declaredArgumentContexts
// leaves open: overload groups and generic functions. A position whose
// parameter is written as a function type in every candidate of the call's
// arity, the same type in each (spec 7.7), is a placeholder boundary (spec
// 7.6.3). Its context is the candidate's own type when that is known, or a
// bare function kind that bounds the placeholder without typing it.
func (g *gen) groupArgumentContexts(call *ast.FunctionCall) []valType {
	var group []*fnSig
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if _, bound := g.lookupBinding(callee.Name); bound {
			return nil
		}
		group = functionGroup(g.fns[callee.Name], g.generics[callee.Name])
	case *ast.MemberAccessExpression:
		owner, named := callee.Object.(*ast.Identifier)
		member, method := callee.Member.(*ast.Identifier)
		if !named || !method || callee.Safe {
			return nil
		}
		if _, bound := g.lookupBinding(owner.Name); bound {
			return nil
		}
		if pkg := g.aliases[owner.Name]; pkg != nil {
			group = functionGroup(pkg.fnByName[member.Name], pkg.generics[member.Name])
		}
	}
	var lists [][]*ast.FunctionParameter
	var only *fnSig
	for _, candidate := range group {
		if candidate == nil || candidate.fn == nil || !arityAccepts(candidate.fn.Params, len(call.Arguments)) {
			continue
		}
		lists = append(lists, appliedParameters(candidate.fn.Params, candidate.fn.GenericParams, candidate.fn.WhereClause))
		only = candidate
	}
	contexts := callableParameterContexts(lists, len(call.Arguments), 0)
	if contexts != nil && len(lists) == 1 && !only.generic {
		for index, context := range contexts {
			if context.kind == kindFunc && index < len(only.params) && only.params[index].kind == kindFunc {
				contexts[index] = only.params[index]
			}
		}
	}
	return contexts
}

// interfaceArgumentContexts covers a method call that no methods block
// provides: the interface methods the receiver implements, or, when those are
// not known (an interface method on a constrained type parameter), every
// visible interface method of that name and arity. All of them must declare the
// same function type at a position.
func (g *gen) interfaceArgumentContexts(receiver valType, name string, args int) []valType {
	implemented, err := methodsNamed(receiver, name, g.structs, g.ifaces)
	if err != nil {
		return nil // The call itself reports an ambiguity.
	}
	methods, err := genericMethodsNamed(receiver, name, g.structs, g.ifaces)
	if err != nil {
		return nil
	}
	methods = append([]ifaceMethod(nil), methods...)
	for _, bound := range implemented {
		methods = append(methods, bound.method)
	}
	if contexts, found := interfaceMethodContexts(methods, name, args); found {
		return contexts
	}
	contexts, _ := interfaceMethodContexts(g.interfaceMethodsNamed(name), name, args)
	return contexts
}

// interfaceMethodsNamed lists the visible interfaces' declarations of name. A
// generic interface has only signatures until it is instantiated.
func (g *gen) interfaceMethodsNamed(name string) []ifaceMethod {
	var found []ifaceMethod
	for _, layout := range g.ifaces {
		if layout == nil {
			continue
		}
		known := false
		for _, methods := range [][]ifaceMethod{layout.methods, layout.genericMethods} {
			for _, method := range methods {
				if method.sig != nil && method.sig.Name != nil && method.sig.Name.Name == name {
					found, known = append(found, method), true
				}
			}
		}
		if known {
			continue
		}
		for _, sig := range layout.sigs {
			if sig != nil && sig.Name != nil && sig.Name.Name == name {
				found = append(found, ifaceMethod{name: name, sig: sig, generic: true})
			}
		}
	}
	return found
}

func interfaceMethodContexts(methods []ifaceMethod, name string, args int) ([]valType, bool) {
	var lists [][]*ast.FunctionParameter
	var only ifaceMethod
	for _, method := range methods {
		if method.sig != nil && len(method.sig.Params) == args+1 {
			lists = append(lists, appliedParameters(method.sig.Params, method.sig.GenericParams, method.sig.WhereClause))
			only = method
		}
	}
	contexts := callableParameterContexts(lists, args, 1)
	if contexts == nil || len(lists) != 1 || only.generic {
		return contexts, len(lists) != 0
	}
	offset := len(only.params) - args
	for index, context := range contexts {
		if context.kind == kindFunc && offset >= 0 && only.params[index+offset].kind == kindFunc {
			contexts[index] = only.params[index+offset]
		}
	}
	return contexts, true
}

func arityAccepts(params []*ast.FunctionParameter, args int) bool {
	if len(params) == args {
		return true
	}
	if len(params) != args+1 || params[args] == nil {
		return false
	}
	_, nullable := params[args].ParamType.(*ast.NullableTypeExpression)
	return nullable
}

// callableParameterContexts marks the argument positions (parameters offset by
// skip) written as the same function type, or the same container of functions,
// in every parameter list.
func callableParameterContexts(lists [][]*ast.FunctionParameter, args, skip int) []valType {
	return labelledParameterContexts(lists, args, skip, func(fn *ast.FunctionTypeExpression) string { return ast.TypeLabel(fn) })
}

// openCallableContexts marks the positions written as a function type of the
// same arity in every list. The lists come from unrelated types, whose
// parameters may name their own type arguments differently.
func openCallableContexts(lists [][]*ast.FunctionParameter, args int) []valType {
	return labelledParameterContexts(lists, args, 0, func(fn *ast.FunctionTypeExpression) string { return fmt.Sprint(len(fn.ParamTypes)) })
}

func labelledParameterContexts(lists [][]*ast.FunctionParameter, args, skip int, labelOf func(*ast.FunctionTypeExpression) string) []valType {
	if len(lists) == 0 {
		return nil
	}
	var contexts []valType
	for index := 0; index < args; index++ {
		label := ""
		var context valType
		for _, params := range lists {
			param := params[index+skip]
			text := ""
			if param != nil {
				context, text = callableContextOf(param.ParamType, labelOf)
			}
			if text == "" || label != "" && text != label {
				label = ""
				break
			}
			label = text
		}
		if label == "" {
			continue
		}
		if contexts == nil {
			contexts = make([]valType, args)
		}
		contexts[index] = context
	}
	return contexts
}

// callableContextOf is what a parameter type says about placeholders in its
// argument: a function bounds them, and so do the elements of an array of
// functions (`fs: Array (A -> A)`). The label is empty for any other type.
func callableContextOf(typ ast.TypeExpression, labelOf func(*ast.FunctionTypeExpression) string) (valType, string) {
	wrap := func(prefix string, kind kindTag, inner ast.TypeExpression) (valType, string) {
		context, label := callableContextOf(inner, labelOf)
		if label == "" {
			return valType{}, ""
		}
		return valType{kind: kind, elem: &context}, prefix + label
	}
	switch t := typ.(type) {
	case *ast.FunctionTypeExpression:
		return valType{kind: kindFunc}, labelOf(t)
	case *ast.GenericTypeExpression:
		if base, ok := t.Base.(*ast.SimpleTypeExpression); ok && base.Name != nil && base.Name.Name == "Array" && len(t.Arguments) == 1 {
			return wrap("Array ", kindArray, t.Arguments[0])
		}
	case *ast.NullableTypeExpression:
		if context, label := wrap("?", kindOption, t.InnerType); label != "" && context.elem.kind == kindArray {
			return context, label
		}
	case *ast.ResultTypeExpression:
		if context, label := wrap("!", kindResult, t.InnerType); label != "" && context.elem.kind == kindArray {
			return context, label
		}
	}
	return valType{}, ""
}
