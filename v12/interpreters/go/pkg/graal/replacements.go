package graal

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// `replace` in tests (spec §17.4). Only the functions that some statement of
// the program names are compiled through a switch: the method that callers
// call asks the task's Replacements whether a statement is in effect and
// otherwise calls the function's own code, which has another name.

const (
	replacementsClass = "able/prog/Replacements"
	replacementStart  = "$replace"
	replacementEnd    = "$end_replacement"
)

var errReplaceOutsideTest = errors.New("`replace` is only for test modules (files that end in .test.able or .spec.able)")

// replacement is a `replace` statement of the program.
type replacement struct {
	statement *ast.ReplaceStatement
	target    int // numbers the function or implementation
	number    int // of the statement, from 1
	function  *ast.FunctionDefinition
	// implementation is set by `replace impl`.
	implementation *ast.ImplementationDefinition
	// named says that with is a generic function, which the switch calls by its
	// name; other functions and lambdas are values that the statement supplies.
	named bool
	home  *pkgScope // the test's package
	subst struct {
		done bool
		self valType // of an implementation's replacement, once resolved
	}
}

var (
	// replacedIn has the statements for each function's body, extern function or
	// implementation that they name.
	replacedIn map[ast.Node][]*replacement
	// replaceCalls has the call that each statement becomes: `$replace(x)`.
	replaceCalls      map[*ast.FunctionCall]*replacement
	replacementScopes []*pkgScope
)

// replacementKey finds a node of the checker's tree in the compiler's own.
type replacementKey struct {
	kind         ast.NodeType
	file, name   string
	line, column int
}

func replacementKeyOf(node ast.Node, file string) replacementKey {
	if absolute, err := filepath.Abs(file); err == nil {
		file = absolute
	}
	start := node.Span().Start
	key := replacementKey{kind: node.NodeType(), file: file, line: start.Line, column: start.Column}
	if impl, ok := node.(*ast.ImplementationDefinition); ok && impl.InterfaceName != nil {
		key.name = nameInPackage(lexicalSourceName(impl.InterfaceName.Name)) // `derive A, B for T` places both alike
	}
	return key
}

// prepareReplacements notes what the program's `replace` statements name and
// ends each of them where its block ends. runtimeSource says that the entry
// module is code loaded at run time; the others then are compiled already.
// noteWithoutReplace marks the modules that prepareReplacements need not read.
func noteWithoutReplace(modules []*driver.Module) {
	for _, module := range modules {
		found := false
		ast.Walk(module.AST, func(node ast.Node) bool {
			_, replaces := node.(*ast.ReplaceStatement)
			found = found || replaces
			return !found
		})
		module.NoReplace = !found
	}
}

func prepareReplacements(program *driver.Program, runtimeSource bool) error {
	replacedIn, replaceCalls, replacementScopes = nil, nil, nil
	statements := map[*ast.ReplaceStatement]string{}
	noted := map[*ast.ReplaceStatement]*replacement{}
	var blocks []*[]ast.Statement
	for _, mod := range program.Modules {
		if mod == nil || mod.AST == nil || runtimeSource && mod.NoReplace {
			continue
		}
		ast.Walk(mod.AST, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.ReplaceStatement:
				statements[n] = mod.NodeOrigins[n]
			case *ast.BlockExpression:
				blocks = append(blocks, &n.Body)
			case *ast.IteratorLiteral:
				blocks = append(blocks, &n.Body)
			}
			return true
		})
	}
	if len(statements) == 0 {
		return nil
	}
	if runtimeSource || !compilerIncludeTests {
		for statement, file := range statements {
			if !typechecker.IsTestFile(file) {
				return placeError(file, statement, errReplaceOutsideTest)
			}
		}
		for _, block := range blocks {
			for i, statement := range *block {
				if _, replaces := statement.(*ast.ReplaceStatement); replaces {
					(*block)[i] = ast.ID("void")
				}
			}
		}
		return nil
	}
	var facts []typechecker.Replacement
	if checkedLaterUse.program != nil {
		facts = checkedLaterUse.program.Replacements
	}
	nodes := map[replacementKey]ast.Node{}
	hosts := map[ast.Node]ast.Node{}
	for _, mod := range program.Modules {
		if mod == nil || mod.AST == nil {
			continue
		}
		noteHostBodies(mod.AST, hosts)
		ast.Walk(mod.AST, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.ReplaceStatement, *ast.FunctionDefinition, *ast.ImplementationDefinition:
				nodes[replacementKeyOf(node, mod.NodeOrigins[node])] = node
			}
			return true
		})
	}
	replacedIn, replaceCalls = map[ast.Node][]*replacement{}, map[*ast.FunctionCall]*replacement{}
	targets := map[ast.Node]int{}
	for _, fact := range facts {
		statement, _ := nodes[replacementKeyOf(fact.Statement, fact.Files[fact.Statement])].(*ast.ReplaceStatement)
		if statement == nil {
			continue
		}
		made := &replacement{statement: statement, number: len(noted) + 1}
		var target ast.Node
		if fact.Implementation != nil {
			made.implementation, _ = nodes[replacementKeyOf(fact.Implementation, fact.Files[fact.Implementation])].(*ast.ImplementationDefinition)
			if made.implementation != nil {
				made.implementation.Derived = false // its methods are called, not known
				target, made.named = made.implementation, true
			}
		} else {
			made.function, _ = nodes[replacementKeyOf(fact.Function, fact.Files[fact.Function])].(*ast.FunctionDefinition)
			if made.function != nil {
				target, made.named = replacedCode(made.function), fact.Generic
			}
		}
		if target == nil {
			return fmt.Errorf("%s:%d: the target of `replace` is not in the program", fact.Files[fact.Statement], statement.Span().Start.Line)
		}
		if host := hosts[target]; host != nil {
			target = host
		}
		if targets[target] == 0 {
			targets[target] = len(targets) + 1
		}
		made.target = targets[target]
		replacedIn[target] = append(replacedIn[target], made)
		noted[statement] = made
	}
	for statement, file := range statements {
		if noted[statement] == nil {
			return fmt.Errorf("%s:%d: `replace` needs the source checker, which is off", file, statement.Span().Start.Line)
		}
	}
	for _, block := range blocks {
		endReplacements(block, noted)
	}
	return nil
}

// replacedCode identifies a function in the copies of its definition.
func replacedCode(fn *ast.FunctionDefinition) ast.Node {
	if fn.Body != nil && len(fn.Body.Body) != 0 {
		return fn.Body
	}
	return fn.ID
}

// noteHostBodies maps each other body of a function with a Java body to that,
// which is the one that is compiled.
func noteHostBodies(module *ast.Module, hosts map[ast.Node]ast.Node) {
	signature := func(fn *ast.FunctionDefinition) string {
		text := fn.ID.Name
		for _, param := range fn.Params {
			text += ","
			ast.Walk(param.ParamType, func(node ast.Node) bool {
				if name, ok := node.(*ast.Identifier); ok {
					text += " " + name.Name
				}
				return true
			})
		}
		return text
	}
	java := map[string]ast.Node{}
	for _, statement := range module.Body {
		if body, ok := statement.(*ast.ExternFunctionBody); ok && body.Target == ast.HostTargetJava && body.Signature != nil && body.Signature.ID != nil {
			java[signature(body.Signature)] = replacedCode(body.Signature)
		}
	}
	if len(java) == 0 {
		return
	}
	for _, statement := range module.Body {
		fn, _ := statement.(*ast.FunctionDefinition)
		if body, ok := statement.(*ast.ExternFunctionBody); ok {
			fn = body.Signature
		}
		if fn != nil && fn.ID != nil && java[signature(fn)] != nil {
			hosts[replacedCode(fn)] = java[signature(fn)]
		}
	}
}

// endReplacements lets each `replace` in the block hold for the statements
// after it, however they are left.
func endReplacements(block *[]ast.Statement, noted map[*ast.ReplaceStatement]*replacement) {
	for i := len(*block) - 1; i >= 0; i-- {
		statement, ok := (*block)[i].(*ast.ReplaceStatement)
		if !ok {
			continue
		}
		start := ast.NewFunctionCall(ast.ID(replacementStart), []ast.Expression{statement.Replacement}, nil, false)
		replaceCalls[start] = noted[statement]
		rest := ast.NewBlockExpression(slices.Clone((*block)[i+1:]))
		end := ast.NewBlockExpression([]ast.Statement{ast.NewFunctionCall(ast.ID(replacementEnd), nil, nil, false)})
		held := ast.NewEnsureExpression(rest, end)
		for _, node := range []ast.Node{start, rest, end, held} {
			ast.SetSpan(node, statement.Span())
		}
		*block = append((*block)[:i:i], start, held)
	}
}

// replacementsOf lists the statements that can replace fn.
func replacementsOf(fn *fnSig) []*replacement {
	if len(replacedIn) == 0 || fn.fn == nil || fn.namedMethod != nil {
		return nil
	}
	if found := replacedIn[replacedCode(fn.fn)]; found != nil {
		return found
	}
	implementation := replacedImplementation(fn)
	if implementation == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(replacedIn[implementation]), func(r *replacement) bool { return !r.covers(fn.self) })
}

func replaceable(fn *fnSig) bool { return len(replacementsOf(fn)) != 0 }

// replacedImplementation is the implementation that fn is a method of, its own
// or one its interface supplies, when some statement replaces it.
func replacedImplementation(fn *fnSig) *ast.ImplementationDefinition {
	if fn.defaultIface != nil {
		if made := fn.defaultIface.implementation; made != nil && made.definition != nil && fn.fn.Body != nil && isDefaultBody(fn) {
			return made.definition
		}
		return nil
	}
	for node := range replacedIn {
		if implementation, ok := node.(*ast.ImplementationDefinition); ok {
			for _, method := range implementation.Definitions {
				if replacedCode(method) == replacedCode(fn.fn) {
					return implementation
				}
			}
		}
	}
	return nil
}

// isDefaultBody tells an interface's default method from the lambdas in it,
// which carry the same interface.
func isDefaultBody(fn *fnSig) bool {
	for _, methods := range [][]ifaceMethod{fn.defaultIface.methods, fn.defaultIface.genericMethods} {
		for _, method := range methods {
			if method.sig != nil && method.sig.DefaultImpl == fn.fn.Body {
				return true
			}
		}
	}
	return false
}

func (r *replacement) replaces(fn *ast.FunctionDefinition) bool {
	return slices.Contains(replacedIn[replacedCode(fn)], r)
}

// covers reports whether the statement replaces the implementation for self:
// it names one type, and the implementation may be generic.
func (r *replacement) covers(self valType) bool {
	if !r.subst.done {
		r.subst.done = true
		leave := r.enter()
		if typ, err := resolveTypeEnv(r.statement.Target, r.home.structs, r.home.ifaces, nil); err == nil {
			r.subst.self = typ
		}
		leave()
	}
	return r.subst.self.kind == kindVoid || r.subst.self.same(self)
}

func (r *replacement) enter() func() {
	previous := currentTypes()
	r.home.types.activate()
	return previous.activate
}

// setReplacementHomes notes the package of each statement.
func setReplacementHomes(scope *pkgScope) {
	if len(replaceCalls) == 0 {
		return
	}
	replacementScopes = append(replacementScopes, scope)
	ast.Walk(scope.ast, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok && replaceCalls[call] != nil {
			replaceCalls[call].home = scope
		}
		return true
	})
}

// emitReplace lowers the statement itself.
func (g *gen) emitReplace(call *ast.FunctionCall) error {
	r, value := replaceCalls[call], call.Arguments[0]
	g.a.iconst(r.target)
	g.a.iconst(r.number)
	if r.named {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	} else {
		params, ret, err := g.replacedType(r)
		if err != nil {
			return g.fail(call, "%v", err)
		}
		typ := funcType(params, ret)
		if err := g.noteExpectedLambda(value, typ); err != nil {
			return err
		}
		got, err := g.emitExpected(value, typ)
		if err != nil {
			return err
		}
		if err := g.coerce(got, typ, value); err != nil {
			return err
		}
	}
	g.a.invoke(0xb8, replacementsClass, "replace", "(IILjava/lang/Object;)V", false)
	g.a.iconst(r.target)
	g.a.ldcString(typechecker.ReplacedText(r.statement))
	g.a.ldcClass(programClass)
	g.a.invoke(0xb8, replacementsClass, "describe", "(ILjava/lang/String;Ljava/lang/Class;)V", false)
	return nil
}

// replacedType gives the parameters and result of a function without type
// parameters.
func (g *gen) replacedType(r *replacement) ([]valType, valType, error) {
	for _, m := range methodTargets {
		if !r.replaces(m.fn) {
			continue
		}
		structs, ifaces, leave := m.enter()
		self, err := resolveTypeEnv(m.target, structs, ifaces, nil)
		leave()
		if err != nil {
			return nil, valType{}, err
		}
		bound := map[string]valType{"Self": self}
		sig, err := g.specializeMethodTarget(m, &methodCallBinding{receiver: self, owner: bound, bound: maps.Clone(bound)}, nil)
		if err != nil {
			return nil, valType{}, err
		}
		return sig.params, sig.ret, nil
	}
	for _, scope := range replacementScopes {
		for _, sig := range scope.fns {
			if sig.fn == nil || !r.replaces(sig.fn) {
				continue
			}
			ret, err := g.functionReturn(sig)
			return sig.params, ret, err
		}
	}
	return nil, valType{}, fmt.Errorf("the target of `replace` has no code")
}

// emitReplaceable compiles fn's own code under another name and returns the
// method that chooses between it and its replacements.
func emitReplaceable(filename string, pool *constPool, fn *fnSig, statements []*replacement, fns map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig) (methodInfo, error) {
	emit := func(sig *fnSig) error {
		info, err := emitFunction(filename, pool, sig, fns, spawns, structs, arrays, ifaces, generics, specs)
		if err == nil {
			lambdaInfos = append(lambdaInfos, info)
		}
		return err
	}
	own := *fn
	own.emittedAs = fmt.Sprintf("%s$own%d", fn.jvm, statements[0].target) // Replacements.java reads the name
	if err := emit(&own); err != nil {
		return methodInfo{}, err
	}
	a := newAssembler(pool)
	slot := 0
	for _, typ := range fn.params {
		a.noteLocal(slot, typ.vinfo())
		slot += typ.slots()
	}
	g := newFunctionGen(filename, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	g.a = a
	load := func() {
		slot := 0
		for _, typ := range fn.params {
			loadNative(a, slot, typ)
			slot += typ.slots()
		}
	}
	a.iconst(statements[0].target)
	a.invoke(0xb8, replacementsClass, "enter", "(I)I", false)
	a.ifBranch(0x9a, "replaced")
	load()
	a.invoke(0xb8, programClass, own.emittedAs, fn.desc, false)
	returnPartialValue(a, fn.ret)
	a.setStack(nil)
	a.label("replaced")
	for _, r := range statements {
		if !r.named {
			continue
		}
		call, err := r.call(fn)
		if err != nil {
			return methodInfo{}, err
		}
		if err := emit(call); err != nil {
			return methodInfo{}, err
		}
		// The statement's number is in the entry just made.
		next := fmt.Sprintf("other%d", r.number)
		a.iconst(r.number)
		a.invoke(0xb8, replacementsClass, "runs", "(I)Z", false)
		a.ifBranch(0x99, next)
		if err := g.runReplacement(fmt.Sprint(r.number), fn, func() error {
			load()
			a.invoke(0xb8, programClass, call.jvm, call.desc, false)
			return nil
		}); err != nil {
			return methodInfo{}, err
		}
		a.setStack(nil)
		a.label(next)
	}
	typ := funcType(fn.params, fn.ret)
	if err := g.runReplacement("value", fn, func() error {
		a.invoke(0xb8, replacementsClass, "function", "()Ljava/lang/Object;", false)
		a.checkcast(typ.class)
		load()
		return g.invokeFunctionValue(typ, fn.fn)
	}); err != nil {
		return methodInfo{}, err
	}
	return a.finish(0x0009, fn.jvm, fn.desc)
}

// runReplacement returns what call gives, and ends the replacement's call
// also when it raises.
func (g *gen) runReplacement(name string, fn *fnSig, call func() error) error {
	a := g.a
	start, end, failed := "run_"+name, "ran_"+name, "failed_"+name
	a.label(start)
	if err := call(); err != nil {
		return err
	}
	a.label(end)
	a.invoke(0xb8, replacementsClass, "end", "()V", false)
	returnPartialValue(a, fn.ret)
	a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Throwable"}})
	a.label(failed)
	a.invoke(0xb8, replacementsClass, "end", "()V", false)
	a.athrow()
	a.catchRange(start, end, failed, "java/lang/Throwable")
	return nil
}

// call makes the function that calls the statement's replacement with fn's
// parameters, in the scope of the test.
func (r *replacement) call(fn *fnSig) (*fnSig, error) {
	definition := &ast.FunctionDefinition{ID: ast.ID(fmt.Sprintf("replacement_%d", r.number))}
	var arguments []ast.Expression
	for i, typ := range fn.params {
		name := fmt.Sprintf("arg%d", i)
		expr, _ := typeExprOf(typ)
		definition.Params = append(definition.Params, ast.Param(name, expr))
		arguments = append(arguments, ast.ID(name))
	}
	callee := cloneSyntax(r.statement.Replacement).(ast.Expression)
	if r.implementation != nil {
		callee = ast.NewMemberAccessExpression(callee, ast.ID(lexicalSourceName(fn.fn.ID.Name)))
	}
	call := ast.NewFunctionCall(callee, arguments, nil, false)
	definition.Body = ast.NewBlockExpression([]ast.Statement{ast.NewReturnStatement(call)})
	ast.Walk(definition, func(node ast.Node) bool {
		ast.SetSpan(node, r.statement.Span())
		return true
	})
	jvm := fmt.Sprintf("%s$by%d", fn.jvm, r.number)
	return &fnSig{home: r.home, name: jvm, jvm: jvm, params: fn.params, ret: fn.ret, desc: methodDesc(fn.params, fn.ret), fn: definition}, nil
}
