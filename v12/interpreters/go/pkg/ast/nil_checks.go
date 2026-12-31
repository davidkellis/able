package ast

import "slices"

// What the conditions around a read of a variable established about nil
// (spec 8.1.1), in Identifier.NilCheck.
const (
	NilUnchecked = iota
	// NilExcluded: a condition checked the variable, and no assignment since.
	NilExcluded
	// NilCheckShared: checked, but a lambda, task or generator assigns it.
	NilCheckShared
)

// MarkNilChecks sets Identifier.NilCheck on the reads of local variables and
// parameters that a condition guarantees not to be nil. It depends on syntax
// and scopes only, so the checker and the compiler of code loaded at run time
// agree. Running it again gives the same marks.
func MarkNilChecks(module *Module) {
	if module == nil {
		return
	}
	outer := map[string]*nilVariable{}
	foreign := &nilVariable{foreign: true}
	for _, stmt := range module.Body {
		if n, ok := stmt.(*AssignmentExpression); ok {
			patternNames(n.Left, func(id *Identifier) { outer[id.Name] = foreign })
		}
	}
	for _, imported := range module.Imports {
		importedNames(imported.Alias, imported.Selectors, func(name string) { outer[name] = foreign })
	}
	mark := func(root Node) {
		if !checksForNil(root) {
			return
		}
		names := &nilNames{
			scopes: []map[string]*nilVariable{outer}, variables: map[*Identifier]*nilVariable{},
			spans: map[Node]nilSpan{}, statements: map[Node]bool{},
		}
		names.scopes = append(names.scopes, map[string]*nilVariable{})
		names.visit(root)
		(&nilFlow{nilNames: names}).visit(root, nilFacts{})
	}
	functions := func(definitions []*FunctionDefinition) {
		for _, fn := range definitions {
			if fn != nil {
				mark(fn)
			}
		}
	}
	for _, stmt := range module.Body {
		switch n := stmt.(type) {
		case *ImplementationDefinition:
			functions(n.Definitions)
		case *MethodsDefinition:
			functions(n.Definitions)
		case *DeriveRuleDefinition:
			functions(n.Definitions)
		case *InterfaceDefinition:
			for _, signature := range n.Signatures {
				if signature != nil && signature.DefaultImpl != nil {
					mark(&FunctionDefinition{Params: signature.Params, Body: signature.DefaultImpl})
				}
			}
		case *AssignmentExpression:
			if n.Right != nil {
				mark(n.Right)
			}
		case Node:
			mark(n)
		}
	}
}

// checksForNil finds a condition that names a variable, which most functions
// lack; the analysis below then has nothing to do.
func checksForNil(root Node) bool {
	found := false
	Walk(root, func(node Node) bool {
		if found {
			return false
		}
		switch n := node.(type) {
		case *IfExpression:
			found = namesVariable(n.IfCondition)
		case *ElseIfClause:
			found = namesVariable(n.Condition)
		case *WhileLoop:
			found = namesVariable(n.Condition)
		case *MatchClause:
			found = namesVariable(n.Guard)
		case *BinaryExpression:
			found = (n.Operator == "&&" || n.Operator == "||") && namesVariable(n)
		}
		return !found
	})
	return found
}

func namesVariable(condition Expression) bool {
	switch n := condition.(type) {
	case *Identifier:
		return true
	case *UnaryExpression:
		return n.Operator == UnaryOperatorNot && namesVariable(n.Operand)
	case *AssignmentExpression:
		return true
	case *BinaryExpression:
		if n.Operator == "&&" || n.Operator == "||" {
			return namesVariable(n.Left) || namesVariable(n.Right)
		}
		return comparedWithNil(n) != nil
	}
	return false
}

// comparedWithNil is the variable of `x == nil`, `nil != x` and the like.
func comparedWithNil(n *BinaryExpression) *Identifier {
	if n.Operator != "==" && n.Operator != "!=" {
		return nil
	}
	left, right := n.Left, n.Right
	if _, ok := left.(*NilLiteral); ok {
		left, right = right, left
	}
	if _, ok := right.(*NilLiteral); !ok {
		return nil
	}
	id, _ := left.(*Identifier)
	return id
}

func patternNames(pattern Node, visit func(*Identifier)) {
	switch p := pattern.(type) {
	case *Identifier:
		if p != nil && p.Name != "_" {
			visit(p)
		}
	case *TypedPattern:
		patternNames(p.Pattern, visit)
	case *ArrayPattern:
		for _, element := range p.Elements {
			patternNames(element, visit)
		}
		if p.RestPattern != nil {
			patternNames(p.RestPattern, visit)
		}
	case *StructPattern:
		for _, field := range p.Fields {
			if field == nil {
				continue
			}
			patternNames(field.Pattern, visit)
			if field.Binding != nil {
				visit(field.Binding)
			}
		}
	}
}

func importedNames(alias *Identifier, selectors []*ImportSelector, visit func(string)) {
	if alias != nil {
		visit(alias.Name)
	}
	for _, selector := range selectors {
		if selector == nil {
			continue
		}
		if selector.Alias != nil {
			visit(selector.Alias.Name)
		} else if selector.Name != nil {
			visit(selector.Name.Name)
		}
	}
}

// eachChild visits the direct children of a node in source order.
func eachChild(node Node, visit func(Node)) {
	Walk(node, func(child Node) bool {
		if child == node {
			return true
		}
		visit(child)
		return false
	})
}

type nilVariable struct {
	declared int
	assigned []int // moments of the assignments after the declaration
	function int
	shared   bool // assigned by a function other than the declaring one
	foreign  bool // a package variable or an imported name
}

func (v *nilVariable) assignedIn(span nilSpan) bool {
	return slices.ContainsFunc(v.assigned, func(at int) bool { return at > span.start && at <= span.end })
}

// nilSpan is what happens between two moments; each declaration and assignment
// is one moment.
type nilSpan struct{ start, end int }

// nilNames resolves the variables of a function and records where they are
// assigned.
type nilNames struct {
	scopes      []map[string]*nilVariable
	variables   map[*Identifier]*nilVariable
	spans       map[Node]nilSpan // loops, closures and other parts that may be left or run again
	statements  map[Node]bool    // statements with a placeholder lambda
	statement   Node
	now         int
	function    int
	lastCreated int
}

func (r *nilNames) scoped(body func()) {
	r.scopes = append(r.scopes, map[string]*nilVariable{})
	body()
	r.scopes = r.scopes[:len(r.scopes)-1]
}

func (r *nilNames) span(node Node, body func()) {
	start := r.now
	body()
	r.spans[node] = nilSpan{start, r.now}
}

func (r *nilNames) lookup(name string) *nilVariable {
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if v := r.scopes[i][name]; v != nil {
			return v
		}
	}
	return nil
}

func (r *nilNames) declare(id *Identifier) {
	r.now++
	v := &nilVariable{declared: r.now, function: r.function}
	r.scopes[len(r.scopes)-1][id.Name] = v
	r.variables[id] = v
}

func (r *nilNames) assign(id *Identifier, v *nilVariable) {
	r.now++
	v.assigned = append(v.assigned, r.now)
	v.shared = v.shared || v.function != r.function
	r.variables[id] = v
}

func (r *nilNames) hide(name string) {
	r.scopes[len(r.scopes)-1][name] = &nilVariable{foreign: true}
}

func (r *nilNames) closure(node Node, params []*FunctionParameter, body func()) {
	outer, statement := r.function, r.statement
	r.lastCreated++
	r.function = r.lastCreated
	r.span(node, func() {
		r.scoped(func() {
			for _, param := range params {
				if param != nil {
					patternNames(param.Name, r.declare)
				}
			}
			body()
		})
	})
	r.function, r.statement = outer, statement
}

func (r *nilNames) block(body []Statement) {
	statement := r.statement
	for _, stmt := range body {
		if fn, ok := stmt.(*FunctionDefinition); ok && fn.ID != nil {
			r.declare(fn.ID)
		}
	}
	for _, stmt := range body {
		r.statement = stmt
		start := r.now
		r.visit(stmt)
		if _, known := r.spans[stmt]; !known && r.statements[stmt] {
			r.spans[stmt] = nilSpan{start, r.now}
		}
	}
	r.statement = statement
}

func (r *nilNames) optional(node Expression) {
	if node != nil {
		r.visit(node)
	}
}

func (r *nilNames) visitBlock(block *BlockExpression) {
	if block != nil {
		r.visit(block)
	}
}

func (r *nilNames) visit(node Node) {
	switch n := node.(type) {
	case nil:
	case *Identifier:
		r.variables[n] = r.lookup(n.Name)
	case *PlaceholderExpression:
		r.statements[r.statement] = true
	case *MemberAccessExpression:
		r.optional(n.Object)
	case *BlockExpression:
		r.span(n, func() { r.scoped(func() { r.block(n.Body) }) })
	case *FunctionDefinition:
		r.closure(n, n.Params, func() { r.visitBlock(n.Body) })
	case *LambdaExpression:
		r.closure(n, n.Params, func() { r.optional(n.Body) })
	case *SpawnExpression:
		r.closure(n, nil, func() { r.optional(n.Expression) })
	case *IteratorLiteral:
		r.closure(n, nil, func() {
			if n.Binding != nil {
				r.declare(n.Binding)
			}
			r.block(n.Body)
		})
	case *IfExpression:
		r.scoped(func() { r.optional(n.IfCondition); r.visitBlock(n.IfBody) })
		for _, clause := range n.ElseIfClauses {
			if clause != nil {
				r.scoped(func() { r.optional(clause.Condition); r.visitBlock(clause.Body) })
			}
		}
		r.visitBlock(n.ElseBody)
	case *WhileLoop:
		r.span(n, func() { r.scoped(func() { r.optional(n.Condition); r.visitBlock(n.Body) }) })
	case *ForLoop:
		r.optional(n.Iterable)
		r.span(n, func() { r.scoped(func() { patternNames(n.Pattern, r.declare); r.visitBlock(n.Body) }) })
	case *LoopExpression:
		r.span(n, func() { r.visitBlock(n.Body) })
	case *BreakpointExpression:
		r.visitBlock(n.Body)
	case *MatchExpression:
		r.optional(n.Subject)
		r.clauses(n.Clauses)
	case *RescueExpression:
		r.span(n, func() { r.optional(n.MonitoredExpression) })
		r.clauses(n.Clauses)
	case *EnsureExpression:
		r.span(n, func() { r.optional(n.TryExpression) })
		r.visitBlock(n.EnsureBlock)
	case *OrElseExpression:
		r.optional(n.Expression)
		r.scoped(func() {
			if n.ErrorBinding != nil {
				r.declare(n.ErrorBinding)
			}
			r.visitBlock(n.Handler)
		})
	case *AssignmentExpression:
		r.optional(n.Right)
		r.assignment(n)
	case *ImportStatement:
		r.imported(n.PackagePath, n.Alias, n.Selectors)
	case *DynImportStatement:
		r.imported(n.PackagePath, n.Alias, n.Selectors)
	default:
		eachChild(node, r.visit)
	}
}

func (r *nilNames) clauses(clauses []*MatchClause) {
	for _, clause := range clauses {
		if clause != nil {
			r.scoped(func() {
				patternNames(clause.Pattern, r.declare)
				r.optional(clause.Guard)
				r.optional(clause.Body)
			})
		}
	}
}

func (r *nilNames) imported(path []*Identifier, alias *Identifier, selectors []*ImportSelector) {
	importedNames(alias, selectors, r.hide)
	if alias == nil && len(selectors) == 0 && len(path) != 0 {
		r.hide(path[len(path)-1].Name)
	}
}

func (r *nilNames) assignment(n *AssignmentExpression) {
	switch left := n.Left.(type) {
	case *Identifier, *TypedPattern, *ArrayPattern, *StructPattern:
		patternNames(left, func(id *Identifier) {
			v := r.lookup(id.Name)
			if n.Operator == AssignmentDeclare {
				v = r.scopes[len(r.scopes)-1][id.Name]
			}
			switch {
			case v == nil:
				r.declare(id)
			case !v.foreign:
				r.assign(id, v)
			}
		})
	case nil:
	default:
		r.visit(left)
	}
}
