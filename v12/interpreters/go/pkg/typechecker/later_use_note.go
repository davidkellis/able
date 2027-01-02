package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// earlierUseNote ends the message about a name whose type an earlier use
// determined (spec 5.1.2) and that does not fit here: the uses disagree, so the
// declaration needs the type.
func (c *Checker) earlierUseNote(env *Environment, expr ast.Expression) string {
	for {
		member, field := expr.(*ast.MemberAccessExpression)
		if !field {
			break
		}
		expr = member.Object // the uses of a field decide the type of its struct
	}
	ident, ok := expr.(*ast.Identifier)
	if !ok || env == nil {
		return ""
	}
	for i := len(c.pendingLocals) - 1; i >= 0; i-- {
		pending := &c.pendingLocals[i]
		if pending.name != ident.Name {
			continue
		}
		typ, found := env.Lookup(ident.Name)
		if declared, here := pending.env.symbols[ident.Name]; !here || !found || !sameBindingType(declared, typ) || !pending.resolved && pending.weak == nil {
			return ""
		}
		return fmt.Sprintf("; `%s` is %s by an earlier use: annotate it if that is not meant (`%s: Type := ...`)", ident.Name, typeName(typ), ident.Name)
	}
	return ""
}

// explainEarlierUse adds that note to the reports about a call's arguments, for
// its receiver (`xs.push(value)`) or the argument itself.
func (c *Checker) explainEarlierUse(env *Environment, call *ast.FunctionCall, diags []Diagnostic) {
	if len(c.pendingLocals) == 0 {
		return
	}
	for i := range diags {
		for _, argument := range call.Arguments {
			if diags[i].Node != ast.Node(argument) || !strings.Contains(diags[i].Message, ", expected ") || strings.Contains(diags[i].Message, " by an earlier use") {
				continue
			}
			note := c.earlierUseNote(env, argument)
			if member, ok := call.Callee.(*ast.MemberAccessExpression); ok && note == "" {
				note = c.earlierUseNote(env, member.Object)
			}
			diags[i].Message += note
		}
	}
}

// resultOfUnknownArguments makes the type parameters unknown that a call's
// result keeps because an argument has no known type: they are none of the
// caller's, and what the argument lacks is reported there.
func (c *Checker) resultOfUnknownArguments(call *ast.FunctionCall, result Type) (Type, bool) {
	callee, _ := c.infer.get(call.Callee)
	fn, ok := callee.(FunctionType)
	if !ok || len(fn.TypeParams) == 0 || result == nil || len(call.Arguments) < len(fn.Params) {
		return nil, false
	}
	open := map[string]Type{}
	names := map[string]bool{}
	for i, param := range fn.Params {
		argument := call.Arguments[i]
		if lambda, ok := argument.(*ast.LambdaExpression); ok {
			argument = lambda.Body // the lambda itself has the result expected of it
		}
		typ, known := c.infer.get(argument)
		if known && !typeMentionsUnknown(typ) && !containsUnknownType(typ) {
			continue
		}
		for _, own := range sourceCallTypeParameters(fn) {
			if typeMentionsParameters(param, map[string]bool{own.Name: true}) {
				open[own.Name], names[own.Name] = UnknownType{}, true
			}
		}
	}
	if len(open) == 0 || !typeMentionsParameters(result, names) || !c.typeUndetermined(result) {
		return nil, false
	}
	return substituteType(result, open), true
}
