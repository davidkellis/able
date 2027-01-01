package graal

import (
	"fmt"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// Resolve lexical identities once, before type specialization and emission.
// Only value identifiers change; field/type names and public symbols retain
// their spelling. The backend can then use direct slots without runtime maps.
type bindingResolver struct {
	file             string
	next             int
	scopes           []map[string]string
	singletons       map[string]bool
	singletonGlobals map[string]string
	receiver         *ast.Identifier
	dynamicNames     map[string]bool // Resolved names a dynimport binds.
	breakpoints      []lexicalBreakpoint
	functionDepth    int
	assigned         map[string]bool      // resolved names bound more than once
	root             *ast.BlockExpression // the function being resolved, with
	closureWrites    map[string]bool      // the names its closures assign
	locals           []*ast.LambdaExpression
}

func resolveModuleBindings(file string, module *ast.Module) error {
	for _, function := range ast.MisplacedMethodShorthands(module) {
		return fmt.Errorf("%s:%d: 'fn #%s' is only allowed in a methods or impl block", file, lineOf(function), function.ID.Name)
	}
	ast.MarkNilChecks(module)
	if err := inferLambdaParameters(file, module); err != nil {
		return err
	}
	r := &bindingResolver{file: file, singletons: map[string]bool{"IteratorEnd": true}, dynamicNames: map[string]bool{}, assigned: map[string]bool{}}
	defer func() {
		for _, lambda := range r.locals {
			if r.assigned[localFunctionNames[lambda]] {
				assignedLocals[lambda] = true
			}
		}
	}()
	r.push()
	if dynamicGlobalModule(file, module) {
		for name := range compilingDynamicGlobals.unavailable {
			r.scopes[0][name] = unavailableProducerPrefix + name
		}
		for _, function := range compilingDynamicGlobals.producerFunctions {
			r.scopes[0][function.name] = producerFunctionPrefix + function.name
		}
	}
	if activeGlobals != nil {
		for name, field := range activeGlobals.byName {
			r.scopes[0][name] = field.id
		}
	}
	r.noteImportedSingletons()
	for _, stmt := range module.Body {
		if def, ok := stmt.(*ast.StructDefinition); ok && def.ID != nil && len(def.Fields) == 0 {
			r.singletons[def.ID.Name] = true
		}
	}
	if activeGlobals != nil {
		if activeGlobals.init != nil {
			leave := r.enterRoot(activeGlobals.init.Body)
			err := r.statements(activeGlobals.init.Body.Body)
			leave()
			if err != nil {
				return err
			}
		}
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.FunctionDefinition:
			if activeGlobals != nil && def == activeGlobals.init {
				continue
			}
			if err := r.function(def.Params, def.Body); err != nil {
				return err
			}
		case *ast.ImplementationDefinition:
			for _, fn := range def.Definitions {
				expandMethodShorthand(fn)
				if err := r.function(fn.Params, fn.Body); err != nil {
					return err
				}
			}
		case *ast.MethodsDefinition:
			for _, fn := range def.Definitions {
				expandMethodShorthand(fn)
				if err := r.function(fn.Params, fn.Body); err != nil {
					return err
				}
			}
		case *ast.InterfaceDefinition:
			for _, fn := range def.Signatures {
				if fn.DefaultImpl != nil {
					if err := r.function(fn.Params, fn.DefaultImpl); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func (r *bindingResolver) push() { r.scopes = append(r.scopes, map[string]string{}) }
func (r *bindingResolver) pop()  { r.scopes = r.scopes[:len(r.scopes)-1] }
func (r *bindingResolver) lookup(name string) string {
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if value := r.scopes[i][name]; value != "" {
			return value
		}
	}
	return ""
}
func resolvedID(id *ast.Identifier, name string) *ast.Identifier {
	if activeGlobals != nil {
		if field := activeGlobals.byID[name]; field != nil {
			field.referenced = true
		}
	}
	if id == nil || name == "" || id.Name == name {
		return id
	}
	out := ast.NewIdentifier(name)
	ast.SetSpan(out, id.Span())
	out.NilCheck = id.NilCheck
	inheritDesignationRegion(id, out)
	return out
}
func (r *bindingResolver) bind(id *ast.Identifier, fresh bool) *ast.Identifier {
	if id == nil || id.Name == "_" {
		return id
	}
	name := id.Name
	if !fresh {
		if existing := r.lookup(name); existing != "" {
			r.assigned[existing] = true
			return resolvedID(id, existing)
		}
	}
	current := r.scopes[len(r.scopes)-1]
	if existing := current[name]; existing != "" {
		r.assigned[existing] = true
		return resolvedID(id, existing)
	}
	r.next++
	value := name + "$" + strconv.Itoa(r.next)
	if name == "self" {
		value = name
	}
	current[name] = value
	return resolvedID(id, value)
}

func (r *bindingResolver) function(params []*ast.FunctionParameter, body *ast.BlockExpression) error {
	r.push()
	defer r.pop()
	defer r.enterFunction()()
	defer r.enterRoot(body)()
	receiver := r.receiver
	defer func() { r.receiver = receiver }()
	for _, param := range params {
		if param == nil {
			continue
		}
		switch p := param.Name.(type) {
		case *ast.Identifier:
			param.Name = r.bind(p, true)
		case *ast.TypedPattern:
			p.Pattern = r.pattern(p.Pattern, true)
		}
	}
	r.receiver = firstParameterID(params)
	return r.block(body) // `name := ...` may shadow a parameter
}

func (r *bindingResolver) block(body *ast.BlockExpression) error {
	if body == nil {
		return nil
	}
	r.push()
	defer r.pop()
	return r.statements(body.Body)
}

func (r *bindingResolver) statements(body []ast.Statement) error {
	seen := map[string]bool{}
	for _, statement := range body {
		if fn, ok := statement.(*ast.FunctionDefinition); ok {
			if fn.ID == nil {
				return fmt.Errorf("%s:%d: local function needs a name", r.file, lineOf(fn))
			}
			if seen[fn.ID.Name] {
				return fmt.Errorf("%s:%d: function '%s' is already declared in this block; only top-level functions and methods can be overloaded", r.file, lineOf(fn), fn.ID.Name)
			}
			seen[fn.ID.Name] = true
			fn.ID = r.bind(fn.ID, true)
		}
	}
	var locals []*ast.AssignmentExpression
	for i, statement := range body {
		switch n := statement.(type) {
		case *ast.ReturnStatement:
			if err := r.expression(&n.Argument); err != nil {
				return err
			}
		case *ast.RaiseStatement:
			if err := r.expression(&n.Expression); err != nil {
				return err
			}
		case *ast.YieldStatement:
			if err := r.expression(&n.Expression); err != nil {
				return err
			}
		case *ast.BreakStatement:
			r.breakTarget(n)
			if err := r.expression(&n.Value); err != nil {
				return err
			}
		case *ast.WhileLoop:
			if err := r.expression(&n.Condition); err != nil {
				return err
			}
			if err := r.block(n.Body); err != nil {
				return err
			}
		case *ast.ForLoop:
			if err := r.expression(&n.Iterable); err != nil {
				return err
			}
			r.push()
			n.Pattern = r.pattern(n.Pattern, true)
			err := r.block(n.Body)
			r.pop()
			if err != nil {
				return err
			}
		case *ast.DynImportStatement:
			if len(n.Selectors) == 0 && !n.IsWildcard {
				local := n.Alias
				if local == nil && len(n.PackagePath) != 0 {
					local = n.PackagePath[len(n.PackagePath)-1]
				}
				n.Alias = r.bind(local, true)
			}
			for _, selector := range n.Selectors {
				if selector != nil && selector.Name != nil {
					local := selector.Alias
					if local == nil {
						local = selector.Name
					}
					selector.Alias = r.bind(local, true)
					r.dynamicNames[selector.Alias.Name] = true
				}
			}
		case *ast.FunctionDefinition:
			if err := r.function(n.Params, n.Body); err != nil {
				return err
			}
			lambda := &ast.LambdaExpression{Params: n.Params, Body: n.Body, ReturnType: n.ReturnType, GenericParams: n.GenericParams, WhereClause: n.WhereClause}
			ast.SetSpan(lambda, n.Span())
			localFunctionNames[lambda] = n.ID.Name
			r.locals = append(r.locals, lambda)
			declaration := ast.NewAssignmentExpression(ast.AssignmentDeclare, n.ID, lambda)
			ast.SetSpan(declaration, n.Span())
			body[i] = declaration
			locals = append(locals, declaration)
		default:
			if expression, ok := statement.(ast.Expression); ok {
				if err := r.expression(&expression); err != nil {
					return err
				}
				body[i] = expression.(ast.Statement)
			}
		}
	}
	if len(locals) > 0 {
		localFunctionGroups[body[0]] = locals
	}
	return nil
}

func (r *bindingResolver) pattern(pattern ast.Pattern, fresh bool) ast.Pattern {
	switch p := pattern.(type) {
	case *ast.Identifier:
		if fresh && r.singletonPatternName(p.Name) {
			return p
		}
		return r.bind(p, fresh)
	case *ast.TypedPattern:
		p.Pattern = r.pattern(p.Pattern, fresh)
	case *ast.ArrayPattern:
		for i, item := range p.Elements {
			p.Elements[i] = r.pattern(item, fresh)
		}
		p.RestPattern = r.pattern(p.RestPattern, fresh)
	case *ast.StructPattern:
		for _, field := range p.Fields {
			if field != nil {
				field.Pattern = r.pattern(field.Pattern, fresh)
				if field.Binding != nil {
					field.Binding = r.bind(field.Binding, fresh)
				}
			}
		}
	}
	return pattern
}

func (r *bindingResolver) assignment(n *ast.AssignmentExpression) error {
	if err := r.expression(&n.Right); err != nil {
		return err
	}
	fresh := n.Operator == ast.AssignmentDeclare
	switch left := n.Left.(type) {
	case *ast.Identifier:
		missing := r.lookup(left.Name) == ""
		n.Left = r.bind(left, fresh)
		if missing && n.Operator == ast.AssignmentAssign && left.Name != "_" {
			n.Operator = ast.AssignmentDeclare
		}
	case *ast.TypedPattern:
		if id, ok := left.Pattern.(*ast.Identifier); ok {
			missing := r.lookup(id.Name) == ""
			left.Pattern = r.bind(id, fresh)
			if missing && n.Operator == ast.AssignmentAssign {
				n.Operator = ast.AssignmentDeclare
			}
		} else {
			left.Pattern = r.pattern(left.Pattern, fresh)
		}
	case *ast.ArrayPattern:
		n.Left = r.pattern(left, fresh).(ast.AssignmentTarget)
	case *ast.StructPattern:
		n.Left = r.pattern(left, fresh).(ast.AssignmentTarget)
	case *ast.MemberAccessExpression:
		return r.expression(&left.Object)
	case *ast.ImplicitMemberExpression:
		var access ast.Expression = left
		if err := r.expression(&access); err != nil {
			return err
		}
		n.Left = access.(ast.AssignmentTarget)
	case *ast.IndexExpression:
		if err := r.expression(&left.Object); err != nil {
			return err
		}
		return r.expression(&left.Index)
	}
	return nil
}

func (r *bindingResolver) fail(node ast.Node, what string) error {
	return fmt.Errorf("%s:%d: %s", r.file, lineOf(node), what)
}
