package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Environment represents a lexical scope used during typechecking.
type Environment struct {
	parent         *Environment
	symbols        map[string]Type
	localLambdas   map[string]*localLambdaBinding
	placeholders   map[string]ast.Expression // `f := (@ + 1)`
	declaredTypes  map[string]Type
	typeNamespaces map[string]bool
	// typeBindings are the names in typeNamespaces that a binding gave a type
	// (`HashMap := KernelHashMap`) rather than a declaration or an import.
	typeBindings map[string]bool
	// literalInits holds unannotated bindings declared from an unsuffixed
	// numeric literal whose type is not yet constrained (spec 6.1.1).
	literalInits map[string]literalInit
	// nilDeclarations holds the names declared by `name := nil`.
	nilDeclarations map[string]openSource
	// declaring, in the outermost environment, lists packages not imported here
	// that declare a public name, for messages.
	declaring func(name string) []string
	// wildcards are the packages whose wildcard imports in this block bound a
	// name; ambiguousImports are names that several bring, so none binds them.
	wildcards        map[string]string
	ambiguousImports map[string][]string
}

type localLambdaBinding struct {
	expression     *ast.LambdaExpression
	declarationEnv *Environment
	signature      *FunctionType
	constraintNode ast.Node
	breakTargets   []*breakTarget // around the declaration
}

// NewEnvironment creates a new environment with an optional parent.
func NewEnvironment(parent *Environment) *Environment {
	return &Environment{
		parent:         parent,
		symbols:        make(map[string]Type),
		localLambdas:   make(map[string]*localLambdaBinding),
		typeNamespaces: make(map[string]bool),
	}
}

// Define binds a name to a type in the current scope.
func (e *Environment) Define(name string, typ Type) {
	e.symbols[name] = typ
	delete(e.declaredTypes, name)
	delete(e.typeNamespaces, name)
}

func (e *Environment) DefineType(name string, typ Type) {
	e.Define(name, typ)
	e.typeNamespaces[name] = true
}

func (e *Environment) isTypeNamespace(name string) bool {
	for scope := e; scope != nil; scope = scope.parent {
		if _, found := scope.symbols[name]; found {
			return scope.typeNamespaces[name]
		}
	}
	return false
}

// ForEach walks all bindings in lexical order (outer scopes first).
func (e *Environment) ForEach(fn func(string, Type)) {
	if e == nil || fn == nil {
		return
	}
	if e.parent != nil {
		e.parent.ForEach(fn)
	}
	for name, typ := range e.symbols {
		fn(name, typ)
	}
}

// hideDeclared removes the local bindings of names while their value is checked:
// the value of `name := f(name)` reads the name of an outer scope, or none.
func (e *Environment) hideDeclared(names map[string]struct{}) {
	for name := range names {
		delete(e.symbols, name)
	}
}

// Lookup searches for a name in the current scope chain.
func (e *Environment) Lookup(name string) (Type, bool) {
	if typ, ok := e.symbols[name]; ok {
		return typ, true
	}
	if e.parent != nil {
		return e.parent.Lookup(name)
	}
	return nil, false
}

func (e *Environment) defineLocalLambda(name string, expression *ast.LambdaExpression, targets []*breakTarget) {
	if e == nil || name == "" || expression == nil {
		return
	}
	if len(expression.GenericParams) != 0 {
		delete(e.localLambdas, name) // Each use instantiates it, none constrains it.
		return
	}
	e.localLambdas[name] = &localLambdaBinding{
		expression:     expression,
		declarationEnv: e,
		breakTargets:   slices.Clone(targets),
	}
}

func (e *Environment) lookupLocalLambda(name string) (*localLambdaBinding, bool) {
	if e == nil || name == "" {
		return nil, false
	}
	if _, shadowsParent := e.symbols[name]; shadowsParent {
		binding, ok := e.localLambdas[name]
		return binding, ok
	}
	if e.parent != nil {
		return e.parent.lookupLocalLambda(name)
	}
	return nil, false
}

// lookupPlaceholderLambda returns the placeholder lambda that declares name and
// the scope it stands in.
func (e *Environment) lookupPlaceholderLambda(name string) (ast.Expression, *Environment) {
	for ; e != nil; e = e.parent {
		if _, declared := e.symbols[name]; declared {
			return e.placeholders[name], e
		}
	}
	return nil, nil
}

func (e *Environment) definePlaceholderLambda(name string, expr ast.Expression) {
	if e.placeholders == nil {
		e.placeholders = map[string]ast.Expression{}
	}
	e.placeholders[name] = expr
}

func (e *Environment) clearLocalLambda(name string) bool {
	if e == nil || name == "" {
		return false
	}
	if _, exists := e.symbols[name]; exists {
		delete(e.localLambdas, name)
		return true
	}
	if e.parent != nil {
		return e.parent.clearLocalLambda(name)
	}
	return false
}

// Assign updates an existing binding if present in the scope chain.
func (e *Environment) Assign(name string, typ Type) bool {
	if _, ok := e.symbols[name]; ok {
		e.symbols[name] = typ
		delete(e.typeNamespaces, name)
		return true
	}
	if e.parent != nil {
		return e.parent.Assign(name, typ)
	}
	return false
}

// HasInCurrentScope reports whether a name is defined in the innermost scope.
func (e *Environment) HasInCurrentScope(name string) bool {
	_, ok := e.symbols[name]
	return ok
}

// Clone creates a shallow copy of the environment without preserving the parent chain.
func (e *Environment) Clone() *Environment {
	if e == nil {
		return nil
	}
	clone := NewEnvironment(nil)
	e.ForEach(func(name string, typ Type) {
		clone.Define(name, typ)
	})
	for name := range clone.symbols {
		if e.isTypeNamespace(name) {
			clone.typeNamespaces[name] = true
		}
		if declared, ok := e.declaredBindingType(name); ok {
			clone.declareBindingType(name, declared)
		}
	}
	return clone
}

// Extend returns a child environment.
func (e *Environment) Extend() *Environment {
	return NewEnvironment(e)
}
