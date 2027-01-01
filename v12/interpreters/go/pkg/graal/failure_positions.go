package graal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"able/interpreter-go/pkg/ast"
)

// nodePosition prints as `line:column`, or `line` when the column is
// unknown, whatever verb a message formats it with.
type nodePosition struct{ line, column int }

func (p nodePosition) Format(state fmt.State, _ rune) {
	fmt.Fprint(state, p.line)
	if p.column > 0 {
		fmt.Fprint(state, ":", p.column)
	}
}

func lineOf(node ast.Node) nodePosition {
	if node == nil {
		return nodePosition{}
	}
	start := node.Span().Start
	return nodePosition{start.Line, start.Column}
}

// locatedFailure matches an error text that starts with its position.
var locatedFailure = regexp.MustCompile(`^(\S+?):([1-9]\d*(?::\d+)?): `)

type failedNode struct {
	err  error
	node ast.Node
}

// noteFailure remembers the innermost written expression or statement that an
// error left, for placeFailure.
func (g *gen) noteFailure(err error, node ast.Node) {
	if err == nil || node == nil || lineOf(node).line == 0 || g.failed.err != nil && errors.Is(err, g.failed.err) {
		return
	}
	g.failed.err, g.failed.node = err, node
}

// placeFailure gives an error of the function being compiled a position.
func (g *gen) placeFailure(err error) error {
	var tooLarge *methodTooLargeError
	if err == nil || errors.As(err, &tooLarge) || locatedFailure.MatchString(err.Error()) {
		return err
	}
	var node ast.Node = g.fn.fn
	if g.failed.err != nil && errors.Is(err, g.failed.err) {
		node = g.failed.node
	}
	if lineOf(node).line == 0 {
		return err
	}
	return fmt.Errorf("%s:%d: %w", sourceFile(node, g.file), lineOf(node), err)
}

// missingOperator reports operands without an implementation as the checker
// does.
func (g *gen) missingOperator(expr *ast.BinaryExpression, left valType) error {
	right, err := g.inferType(expr.Right)
	if err != nil {
		return err // the operand itself is wrong
	}
	if right.kind != kindNever {
		return g.fail(expr, "'%s' has no implementation for %s and %s%s", expr.Operator, left, right, taskHint(left, right))
	}
	return g.fail(expr, "'%s' has no implementation for %s%s", expr.Operator, left, taskHint(left))
}

// checkedPackages names the package of each file of the checked program.
var checkedPackages map[string]string

// describeCompileFailure prints an error in a program's source as the checker
// prints its own.
func describeCompileFailure(err error) string {
	text := err.Error()
	match := locatedFailure.FindStringSubmatch(text)
	if match == nil {
		return text
	}
	file := match[1]
	if abs, absErr := filepath.Abs(file); absErr == nil {
		if _, statErr := os.Stat(abs); statErr == nil {
			file = abs
		}
	}
	message := text[len(match[0]):]
	if name := checkedPackages[declarationPath(file)]; name != "" {
		message = name + ": typechecker: " + message
	}
	return fmt.Sprintf("typechecker: %s:%s %s", file, match[2], message)
}

// failureFile is the file of node: a function of several files' package, or a
// copy of one for its callers, may not say it itself.
func (g *gen) failureFile(node ast.Node) string {
	file := g.file
	if g.fn != nil && g.fn.fn != nil {
		file = sourceFile(g.fn.fn, file)
	}
	return sourceFile(node, file)
}
