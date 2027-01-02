package graal

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Code defined at run time is not checked before it runs (spec 6.10): an
// operation without an applicable declaration raises an Error when it is
// evaluated, and the rest of the definition works. The compiler finds such an
// operation as a located failure, notes it here and compiles the unit again;
// the noted operation then evaluates its operands and raises.
//
// A generic function can fail for one specialization only, so a failure
// belongs to an operation and the type arguments it was compiled for.
var evaluationFailures map[string]string

type evaluationFailure struct {
	key, message, located string
}

func (failure *evaluationFailure) Error() string { return failure.located }

// locateFailure places a failure of a derived node at the enclosing operation.
func (g *gen) locateFailure(err error, node ast.Node) {
	locateAmbiguity(err, node)
	locateTypeError(err, g.file, node)
	g.noteFailure(err, node)
	var failure *evaluationFailure
	if err != nil && errors.As(err, &failure) && failure.key == "" {
		failure.key, _ = g.evaluationKey(node)
	}
}

// evaluationKey names an operation of a runtime-defined unit. The key is empty
// for a node that the compiler derived.
func (g *gen) evaluationKey(node ast.Node) (string, bool) {
	if dynamicDeclarationContext == nil || !g.inDynamicRealm() && g.file != dynamicDeclarationContext.file || node == nil {
		return "", false
	}
	if !receiverOperation(node) {
		return "", false
	}
	if node.Span() == ast.ZeroSpan() {
		return "", true
	}
	names := make([]string, 0, len(g.subst))
	for name := range g.subst {
		names = append(names, name)
	}
	sort.Strings(names)
	var key strings.Builder
	fmt.Fprintf(&key, "%T%v", node, node.Span())
	for _, name := range names {
		fmt.Fprintf(&key, "|%s=%s", name, typeIdentity(g.subst[name]))
	}
	return key.String(), true
}

// receiverOperation reports an operator, index or member: what it means depends
// on the operand's type. A name that nothing declares fails the definition.
func receiverOperation(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.BinaryExpression, *ast.UnaryExpression, *ast.IndexExpression, *ast.MemberAccessExpression:
		return true
	case *ast.FunctionCall:
		_, member := n.Callee.(*ast.MemberAccessExpression)
		return member
	case *ast.AssignmentExpression:
		if n.Operator != ast.AssignmentDeclare && n.Operator != ast.AssignmentAssign {
			return true
		}
		switch n.Left.(type) {
		case *ast.IndexExpression, *ast.MemberAccessExpression:
			return true
		}
		// `n += 2` can arrive as `n = n + 2` with a derived operation.
		operation, compound := n.Right.(*ast.BinaryExpression)
		return compound && operation.Span() == ast.ZeroSpan()
	}
	return false
}

func (g *gen) evaluationFailureOf(expr ast.Node) (string, bool) {
	if len(evaluationFailures) == 0 {
		return "", false
	}
	key, _ := g.evaluationKey(expr)
	message, failed := evaluationFailures[key]
	return message, failed
}

// withEvaluationFailures compiles a runtime-defined unit until every operation
// that cannot apply is noted.
func withEvaluationFailures(compile func() ([]byte, error)) ([]byte, error) {
	previous, previousArrays := evaluationFailures, openEmptyArrays
	evaluationFailures, openEmptyArrays = map[string]string{}, map[string]bool{}
	defer func() { evaluationFailures, openEmptyArrays = previous, previousArrays }()
	again := rememberCompilation()
	for attempt := 0; ; attempt++ {
		if attempt != 0 {
			failures, arrays := evaluationFailures, openEmptyArrays
			again() // what the last attempt left must not change this one
			evaluationFailures, openEmptyArrays = failures, arrays
		}
		body, err := compile()
		if errors.Is(err, errEvaluationFailuresNoted) {
			continue
		}
		var untyped *untypedArray
		if errors.As(err, &untyped) && !openEmptyArrays[untyped.key] {
			openEmptyArrays[untyped.key] = true
			continue
		}
		var failure *evaluationFailure
		if !errors.As(err, &failure) {
			return body, err
		}
		if _, known := evaluationFailures[failure.key]; known || failure.key == "" {
			return nil, err
		}
		evaluationFailures[failure.key] = failure.message
	}
}

// errEvaluationFailuresNoted asks withEvaluationFailures to compile again.
var errEvaluationFailuresNoted = errors.New("evaluation failures noted")

// compilingWithoutKernel is set while a unit is tried without the kernel, whose
// failures count only when it fails with the kernel too.
var compilingWithoutKernel bool

// evaluationFailureNotes lets a pass over functions go on past an operation
// that cannot apply, so that one compilation finds those of all functions.
type evaluationFailureNotes struct{ any bool }

// pass returns nil when the pass can go on. Once a failure is noted, another
// error can be its consequence: only the next compilation decides.
func (notes *evaluationFailureNotes) pass(err error) error {
	if err == nil || evaluationFailures == nil || compilingWithoutKernel {
		return err
	}
	var untyped *untypedArray
	if errors.As(err, &untyped) && openEmptyArrays != nil && !openEmptyArrays[untyped.key] {
		openEmptyArrays[untyped.key] = true
		notes.any = true
		return nil
	}
	var failure *evaluationFailure
	if errors.As(err, &failure) && failure.key != "" && evaluationFailures[failure.key] == "" {
		evaluationFailures[failure.key] = failure.message
		notes.any = true
		return nil
	}
	if notes.any {
		return errEvaluationFailuresNoted
	}
	return err
}

func (notes *evaluationFailureNotes) finish() error {
	if notes.any {
		return errEvaluationFailuresNoted
	}
	return nil
}

// kernelEvaluationFailure chooses the error of a unit that compiles neither
// without the kernel nor with it. An operation that needs the kernel's
// implementations fails without them, so only the second failure is noted.
func kernelEvaluationFailure(alone, loaded error) error {
	var failure *evaluationFailure
	if errors.As(loaded, &failure) || errors.As(loaded, new(*untypedArray)) || errors.Is(loaded, errEvaluationFailuresNoted) {
		return loaded
	}
	if errors.As(alone, &failure) {
		return errors.New(alone.Error())
	}
	return alone
}

// evaluationOperands are the operands that have a value, in evaluation order.
func (g *gen) evaluationOperands(expr ast.Node) []ast.Expression {
	var operands []ast.Expression
	add := func(operand ast.Expression) {
		if operand == nil || g.namesType(operand) {
			return
		}
		if _, err := g.inferType(operand); err == nil {
			operands = append(operands, operand)
		}
	}
	target := func(node ast.Node) {
		switch n := node.(type) {
		case *ast.IndexExpression:
			add(n.Object)
			add(n.Index)
		case *ast.MemberAccessExpression:
			add(n.Object)
		}
	}
	switch n := expr.(type) {
	case *ast.BinaryExpression:
		add(n.Left)
		add(n.Right)
	case *ast.UnaryExpression:
		add(n.Operand)
	case *ast.FunctionCall:
		target(n.Callee)
		for _, argument := range n.Arguments {
			add(argument)
		}
	case *ast.AssignmentExpression:
		target(n.Left)
		add(n.Right)
	default:
		target(n)
	}
	return operands
}

func (g *gen) scanEvaluationFailure(expr ast.Node) error {
	for _, operand := range g.evaluationOperands(expr) {
		if err := g.scanExpr(operand); err != nil {
			return err
		}
	}
	return nil
}

// missingTypeMember is the message for a member that a type does not have, used
// as `Type.name`, and for one that arrays do not have here.
func (g *gen) missingTypeMember(expr ast.Node) (string, bool) {
	if call, ok := expr.(*ast.FunctionCall); ok {
		expr = call.Callee
	}
	access, ok := expr.(*ast.MemberAccessExpression)
	if !ok {
		return "", false
	}
	member, ok := access.Member.(*ast.Identifier)
	if !ok {
		return "", false
	}
	name := member.Name
	if !g.namesType(access.Object) {
		if typ, err := g.inferType(access.Object); err == nil && typ.kind == kindArray {
			return ownImportAdvice("Array", name), true
		}
		return "", false
	}
	owner := access.Object.(*ast.Identifier).Name
	if g.declaresType(owner) {
		return fmt.Sprintf("%s has no method '%s'", owner, name), true
	}
	return ownImportAdvice(owner, name), true
}

// namesType reports a name that stands for a type and for no value.
func (g *gen) namesType(expr ast.Node) bool {
	id, ok := expr.(*ast.Identifier)
	if !ok || !knownTypeName(id.Name, g.structs, g.ifaces) || len(functionGroup(g.fns[id.Name], g.generics[id.Name])) != 0 {
		return false
	}
	bound, found := g.lookupBinding(id.Name)
	return !found || bound.typ.kind == kindDefinition
}

// declaresType reports a type of the code's own package.
func (g *gen) declaresType(name string) bool {
	if g.fn == nil || g.fn.home == nil || g.fn.home.ast == nil {
		return g.structs[name] != nil
	}
	for _, node := range g.fn.home.ast.Body {
		switch node.(type) {
		case *ast.StructDefinition, *ast.UnionDefinition, *ast.InterfaceDefinition, *ast.TypeAliasDefinition:
			if dynamicDeclarationKey(node) == "type:"+name {
				return true
			}
		}
	}
	return false
}

func (g *gen) emitEvaluationFailure(expr ast.Node, message string) (valType, error) {
	if strings.HasPrefix(message, "missing field ") {
		if text, found := g.missingTypeMember(expr); found {
			message = text
		}
	}
	for _, operand := range g.evaluationOperands(expr) {
		typ, err := g.emitExpr(operand)
		if err != nil {
			return valType{}, err
		}
		g.discard(typ)
	}
	g.a.ldcString(message)
	g.emitStringRaise()
	return valType{kind: kindNever}, nil
}
