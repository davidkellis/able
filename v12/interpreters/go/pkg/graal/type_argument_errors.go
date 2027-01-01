package graal

import (
	"errors"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Type resolution and inference run without the expression being compiled. The
// innermost one (locateFailure), or the declaration that reports the error,
// supplies its place.
type sourcePlace struct {
	file      string
	line, col int
}

func (place *sourcePlace) locate(file string, node ast.Node) {
	if place.line != 0 || lineOf(node).line == 0 {
		return
	}
	start := node.Span().Start
	*place = sourcePlace{file: sourceFile(node, file), line: start.Line, col: start.Column}
}

func (place sourcePlace) prefix() string {
	if place.line == 0 {
		return ""
	}
	return fmt.Sprintf("%s:%d:%d: ", place.file, place.line, place.col)
}

type placedError interface {
	error
	locate(file string, node ast.Node)
}

// locateCallee also names a generic lambda by the variable it is called through.
func locateCallee(place *sourcePlace, callee *string, file string, node ast.Node) {
	if name := calleeName(node); name != "" && strings.HasPrefix(*callee, "poly_lambda_") {
		*callee = name
	}
	place.locate(file, node)
}

// unresolvedTypeName is a type name that nothing in scope declares.
type unresolvedTypeName struct {
	sourcePlace
	name string
}

func (e *unresolvedTypeName) Error() string {
	return fmt.Sprintf("%scannot resolve type %s; check its spelling, imports and type arguments", e.prefix(), lexicalSourceName(e.name))
}

// pendingTypeArgument is a type parameter of a callee that the arguments seen
// so far leave open.
type pendingTypeArgument struct {
	sourcePlace
	name, callee string
}

func (e *pendingTypeArgument) locate(file string, node ast.Node) {
	locateCallee(&e.sourcePlace, &e.callee, file, node)
}

func (e *pendingTypeArgument) Error() string { return e.prefix() + openArgumentText(e.name, e.callee) }

// openStructLiteral is a literal whose fields leave a type argument open
// (`Box { v: nil }`). As an argument it waits for the others.
type openStructLiteral struct{ error }

func (e *openStructLiteral) Unwrap() error { return e.error }

// uninferredTypeArgument is one that a type in the callee's signature needs.
type uninferredTypeArgument struct {
	sourcePlace
	name, callee string
}

func (e *uninferredTypeArgument) locate(file string, node ast.Node) {
	locateCallee(&e.sourcePlace, &e.callee, file, node)
}

func (e *uninferredTypeArgument) Error() string {
	return e.prefix() + openArgumentText(e.name, e.callee)
}

func openArgumentText(name, callee string) string {
	if callee == "" {
		return "cannot infer " + name
	}
	name, callee = lexicalSourceName(name), lexicalSourceName(callee)
	return fmt.Sprintf("cannot infer type argument %s of this call to %s; write it explicitly, as in %s<...>(...)", name, callee, callee)
}

// calleeInference names the call in an inference failure: to its caller, an
// unresolved name that is the callee's own parameter is a type argument.
func calleeInference(err error, tmpl *fnSig) error {
	if err == nil || tmpl == nil {
		return err
	}
	return namedInference(err, tmpl.typeParams, tmpl.name)
}

func namedInference(err error, params []string, callee string) error {
	var pending *pendingTypeArgument
	if errors.As(err, &pending) {
		if pending.callee == "" && isTypeParameterName(params, pending.name) {
			pending.callee = callee
		}
		return err
	}
	var uninferred *uninferredTypeArgument
	if errors.As(err, &uninferred) {
		if uninferred.callee == "" {
			uninferred.callee = callee
		}
		return err
	}
	var unresolved *unresolvedTypeName
	if errors.As(err, &unresolved) && isTypeParameterName(params, unresolved.name) {
		return &uninferredTypeArgument{sourcePlace: unresolved.sourcePlace, name: unresolved.name, callee: callee}
	}
	return err
}

func parameterNames(groups ...[]*ast.GenericParameter) []string {
	var names []string
	for _, parameters := range groups {
		for _, parameter := range parameters {
			if parameter != nil && parameter.Name != nil {
				names = append(names, parameter.Name.Name)
			}
		}
	}
	return names
}

// calleeName is the name a call is written with.
func calleeName(node ast.Node) string {
	call, ok := node.(*ast.FunctionCall)
	if !ok {
		return ""
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		name, _ := member.Member.(*ast.Identifier)
		return identifierText(name)
	}
	name, _ := call.Callee.(*ast.Identifier)
	return identifierText(name)
}

func identifierText(id *ast.Identifier) string {
	if id == nil {
		return ""
	}
	return id.Name
}

func isTypeParameterName(params []string, name string) bool {
	for _, param := range params {
		if param == name {
			return true
		}
	}
	return false
}

func locateTypeError(err error, file string, node ast.Node) {
	var placed placedError
	if err != nil && errors.As(err, &placed) {
		placed.locate(file, node)
	}
}

// placedFailure is the type error that format only passes on, placed at node.
func (g *gen) placedFailure(node ast.Node, format string, args []any) error {
	if format != "%v" || len(args) != 1 {
		return nil
	}
	err, _ := args[0].(error)
	var placed placedError
	if err == nil || !errors.As(err, &placed) {
		return nil
	}
	placed.locate(g.file, node)
	return err
}

// placeError places err at node. A type error keeps its own, more exact place.
func placeError(file string, node ast.Node, err error) error {
	var placed placedError
	if errors.As(err, &placed) {
		placed.locate(file, node)
		return err
	}
	return fmt.Errorf("%s:%d: %w", sourceFile(node, file), lineOf(node), err)
}
