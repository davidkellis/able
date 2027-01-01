package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/recursion"
)

// rejectEndlessRecursion applies the checker's rule for functions that never
// return (spec 7.4.5) to code that was not checked. Without types it follows
// calls by name, calls through `self` and forwarders of a parameter.
func rejectEndlessRecursion(file string, module *ast.Module) error {
	names := &moduleCallees{functions: map[string][]*ast.FunctionDefinition{}, methods: map[*ast.FunctionDefinition]map[string][]*ast.FunctionDefinition{},
		sites: map[*ast.FunctionCall]*ast.FunctionDefinition{}, selected: map[*ast.FunctionDefinition]bool{}}
	types := moduleTypeNames(module)
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.FunctionDefinition:
			if def.ID != nil {
				names.functions[def.ID.Name] = append(names.functions[def.ID.Name], def)
			}
		case *ast.MethodsDefinition:
			names.block(def.Definitions, true)
		case *ast.ImplementationDefinition:
			if types[targetBaseName(def.TargetType)] {
				names.block(def.Definitions, false) // no other package can have nearer methods
				if len(def.InterfaceArgs) != 0 {
					for _, fn := range def.Definitions {
						names.selected[fn] = true
					}
				}
			} else {
				for _, fn := range def.Definitions {
					names.methods[fn] = map[string][]*ast.FunctionDefinition{} // no function of the package
				}
			}
		}
	}
	functions := recursion.Functions(module)
	for _, fn := range functions {
		names.resolve(fn)
	}
	target := func(call *ast.FunctionCall) *ast.FunctionDefinition { return names.sites[call] }
	for _, endless := range recursion.Find(functions, target, nil) {
		return fmt.Errorf("%s:%d: %s", file, lineOf(endless.Call), endless.Message(""))
	}
	return nil
}

type moduleCallees struct {
	functions map[string][]*ast.FunctionDefinition
	methods   map[*ast.FunctionDefinition]map[string][]*ast.FunctionDefinition // of the same block
	sites     map[*ast.FunctionCall]*ast.FunctionDefinition
	// selected are methods of an interface with arguments: another argument
	// type can call another implementation (`PartialOrd Feet for f64`).
	selected map[*ast.FunctionDefinition]bool
}

func (m *moduleCallees) block(definitions []*ast.FunctionDefinition, inherent bool) {
	siblings := map[string][]*ast.FunctionDefinition{}
	for _, def := range definitions {
		if def == nil || def.ID == nil {
			continue
		}
		siblings[def.ID.Name] = append(siblings[def.ID.Name], def)
		m.methods[def] = siblings
		if inherent {
			m.functions[def.ID.Name] = append(m.functions[def.ID.Name], def)
		}
	}
}

// resolve notes the calls in the body of fn whose function is certain.
func (m *moduleCallees) resolve(fn *ast.FunctionDefinition) {
	bound, local := map[string]bool{}, map[string]*ast.FunctionDefinition{}
	if fn.ID != nil && len(m.functions[fn.ID.Name]) == 0 && m.methods[fn] == nil {
		local[fn.ID.Name] = fn
	}
	bind := func(pattern ast.Node) {
		ast.Walk(pattern, func(node ast.Node) bool {
			if id, ok := node.(*ast.Identifier); ok {
				bound[id.Name] = true
			}
			return true
		})
	}
	for _, param := range fn.Params {
		if param != nil {
			bind(param.Name)
		}
	}
	unknown := false // a wildcard import can bring any name
	imported := func(wildcard bool, selectors []*ast.ImportSelector) {
		unknown = unknown || wildcard
		for _, selector := range selectors {
			for _, name := range []*ast.Identifier{selector.Name, selector.Member, selector.Alias} {
				if name != nil {
					bound[name.Name] = true
				}
			}
		}
	}
	ast.Walk(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.ImportStatement:
			imported(n.IsWildcard, n.Selectors)
		case *ast.DynImportStatement:
			imported(n.IsWildcard, n.Selectors)
		case *ast.AssignmentExpression:
			if _, member := n.Left.(*ast.MemberAccessExpression); !member {
				bind(n.Left)
			}
		case *ast.FunctionDefinition:
			if n.ID != nil {
				bound[n.ID.Name] = true
			}
		case *ast.MatchClause:
			bind(n.Pattern)
		case *ast.ForLoop:
			bind(n.Pattern)
		}
		return true
	})
	only := func(name string, candidates []*ast.FunctionDefinition, arguments int) *ast.FunctionDefinition {
		if local[name] != nil {
			candidates = []*ast.FunctionDefinition{local[name]}
		}
		if unknown || bound[name] || len(candidates) != 1 || len(candidates[0].Params) != arguments {
			return nil
		}
		return candidates[0]
	}
	ast.Walk(fn.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.FunctionCall)
		if !ok {
			_, nested := node.(*ast.FunctionDefinition)
			return !nested
		}
		var def *ast.FunctionDefinition
		switch callee := call.Callee.(type) {
		case *ast.Identifier:
			def = only(callee.Name, m.functions[callee.Name], len(call.Arguments))
		case *ast.MemberAccessExpression:
			receiver, isName := callee.Object.(*ast.Identifier)
			name, named := callee.Member.(*ast.Identifier)
			if !isName || !named || len(fn.Params) == 0 {
				break
			}
			first, _ := fn.Params[0].Name.(*ast.Identifier)
			switch {
			case first == nil || first.Name != receiver.Name:
			case m.methods[fn] != nil && receiver.Name == "self":
				own, named := m.methods[fn][name.Name], m.functions[name.Name]
				if len(own) == 1 && (!m.selected[own[0]] || passesOwnParameters(fn, call)) && (len(named) == 0 || len(named) == 1 && named[0] == own[0]) {
					def = own[0]
				}
			case m.methods[fn] == nil:
				// `fn first(xs: Array i32) { xs.first() }` means itself.
				if own := only(name.Name, m.functions[name.Name], len(call.Arguments)+1); own == fn && concreteParameter(fn) {
					def = fn
				}
			}
		}
		if def != nil {
			m.sites[call] = def
		}
		return true
	})
}

// passesOwnParameters reports a call with fn's own parameters after self.
func passesOwnParameters(fn *ast.FunctionDefinition, call *ast.FunctionCall) bool {
	if len(fn.Params) != len(call.Arguments)+1 {
		return false
	}
	for i, argument := range call.Arguments {
		name, ok := argument.(*ast.Identifier)
		own, named := fn.Params[i+1].Name.(*ast.Identifier)
		if !ok || !named || name.Name != own.Name {
			return false
		}
	}
	return true
}

// concreteParameter reports a first parameter of a type that names none of the
// function's type parameters.
func concreteParameter(fn *ast.FunctionDefinition) bool {
	open := fn.Params[0].ParamType == nil
	ast.Walk(fn.Params[0].ParamType, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
			open = open || ast.IsTypeParameterName(simple.Name.Name)
			for _, param := range fn.GenericParams {
				open = open || param.Name != nil && param.Name.Name == simple.Name.Name
			}
		}
		return true
	})
	return !open
}
