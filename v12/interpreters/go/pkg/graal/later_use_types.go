package graal

import (
	"slices"
	"sync"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// Types from later use (spec §5.1.2). The checker determines the type of an
// unannotated `name := Type.new()` from later uses of name, including uses
// whose arguments are locals declared after it or loop variables of any
// iterable. The compiler lowers a separately loaded AST (checking rewrites
// its own), so the checker's facts are matched to it by the declared
// identifier's name and source span. A span that names different types in
// two modules is dropped rather than guessed.
type laterUseKey struct {
	name                                 string
	startLine, startCol, endLine, endCol int
}

// checkedLaterUse holds the facts for the current compilation. When table is
// nil and load is set, the program is checked the first time a declaration
// needs a fact, so programs that never do pay nothing.
var checkedLaterUse struct {
	table map[laterUseKey]ast.TypeExpression
	load  func() (typechecker.CheckResult, error)
	// loaded is the table for source compiled at run time (loadedLaterUse).
	loaded map[laterUseKey]ast.TypeExpression
	// program is the result of checking the program being compiled, when the
	// source checker has already run on it.
	program *typechecker.CheckResult
	// bound says which bounds supply members of type parameters; loadBound
	// checks the program the first time a body needs it.
	bound     map[boundReceiverKey]typechecker.BoundReceiver
	loadBound func() (typechecker.CheckResult, error)
	// literals has the types later assignments gave bindings declared from an
	// unsuffixed literal (literal_types.go).
	literals     map[boundReceiverKey]ast.TypeExpression
	loadLiterals func() (typechecker.CheckResult, error)
	// returns has the inferred return types of generic functions and of methods
	// (inferred_return_facts.go); it loads with literals.
	returns map[boundReceiverKey]ast.TypeExpression
	// dropped has the assignments whose value the checker drops
	// (completing_assignments.go); it loads with literals.
	dropped map[boundReceiverKey]bool
	// failures has what `!`, `!!` and `or` take for a failure in generic code
	// (declared_failures.go); it loads with bound.
	failures map[boundReceiverKey]failureRule
	// instances has the facts about functions with untyped parameters
	// (untyped_instances.go); it loads with literals.
	instances map[boundReceiverKey][]*untypedInstance
	// instanceNames has the instances with a fact about a name.
	instanceNames map[boundReceiverKey][]*untypedInstance
	path          string // of the program that loadBound checks
	// library answers for the files of the library packages where the whole
	// program is not checked yet (library_facts.go).
	library *libraryFacts
	partial partialFacts
}

func laterUseKeyOf(id *ast.Identifier) laterUseKey {
	span := id.Span()
	return laterUseKey{name: lexicalSourceName(id.Name), startLine: span.Start.Line, startCol: span.Start.Column, endLine: span.End.Line, endCol: span.End.Column}
}

// useCheckedLaterUse records the later-use types of a checked program for the
// next compilation and returns the function that restores the previous state.
func useCheckedLaterUse(result typechecker.CheckResult) func() {
	previous := checkedLaterUse
	checkedLaterUse.table, checkedLaterUse.load, checkedLaterUse.program = laterUseTable(result), nil, &result
	checkedLaterUse.bound, checkedLaterUse.loadBound = boundReceiverTable(result), nil
	checkedLaterUse.literals, checkedLaterUse.loadLiterals = checkedTypeTable(result.Literals), nil
	checkedLaterUse.returns = checkedTypeTable(result.Returns)
	checkedLaterUse.instances = untypedInstanceTable(result)
	checkedLaterUse.dropped = droppedAssignmentTable(result)
	checkedLaterUse.failures = declaredFailureTable(result)
	return func() { checkedLaterUse = previous }
}

// checkLaterUseOnDemand arranges for the program at path to be checked when a
// declaration first needs a later-use fact, unless facts are already present.
// Source compiled at run time uses only the facts about type parameters, and
// those about number literals where the compiler cannot look ahead itself.
func checkLaterUseOnDemand(path string, unit *ast.Module, searchPaths []driver.SearchPath, runtimeSource bool) func() {
	previous := checkedLaterUse
	if previous.table != nil || previous.load != nil || previous.bound != nil || previous.loadBound != nil {
		return func() {}
	}
	load := sync.OnceValues(func() (typechecker.CheckResult, error) {
		loader, err := driver.NewLoader(searchPaths)
		if err != nil {
			return typechecker.CheckResult{}, err
		}
		defer loader.Close()
		load := func(kept []*driver.Module) (*driver.Program, error) {
			options := compilerLoadOptions()
			options.Kept = kept
			return loadProgram(loader, path, options)
		}
		if !runtimeSource {
			_, result, err := checkWhole(load)
			return result, err
		}
		program, result, err := checkUnit(load, unit)
		if err == nil {
			keepLibraryFacts(program, result)
		}
		return result, err
	})
	checkedLaterUse.loadBound, checkedLaterUse.path = load, path
	if !runtimeSource {
		checkedLaterUse.load, checkedLaterUse.loadLiterals = load, load
	}
	return func() { checkedLaterUse = previous }
}

func laterUseTable(result typechecker.CheckResult) map[laterUseKey]ast.TypeExpression {
	table := map[laterUseKey]ast.TypeExpression{}
	names := map[laterUseKey]string{}
	conflicts := map[laterUseKey]bool{}
	for _, facts := range result.LaterUse {
		for node, typ := range facts {
			id, ok := node.(*ast.Identifier)
			if !ok || id == nil {
				continue
			}
			key := laterUseKeyOf(id)
			expr, ok := factTypeExpression(typ)
			if !ok {
				conflicts[key] = true
				continue
			}
			if prior, seen := names[key]; seen && prior != typ.Name() {
				conflicts[key] = true
			}
			table[key], names[key] = expr, typ.Name()
		}
	}
	for key := range conflicts {
		delete(table, key)
	}
	return table
}

// openLiteralContext is the type that the first deciding use of id gives the
// collection literal of unsuffixed numbers that declares it (spec 5.1.2).
func (g *gen) openLiteralContext(id *ast.Identifier, literal ast.Expression) (valType, bool) {
	if g.hinted || !openCollection(literal) {
		return valType{}, false
	}
	context, found := g.laterUseContext(id)
	if !found {
		if context, found = g.arrayWriteContext(id.Name, literal, g.followingStmts); !found {
			return valType{}, false
		}
	}
	return context, g.literalTakes(literal, context)
}

// literalTakes reports whether an array or map literal without a type of its
// own can have the type want.
func (g *gen) literalTakes(literal ast.Expression, want valType) bool {
	if !typechecker.CastTypesLiteral(literal) {
		return false
	}
	typ, err := g.inferReceiverExpected(literal, want)
	return err == nil && typ.same(want) && g.openLiteralFits(literal, want)
}

// openLiteralFits reports whether the numbers of an open literal can have the
// types that want gives them.
func (g *gen) openLiteralFits(literal ast.Expression, want valType) bool {
	switch n := literal.(type) {
	case *ast.ArrayLiteral:
		return want.elem == nil || !slices.ContainsFunc(n.Elements, func(item ast.Expression) bool { return !g.openLiteralFits(item, *want.elem) })
	case *ast.MapLiteral:
		keys, values, _ := typechecker.MapLiteralParts(n)
		args, ok := g.mapValueArgs(want)
		for i := range keys {
			if ok && !(g.openLiteralFits(keys[i], args[0]) && g.openLiteralFits(values[i], args[1])) {
				return false
			}
		}
		return true
	}
	want = valueType(want)
	if !typechecker.UntypedNumericExpression(literal) || !want.numeric() {
		return true
	}
	return literalAdopts(want, literal) && (!want.integer() || typechecker.LiteralFitsInteger(literal, want.integerName()))
}

// laterUseContext is the checker's later-use type for the declaration of id,
// resolved in this function's scope.
func (g *gen) laterUseContext(id *ast.Identifier) (valType, bool) {
	if checkedLaterUse.table == nil && checkedLaterUse.load != nil {
		load := checkedLaterUse.load
		checkedLaterUse.load = nil
		checkedLaterUse.table = map[laterUseKey]ast.TypeExpression{}
		if result, err := load(); err == nil {
			checkedLaterUse.table = laterUseTable(result)
		}
	}
	return g.laterUseType(checkedLaterUse.table, id)
}

// loadedLaterUse is laterUseContext for source compiled at run time, which the
// checker sees only where the compiler finds no type itself.
func (g *gen) loadedLaterUse(id *ast.Identifier) (valType, bool) {
	if checkedLaterUse.table != nil || checkedLaterUse.loadBound == nil {
		return valType{}, false
	}
	if checkedLaterUse.loaded == nil {
		checkedLaterUse.loaded = map[laterUseKey]ast.TypeExpression{}
		if result, err := checkedLaterUse.loadBound(); err == nil {
			checkedLaterUse.loaded = laterUseTable(result)
		}
	}
	return g.laterUseType(checkedLaterUse.loaded, id)
}

func (g *gen) laterUseType(table map[laterUseKey]ast.TypeExpression, id *ast.Identifier) (valType, bool) {
	expr, ok := table[laterUseKeyOf(id)]
	if !ok {
		return g.instanceType(id, func(instance *untypedInstance) map[laterUseKey]ast.TypeExpression { return instance.laterUse })
	}
	typ, err := g.resolveFactType(expr)
	if err != nil {
		return valType{}, false
	}
	return typ, true
}
