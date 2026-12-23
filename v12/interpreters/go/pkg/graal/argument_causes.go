package graal

import "able/interpreter-go/pkg/ast"

// A candidate whose arguments cannot be typed is not applicable, so an error
// inside a lambda argument would surface as "no such method" at the enclosing
// call. argumentCauses keeps the errors of candidates that fit in every other
// argument; when the search for the call finds nothing, failCall reports the
// error itself, at its own position.
type argumentCauses map[ast.Span][]error

func (g *gen) noteArgumentCause(arg ast.Expression, cause error) {
	if g.causes == nil {
		g.causes = argumentCauses{}
	}
	span := arg.Span()
	for _, known := range g.causes[span] {
		if known.Error() == cause.Error() {
			return
		}
	}
	g.causes[span] = append(g.causes[span], cause)
}

// forgetArgumentCauses starts a new candidate search for a call.
func (g *gen) forgetArgumentCauses(args []ast.Expression) {
	for _, arg := range args {
		if arg != nil {
			delete(g.causes, arg.Span())
		}
	}
}

// argumentCause is the one error found inside a call's arguments, or nil when
// there is none or the candidates disagree.
func (g *gen) argumentCause(args []ast.Expression) error {
	var cause error
	for _, arg := range args {
		if arg == nil {
			continue
		}
		for _, found := range g.causes[arg.Span()] {
			if cause != nil {
				return nil
			}
			cause = found
		}
	}
	return cause
}

// failCall reports that no candidate accepts a call: the error found inside
// its arguments, or else the given message about the call.
func (g *gen) failCall(at ast.Node, args []ast.Expression, format string, details ...any) error {
	if cause := g.argumentCause(args); cause != nil {
		return cause
	}
	return g.fail(at, format, details...)
}
