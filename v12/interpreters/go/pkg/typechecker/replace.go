package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// Replacement tells the compiler what a `replace` statement names (§17.4).
// Either Function or Implementation is set. With is the function that takes
// over, nil for a lambda; WithImplementation the named implementation.
type Replacement struct {
	Statement          *ast.ReplaceStatement
	Function           *ast.FunctionDefinition
	With               *ast.FunctionDefinition
	Implementation     *ast.ImplementationDefinition
	WithImplementation *ast.ImplementationDefinition
	Generic            bool // Function has type parameters
	// Files maps each of these nodes to its source file.
	Files map[ast.Node]string
}

// kernelDefines reports whether the kernel package declares the node.
func (pc *ProgramChecker) kernelDefines(node ast.Node) bool {
	kernel := pc.exports[kernelPackageName]
	return kernel != nil && kernel.origins[node] != ""
}

// locateReplacements notes the files of what the statements name.
func locateReplacements(program *driver.Program, replacements []Replacement) {
	for i := range replacements {
		fact := &replacements[i]
		fact.Files = map[ast.Node]string{}
		nodes := []ast.Node{fact.Statement}
		if fact.Function != nil {
			nodes = append(nodes, fact.Function)
		}
		if fact.With != nil {
			nodes = append(nodes, fact.With)
		}
		if fact.Implementation != nil {
			nodes = append(nodes, fact.Implementation, fact.WithImplementation)
		}
		for _, node := range nodes {
			for _, mod := range program.Modules {
				if mod != nil && mod.NodeOrigins[node] != "" {
					fact.Files[node] = mod.NodeOrigins[node]
					break
				}
			}
		}
	}
}

// IsTestFile reports whether the file is a test module (§17.1).
func IsTestFile(path string) bool {
	return strings.HasSuffix(path, ".test.able") || strings.HasSuffix(path, ".spec.able")
}

func (c *Checker) checkReplaceStatement(env *Environment, stmt *ast.ReplaceStatement) []Diagnostic {
	fail := func(node ast.Node, format string, args ...any) []Diagnostic {
		return []Diagnostic{{Message: "typechecker: " + fmt.Sprintf(format, args...), Node: node}}
	}
	if !IsTestFile(c.nodeOrigins[stmt]) {
		return fail(stmt, "`replace` is only for test modules (files that end in .test.able or .spec.able)")
	}
	if env == c.moduleEnv || env == c.global {
		return fail(stmt, "`replace` holds until the end of its block, so it cannot stand at the top level of a file")
	}
	if stmt.InterfaceName != nil {
		return c.checkImplementationReplacement(env, stmt, fail)
	}
	return c.checkFunctionReplacement(env, stmt, fail)
}

type replacementFailure func(node ast.Node, format string, args ...any) []Diagnostic

func (c *Checker) checkFunctionReplacement(env *Environment, stmt *ast.ReplaceStatement, fail replacementFailure) []Diagnostic {
	name := referenceText(stmt.Function)
	diags, typ := c.checkExpression(env, stmt.Function)
	if len(diags) != 0 {
		return diags
	}
	targets := declaredFunctions(typ)
	if len(targets) == 0 {
		if _, callable := typ.(FunctionType); callable {
			return fail(stmt.Function, "%s", c.unreplaceable(env, stmt.Function))
		}
		return fail(stmt.Function, "%s is not a function that `replace` can replace", name)
	}
	if slices.ContainsFunc(targets, func(fn FunctionType) bool { return c.kernelDefines != nil && c.kernelDefines(fn.Definition) }) {
		return fail(stmt.Function, "%s is provided by the compiler and cannot be replaced", name)
	}
	if lambda, ok := stmt.Replacement.(*ast.LambdaExpression); ok {
		return c.checkLambdaReplacement(env, stmt, name, targets, lambda, fail)
	}
	with := referenceText(stmt.Replacement)
	diags, typ = c.checkExpression(env, stmt.Replacement)
	if len(diags) != 0 {
		return diags
	}
	candidates := declaredFunctions(typ)
	if len(candidates) == 0 {
		return fail(stmt.Replacement, "the replacement of a function is a lambda or the name of a function; %s is neither", with)
	}
	type pair struct{ target, with FunctionType }
	var pairs []pair
	for _, target := range targets {
		for _, candidate := range candidates {
			if c.replacesFunction(target, candidate) {
				pairs = append(pairs, pair{target, candidate})
			}
		}
	}
	switch {
	case len(pairs) == 1:
		if pairs[0].target.Definition == pairs[0].with.Definition {
			return fail(stmt.Replacement, "%s cannot replace itself", name)
		}
		c.noteReplacement(Replacement{Statement: stmt, Function: pairs[0].target.Definition, With: pairs[0].with.Definition, Generic: len(pairs[0].target.TypeParams) != 0})
		return nil
	case len(pairs) > 1:
		return fail(stmt.Replacement, "%s fits %d overloads of %s; write a lambda with parameter types to choose one", with, len(pairs), name)
	case len(targets) == 1 && len(candidates) == 1:
		return fail(stmt.Replacement, "%s has type %s; the replacement of %s needs %s", with, functionLabel(candidates[0]), name, functionLabel(targets[0]))
	}
	return fail(stmt.Replacement, "%s has the parameters and result of no overload of %s", with, name)
}

func (c *Checker) checkLambdaReplacement(env *Environment, stmt *ast.ReplaceStatement, name string, targets []FunctionType, lambda *ast.LambdaExpression, fail replacementFailure) []Diagnostic {
	if len(targets) > 1 {
		targets = slices.DeleteFunc(slices.Clone(targets), func(fn FunctionType) bool { return !c.lambdaChooses(lambda, fn) })
		if len(targets) == 0 {
			return fail(lambda, "the lambda has the parameters of no overload of %s", name)
		}
		if len(targets) > 1 {
			return fail(lambda, "%s is overloaded; give the lambda's parameters types to choose one", name)
		}
	}
	target := targets[0]
	if len(target.TypeParams) != 0 {
		return fail(lambda, "%s is generic: %s; its replacement is a function declared with the same signature", name, functionLabel(target))
	}
	expected := FunctionType{Params: target.Params, Return: target.Return}
	diags, typ := c.checkExpressionWithExpectedType(env, lambda, expected)
	if len(diags) != 0 {
		return diags
	}
	if !c.typeAssignableInExpectedContext(typ, expected) {
		return fail(lambda, "the replacement of %s has type %s, expected %s", name, typeName(typ), typeName(expected))
	}
	c.noteReplacement(Replacement{Statement: stmt, Function: target.Definition})
	return nil
}

// lambdaChooses reports whether the lambda has as many parameters as fn and
// gives none of them another type.
func (c *Checker) lambdaChooses(lambda *ast.LambdaExpression, fn FunctionType) bool {
	if len(lambda.Params) != len(fn.Params) {
		return false
	}
	for i, param := range lambda.Params {
		if param.ParamType != nil && !typesEquivalent(c.resolveTypeReference(param.ParamType), fn.Params[i], false) {
			return false
		}
	}
	return true
}

// replacesFunction reports whether with can stand for target: the same type,
// or for a generic function the same signature with parameters of any name.
func (c *Checker) replacesFunction(target, with FunctionType) bool {
	if len(target.Params) != len(with.Params) || len(target.TypeParams) != len(with.TypeParams) {
		return false
	}
	if len(target.TypeParams) == 0 {
		for i, param := range target.Params {
			if !typesEquivalent(param, with.Params[i], false) {
				return false
			}
		}
		return typesEquivalent(target.Return, with.Return, false) || isVoidType(target.Return) || c.typeAssignableInExpectedContext(with.Return, target.Return)
	}
	names := map[string]Type{}
	match := func(from, to Type) bool { return renamesType(from, to, names) }
	for i, param := range with.Params {
		if !match(param, target.Params[i]) {
			return false
		}
	}
	if !match(with.Return, target.Return) {
		return false
	}
	return sameParameterBounds(target, with, names)
}

// renamesType reports whether from is to with other names for its type
// parameters, and completes names with them.
func renamesType(from, to Type, names map[string]Type) bool {
	found := map[string]Type{}
	if ok, _ := matchTypeArgument(to, from, found); !ok {
		return false
	}
	for name, typ := range found {
		if known, ok := names[name]; ok && !typesEquivalent(known, typ, false) {
			return false
		}
		names[name] = typ
	}
	return typesEquivalent(substituteType(from, names), to, false)
}

func sameParameterBounds(target, with FunctionType, names map[string]Type) bool {
	bounds := func(fn FunctionType, rename map[string]Type) []string {
		var all []string
		for _, obligation := range fn.Obligations {
			subject := obligation.Subject
			if subject == nil {
				subject = TypeParameterType{ParameterName: obligation.TypeParam}
			}
			all = append(all, typeName(substituteType(subject, rename))+": "+typeName(substituteType(obligation.Constraint, rename)))
		}
		return uniqueSortedStrings(all)
	}
	return slices.Equal(bounds(target, nil), bounds(with, names))
}

func functionLabel(fn FunctionType) string {
	label := typeName(FunctionType{Params: fn.Params, Return: fn.Return})
	var names []string
	for _, param := range fn.TypeParams {
		name := param.Name
		for i, bound := range param.Constraints {
			name += []string{": ", " + "}[min(i, 1)] + typeName(bound)
		}
		names = append(names, name)
	}
	if len(names) != 0 {
		label = "<" + strings.Join(names, ", ") + ">" + label
	}
	return label
}

// declaredFunctions lists the functions with source that typ stands for.
func declaredFunctions(typ Type) []FunctionType {
	var functions []FunctionType
	switch fn := typ.(type) {
	case FunctionType:
		functions = []FunctionType{fn}
	case FunctionOverloadType:
		functions = fn.Overloads
	}
	functions = slices.Clone(functions)
	for i := range functions {
		if functions[i].Definition == nil {
			functions[i].Definition = functions[i].external
		}
		if functions[i].Definition == nil {
			return nil
		}
	}
	return functions
}

// unreplaceable says what supplies a function without source: a variable, an
// interface, or the compiler.
func (c *Checker) unreplaceable(env *Environment, function ast.Expression) string {
	name := referenceText(function)
	switch n := function.(type) {
	case *ast.Identifier:
		builtins := NewEnvironment(nil)
		registerBuiltins(builtins)
		if _, builtin := builtins.Lookup(n.Name); !builtin {
			return name + " is a variable; `replace` takes a declared function"
		}
	case *ast.MemberAccessExpression:
		if owner, ok := n.Object.(*ast.Identifier); ok {
			if typ, _ := env.Lookup(owner.Name); typ != nil {
				if _, _, declares := interfaceFromType(typ); declares {
					return fmt.Sprintf("%s belongs to an interface; replace an implementation of it: `replace impl %s for ... with ...`", name, owner.Name)
				}
			}
		}
	}
	return name + " is provided by the compiler and cannot be replaced"
}

func (c *Checker) checkImplementationReplacement(env *Environment, stmt *ast.ReplaceStatement, fail replacementFailure) []Diagnostic {
	interfaceName := stmt.InterfaceName.Name
	resolved := c.resolveConstraintInterfaceType(c.resolveTypeReferenceWithOptions(ast.NewSimpleTypeExpression(stmt.InterfaceName), true))
	if resolved.err != "" {
		return fail(stmt.InterfaceName, "%s is not an interface", interfaceName)
	}
	var args []Type
	for _, arg := range stmt.InterfaceArgs {
		args = append(args, c.resolveTypeReference(arg))
	}
	subject := c.resolveTypeReference(stmt.Target)
	if subject == nil || isUnknownType(subject) {
		return nil // reported as an unknown type
	}
	label := formatInterfaceApplication(resolved.iface, args) + " for " + typeName(subject)
	matches, detail := c.collectImplementationMatches(subject, resolved.iface, args)
	matches = slices.DeleteFunc(matches, func(match implementationMatch) bool { return match.spec.ImplName != "" })
	if len(matches) == 0 {
		if detail != "" {
			detail = ": " + detail
		}
		return fail(stmt.Target, "no unnamed implementation of %s is visible here%s", label, detail)
	}
	chosen, _ := mostSpecificImplementationMatch(matches)
	if chosen == nil {
		return fail(stmt.Target, "more than one implementation of %s fits", label)
	}
	definition := chosen.spec.Definition
	// The compiler supplies Clone of a primitive type also where a library
	// file writes the implementation (String, nil).
	primitive := isPrimitiveOperand(subject) || isNilType(subject)
	if definition == nil || chosen.spec.IsBuiltin || chosen.spec.Package == kernelPackageName || primitive && resolved.iface.InterfaceName == "Clone" {
		return fail(stmt.Target, "the implementation of %s is provided by the language and cannot be replaced", label)
	}
	with := referenceText(stmt.Replacement)
	named := lookupUsingImplementation(env, with)
	if _, lambda := stmt.Replacement.(*ast.LambdaExpression); lambda || named == nil || named.Definition == nil {
		return fail(stmt.Replacement, "the replacement of an implementation is the name of a named implementation (`X = impl %s { ... }`)", label)
	}
	bindings, _, covers := c.matchImplementationTarget(subject, named.Target, named.TypeParams)
	if named.InterfaceName != resolved.iface.InterfaceName || !covers || !interfaceArgsCompatible(substituteTypes(named.InterfaceArgs, bindings), chosen.actualArgs) {
		return fail(stmt.Replacement, "%s implements %s for %s, not %s", with, formatInterfaceApplication(named.Interface, named.InterfaceArgs), typeName(named.Target), label)
	}
	if len(named.Obligations) != 0 {
		obligations := substituteObligations(populateObligationSubjects(named.Obligations, subject), bindings)
		if ok, detail, _ := c.obligationSetSatisfied(obligations); !ok {
			return fail(stmt.Replacement, "%s does not cover %s: %s", with, typeName(subject), detail)
		}
	}
	c.noteReplacement(Replacement{Statement: stmt, Implementation: definition, WithImplementation: named.Definition})
	return nil
}

// referenceText writes the name in a `replace` statement as in the source.
func referenceText(expr ast.Expression) string {
	switch n := expr.(type) {
	case *ast.Identifier:
		return n.Name
	case *ast.MemberAccessExpression:
		if member, ok := n.Member.(*ast.Identifier); ok {
			return referenceText(n.Object) + "." + member.Name
		}
	}
	return "this"
}

// ReplacedText is what the statement replaces, as it is written.
func ReplacedText(stmt *ast.ReplaceStatement) string {
	if stmt.InterfaceName == nil {
		return referenceText(stmt.Function)
	}
	text := "impl " + stmt.InterfaceName.Name
	for _, arg := range stmt.InterfaceArgs {
		text += " " + ast.TypeLabel(arg)
	}
	return text + " for " + ast.TypeLabel(stmt.Target)
}

func (c *Checker) noteReplacement(fact Replacement) {
	for _, known := range c.replacements {
		if known.Statement == fact.Statement {
			return // a body that is checked again
		}
	}
	c.replacements = append(c.replacements, fact)
}
