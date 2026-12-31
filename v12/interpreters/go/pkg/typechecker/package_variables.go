package typechecker

import (
	"fmt"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Package variables are visible in the whole package, like functions and types
// (spec 5.1.4). The statements of a module that run at start-up are checked
// before its functions, methods and implementations, so those see every
// variable with its final type. While the statements are checked, later
// variables live in a scope of their own around the module's: a lambda may name
// them, a statement that would read them now may not.
type packageVariables struct {
	env          *Environment // the variables whose declaration is still to come
	declarations map[string]*ast.AssignmentExpression
	names        map[*ast.AssignmentExpression][]*ast.Identifier
	statements   []*ast.AssignmentExpression // in source order
	current      *ast.AssignmentExpression   // being checked
	uses         map[*ast.Identifier]bool    // identifiers that name a package-level declaration
}

// declarePackageVariables finds the statement that declares each variable: the
// first `:=` with its name, or else the first `=`, if nothing imported has it.
func declarePackageVariables(outer *Environment, module *ast.Module) *packageVariables {
	v := &packageVariables{env: outer.Extend(), declarations: map[string]*ast.AssignmentExpression{},
		names: map[*ast.AssignmentExpression][]*ast.Identifier{}}
	for _, operator := range []ast.AssignmentOperator{ast.AssignmentDeclare, ast.AssignmentAssign} {
		for _, stmt := range module.Body {
			decl, ok := stmt.(*ast.AssignmentExpression)
			if !ok || decl.Operator != operator {
				continue
			}
			for _, id := range ast.PatternNames(decl.Left) {
				if v.declarations[id.Name] != nil {
					continue
				}
				if _, bound := outer.Lookup(id.Name); bound && operator == ast.AssignmentAssign {
					continue
				}
				v.declarations[id.Name] = decl
				v.names[decl] = append(v.names[decl], id)
				v.env.Define(id.Name, UnknownType{})
			}
		}
	}
	for _, stmt := range module.Body {
		if decl, ok := stmt.(*ast.AssignmentExpression); ok && v.names[decl] != nil {
			v.statements = append(v.statements, decl)
		}
	}
	return v
}

// annotatedPackageVariable is the type of `name: Type := value`.
func (c *Checker) annotatedPackageVariable(env *Environment, decl *ast.AssignmentExpression) (Type, bool) {
	typed, ok := decl.Left.(*ast.TypedPattern)
	if !ok || typed.TypeAnnotation == nil {
		return nil, false
	}
	if _, ok := typed.Pattern.(*ast.Identifier); !ok {
		return nil, false
	}
	return c.resolveLocalTypeReference(env, typed.TypeAnnotation), true
}

// declaresPackageVariable reports the statement that declares a package
// variable. The type comes from that statement alone (spec 5.1.4): a literal
// has its default type and does not wait for an assignment, which may stand in
// any function of any file.
func (c *Checker) declaresPackageVariable(decl *ast.AssignmentExpression) bool {
	return c.packageVariables != nil && len(c.packageVariables.names[decl]) != 0
}

// openPackageVariable reports a declaration that leaves type arguments open:
// its uses, in any function of any file, do not settle them.
func (c *Checker) openPackageVariable(name *ast.Identifier) Diagnostic {
	return Diagnostic{
		Message: fmt.Sprintf("typechecker: cannot infer the type of package variable '%s' from its declaration; annotate it (%s: Type := ...) (spec 5.1.4)", name.Name, name.Name),
		Node:    name,
	}
}

func (v *packageVariables) publish(id *ast.Identifier, typ Type) {
	v.env.Define(id.Name, typ)
}

// begin ends the time in which decl's own names stand for a later variable.
func (v *packageVariables) begin(stmt ast.Statement) {
	v.current = nil
	if decl, ok := stmt.(*ast.AssignmentExpression); ok {
		v.current = decl
		for _, id := range v.names[decl] {
			delete(v.env.symbols, id.Name)
			delete(v.env.declaredTypes, id.Name)
		}
	}
}

// owns reports that name, seen from env, is a variable declared further down.
func (v *packageVariables) owns(env *Environment, name string) bool {
	return v.finds(env, name) == v.env
}

// finds returns the scope that name is bound in.
func (v *packageVariables) finds(env *Environment, name string) *Environment {
	for env != nil && !env.HasInCurrentScope(name) {
		env = env.parent
	}
	return env
}

// notePackageUse records what an identifier of a speculative check names.
func (c *Checker) notePackageUse(env *Environment, id *ast.Identifier) {
	v := c.packageVariables
	if v == nil || v.uses == nil {
		return
	}
	owner := v.finds(env, id.Name)
	v.uses[id] = owner == v.env || owner == c.global
}

// namesPackageVariable reports a name that a variable of this package has.
func (c *Checker) namesPackageVariable(id *ast.Identifier) bool {
	return c.packageVariables != nil && c.packageVariables.declarations[id.Name] != nil
}

// earlyPackageVariable reports a package-level statement that reads or writes a
// variable declared below it. Function, lambda and `spawn` bodies run later, or
// raise an error when they do not.
func (c *Checker) earlyPackageVariable(env *Environment, id *ast.Identifier) []Diagnostic {
	v := c.packageVariables
	if v == nil || len(c.returnTypeStack) != 0 {
		return nil
	}
	problem := ""
	switch declaration := v.declarations[id.Name]; {
	case v.owns(env, id.Name):
		problem = "before its declaration at " + c.declarationPlace(declaration, id)
	case declaration != nil && declaration == v.current && v.finds(env, id.Name) == c.moduleEnv:
		problem = "in its own declaration"
	default:
		return nil
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: package variable '%s' is used %s; package-level statements run in source order (spec 5.1.4)", id.Name, problem),
		Node:    id,
	}}
}

// declarationPlace is the line of a declaration, with its file if the use is
// in another one.
func (c *Checker) declarationPlace(declaration, use ast.Node) string {
	line := fmt.Sprintf("line %d", declaration.Span().Start.Line)
	if file := c.nodeOrigins[declaration]; file != "" && file != c.nodeOrigins[use] {
		return filepath.Base(file) + ", " + line
	}
	return line
}

func (c *Checker) earlyAssignment(env *Environment, assignment *ast.AssignmentExpression) []Diagnostic {
	if assignment.Operator == ast.AssignmentDeclare {
		return nil
	}
	var diags []Diagnostic
	for _, id := range ast.PatternNames(assignment.Left) {
		diags = append(diags, c.earlyPackageVariable(env, id)...)
	}
	return diags
}

// needTypesEarly reports that a package-level lambda may name a later
// variable, whose type has to be known by then.
func (v *packageVariables) needTypesEarly(module *ast.Module) bool {
	if len(v.statements) == 0 {
		return false
	}
	found := false
	for _, stmt := range module.Body {
		if packageDeclaration(stmt) {
			continue
		}
		ast.Walk(stmt, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.SpawnExpression:
				found = true
			}
			return !found
		})
	}
	return found
}

// packageDeclaration reports a statement that does nothing at start-up.
func packageDeclaration(stmt ast.Statement) bool {
	switch stmt.(type) {
	case *ast.FunctionDefinition, *ast.StructDefinition, *ast.InterfaceDefinition, *ast.UnionDefinition,
		*ast.TypeAliasDefinition, *ast.ImplementationDefinition, *ast.MethodsDefinition, *ast.ExternFunctionBody,
		*ast.PreludeStatement, *ast.DeriveRuleDefinition:
		return true
	}
	return false
}

// inferPackageVariable checks a declaration speculatively and publishes the
// types of its variables. It reports whether one of them changed.
func (c *Checker) inferPackageVariable(env *Environment, decl *ast.AssignmentExpression) bool {
	v := c.packageVariables
	previous := map[string]Type{}
	for _, id := range v.names[decl] {
		previous[id.Name], _ = v.env.Lookup(id.Name)
	}
	scope := env.Extend()
	v.begin(decl) // A lambda that calls itself names the variable being declared.
	c.checkStatement(scope, decl)
	changed := false
	for _, id := range v.names[decl] {
		typ, found := scope.symbols[id.Name]
		if !found {
			typ = UnknownType{}
		}
		typ = settleInferredReturn(typ)
		changed = changed || !sameInferredReturn(previous[id.Name], typ)
		v.publish(id, typ)
	}
	return changed
}

// inferenceNode is a package variable's declaration or a function whose return
// type is omitted: their types may depend on each other.
type inferenceNode = ast.Node

// packageInferenceUnits orders variables and functions so that each comes
// after those its type depends on. Names decide, so a unit may hold members
// that only share a name; packageVariableCycles tells them apart afterwards.
func packageInferenceUnits(v *packageVariables, candidates []*ast.FunctionDefinition) [][]inferenceNode {
	byName := map[string][]inferenceNode{}
	var nodes []inferenceNode
	for _, decl := range v.statements {
		nodes = append(nodes, decl)
		for _, id := range v.names[decl] {
			byName[id.Name] = append(byName[id.Name], decl)
		}
	}
	for _, def := range candidates {
		nodes = append(nodes, def)
		byName[def.ID.Name] = append(byName[def.ID.Name], def)
	}
	edges := map[inferenceNode][]inferenceNode{}
	for _, node := range nodes {
		seen := map[inferenceNode]bool{}
		for name := range referencedNames(inferenceBody(node)) {
			for _, target := range byName[name] {
				if !seen[target] {
					seen[target] = true
					edges[node] = append(edges[node], target)
				}
			}
		}
	}
	return stronglyConnected(nodes, edges)
}

// inferenceBody is the code that a node's type comes from; none for a variable
// with an annotation.
func inferenceBody(node inferenceNode) ast.Node {
	switch node := node.(type) {
	case *ast.FunctionDefinition:
		return node.Body
	case *ast.AssignmentExpression:
		if typed, ok := node.Left.(*ast.TypedPattern); !ok || typed.TypeAnnotation == nil {
			return node.Right
		}
	}
	return nil
}

// packageVariableCycles reports the variables whose type depends on itself,
// through other variables or functions whose return type is omitted.
func (c *Checker) packageVariableCycles(units [][]inferenceNode) []Diagnostic {
	v := c.packageVariables
	var diags []Diagnostic
	for _, unit := range units {
		byName := map[string][]inferenceNode{}
		members, variables := map[inferenceNode]bool{}, false
		for _, node := range unit {
			members[node] = true
			switch node := node.(type) {
			case *ast.AssignmentExpression:
				variables = true
				for _, id := range v.names[node] {
					byName[id.Name] = append(byName[id.Name], node)
				}
			case *ast.FunctionDefinition:
				if c.methodOwners[node] == nil {
					byName[node.ID.Name] = append(byName[node.ID.Name], node)
				}
			}
		}
		if !variables {
			continue
		}
		edges := map[inferenceNode][]inferenceNode{}
		for _, node := range unit {
			ast.Walk(inferenceBody(node), func(inner ast.Node) bool {
				switch inner := inner.(type) {
				case *ast.Identifier:
					if v.uses[inner] {
						edges[node] = append(edges[node], byName[inner.Name]...)
					}
				case *ast.FunctionCall:
					if callee := c.callableSelections[inner]; callee != nil && members[callee] {
						edges[node] = append(edges[node], callee)
					}
				}
				return true
			})
		}
		for _, cycle := range stronglyConnected(unit, edges) {
			if diag := v.cycleDiagnostic(cycle); diag != nil && (len(cycle) > 1 || containsNode(edges[cycle[0]], cycle[0])) {
				diags = append(diags, *diag)
			}
		}
	}
	return diags
}

func containsNode(nodes []inferenceNode, want inferenceNode) bool {
	for _, node := range nodes {
		if node == want {
			return true
		}
	}
	return false
}

func (v *packageVariables) cycleDiagnostic(cycle []inferenceNode) *Diagnostic {
	var variable *ast.Identifier
	var others []string
	for _, node := range cycle {
		switch node := node.(type) {
		case *ast.AssignmentExpression:
			for _, id := range v.names[node] {
				if variable == nil {
					variable = id
				} else {
					others = append(others, "'"+id.Name+"'")
				}
			}
		case *ast.FunctionDefinition:
			others = append(others, "'"+node.ID.Name+"'")
		}
	}
	if variable == nil {
		return nil
	}
	through := ""
	if len(others) != 0 {
		through = " through " + strings.Join(others, ", ")
	}
	return &Diagnostic{
		Message: fmt.Sprintf("typechecker: the type of package variable '%s' depends on itself%s; annotate it (%s: Type := ...) (spec 5.1.4)", variable.Name, through, variable.Name),
		Node:    variable,
	}
}
