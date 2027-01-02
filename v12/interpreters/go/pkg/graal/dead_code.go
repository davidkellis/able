package graal

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// Dead code pruning: a compiled program lowers only the kernel and stdlib
// functions and methods its entry points can reach, not everything its imports
// declare. The program's own packages are lowered whole (libraryPackage).
//
// Reachability is by name, which keeps it independent of the lowering
// decisions: every declaration is still collected, typed and visible to the
// lowering exactly as before; only the emission of a body nobody can call is
// skipped. A function or method is reachable when its name occurs in a
// reachable body (as a call, a UFCS or member call, a function value or any
// other identifier), when an operator in a reachable body names it through its
// interface, or when the runtime calls it implicitly (alwaysReachableNames).
// The roots are the program's own packages, every top-level statement of
// every loaded package (package bindings and their initializers, test
// registrations), the import selectors (renamed imports) and synthesized
// functions.
//
// A method with a receiver on a struct declared outside the kernel and
// able.core is reachable only when the struct's name is reachable too; the
// kernel's and able.core's types (Range, String, Array, Ordering, IteratorEnd,
// runtime errors) are constructed by the runtime and stay live.
//
// Code that other code can call at run time (runtime-defined code, the helpers
// it requests, and programs that use dyn or dynimport) keeps an entry for every
// pruned function; its body is compiled when it is first called (late_bodies.go).
// In a program without dynamic code, a pruned body that lowered Program code still references is an
// analysis miss: the compile then starts again without pruning, or fails
// under ABLE_GRAAL_PRUNE=strict. Interface views and struct classes may keep
// naming pruned bodies; they are reached only through a pruned name or a
// struct no reachable code constructs.
//
// ABLE_GRAAL_PRUNE=off lowers everything (for comparison and debugging);
// ABLE_GRAAL_PRUNE=strict reports a miss as a compile error instead of
// falling back; ABLE_GRAAL_PRUNE=late leaves out every library body, to test
// that a body compiled at its first call behaves as one compiled in advance;
// ABLE_GRAAL_PRUNE=open does not close a program (closed_program.go), so that
// its jar keeps what nothing calls; ABLE_GRAAL_PRUNE_DEBUG=1 prints what was pruned.

// alwaysReachableNames are the methods the runtime or the lowering of
// ordinary syntax calls without naming them in source: Display for printing
// and interpolation, Error/ExitStatus for failure reporting, PartialEq/Eq,
// PartialOrd/Ord and Hash/Hasher for comparisons and kernel collections,
// Iterable/Iterator for `for` loops, Index/IndexMut for `[]`, Range for `..`,
// Apply for calls of values, Awaitable for `await`, Clone and Default.
var alwaysReachableNames = []string{
	"main",
	"to_string",
	"message", "cause", "exit_code",
	"eq", "ne", "partial_cmp", "cmp", "lt", "le", "gt", "ge",
	"hash", "finish",
	"iterator", "next", "close", "each", "size",
	"get", "set",
	"inclusive_range", "exclusive_range",
	"apply",
	"with_capacity", "raw_for_each", // map literals and their spreads
	"push", "wake", "cancel", // awaiting collections
	"is_ready", "register", "commit", "is_default",
	"clone", "default", "new",
}

type deadCodePlan struct {
	gated     map[string]bool // struct names declared outside the kernel and able.core
	declared  map[string]bool // function and method names declared in source
	reachable map[string]bool
	pruned    map[string]bool // JVM names of functions whose bodies were not lowered
	// elsewhere records Program methods named by class files other than
	// Program (views, struct classes, lambdas, spawn tasks), for debugging.
	elsewhere map[string]bool
	program   *constPool
	whole     map[string]bool // packages whose bodies are all lowered
	late      *lateBodies     // entries of pruned functions; nil without dynamic code
	libraries []*linkedLibrary
	unit      bool // loaded at run time
	// inLibraries says that they have all library packages of the program, and
	// implements that another package of it has implementations.
	inLibraries, implements bool
	evaluated               *linkedLibrary  // the program of the package, for an evaluation that declares nothing
	wanted                  map[string]bool // functions that code of its jar calls and no program has
	open                    openFieldUse
	demand                  demandPlan
}

func (p *deadCodePlan) noteReference(pool *constPool, name string) {
	if pool == p.program {
		return
	}
	if p.elsewhere == nil {
		p.elsewhere = map[string]bool{}
	}
	p.elsewhere[name] = true
}

// activeDeadCode is the plan of the program being compiled; nil lowers
// everything.
var activeDeadCode *deadCodePlan

// deadCodeDisabled forces a full lowering (the fallback after a miss).
var deadCodeDisabled bool

type deadCodeMissError struct{ names []string }

func (e *deadCodeMissError) Error() string {
	return fmt.Sprintf("dead code pruning dropped functions the program references: %s (set ABLE_GRAAL_PRUNE=off to lower everything)", strings.Join(e.names, ", "))
}

func deadCodeMode() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("ABLE_GRAAL_PRUNE")))
}

func deadCodeDebug() bool { return os.Getenv("ABLE_GRAAL_PRUNE_DEBUG") != "" }

// withDeadCodeFallback runs compile with pruning; when the pruned lowering
// references a body it dropped, it compiles again lowering everything.
func withDeadCodeFallback(compile func() ([]byte, error)) ([]byte, error) {
	restore := rememberCompilation()
	body, err := compile()
	var differs *linkedClassError
	if errors.As(err, &differs) {
		noteReuse("not linking: %v", differs)
		if deadCodeDebug() {
			fmt.Fprintf(os.Stderr, "ablegraal: not linking: %v\n", differs)
		}
		restore()
		previous := linkingDisabled
		linkingDisabled = true
		defer func() { linkingDisabled = previous }()
		body, err = compile()
	}
	var miss *deadCodeMissError
	if !errors.As(err, &miss) {
		return body, err
	}
	if deadCodeMode() == "strict" {
		return nil, err
	}
	if deadCodeDebug() {
		fmt.Fprintf(os.Stderr, "ablegraal: pruning fallback: %s\n", strings.Join(miss.names, ", "))
	}
	disabled, previous := linkingDisabled, deadCodeDisabled
	restore()
	linkingDisabled, deadCodeDisabled = disabled, true
	defer func() { deadCodeDisabled = previous }()
	return compile()
}

// planProgramDeadCode plans a loaded program from its parsed modules, before
// lowering changes them.
func planProgramDeadCode(program *driver.Program, dynamicSource ...bool) *deadCodePlan {
	var parsed []deadCodeModule
	for _, mod := range program.Modules {
		if mod != nil && mod.AST != nil {
			parsed = append(parsed, deadCodeModule{full: mod.Package, ast: mod.AST,
				dynamicEntry: runtimeSourceFlag(dynamicSource) && mod == program.Entry})
		}
	}
	return planDeadCode(parsed, nil)
}

// activateDeadCode completes the plan from the lowered packages and makes it
// the active one until the returned function runs.
func activateDeadCode(source *deadCodePlan, order []*pkgScope) func() {
	if source == nil {
		return func() {}
	}
	modules := make([]deadCodeModule, 0, len(order))
	for _, scope := range order {
		modules = append(modules, deadCodeModule{full: scope.full, ast: scope.ast, dynamicEntry: scope.dynamicSource})
	}
	activeDeadCode = planDeadCode(modules, source)
	return func() { activeDeadCode = nil }
}

// lowered selects the functions whose bodies are emitted.
func (p *deadCodePlan) lowered(fns []*fnSig) []*fnSig {
	kept := make([]*fnSig, 0, len(fns))
	for _, fn := range fns {
		if fn.generic || p.lowers(fn) {
			kept = append(kept, fn)
		}
	}
	return kept
}

// programPool records the Program class's constant pool, whose references
// check verifies.
func (p *deadCodePlan) programPool(pool *constPool) *constPool {
	if p != nil {
		p.program = pool
	}
	return pool
}

// deadCodeModule is one package of the program being planned.
type deadCodeModule struct {
	full         string
	ast          *ast.Module
	dynamicEntry bool // runtime-defined, or loaded by dynimport
}

type deadCodeDecl struct {
	node  ast.Node
	owner string // the struct whose method this is; "" when not gated by a type
}

// libraryPackage reports the kernel and stdlib packages. The program's own
// packages are lowered whole: lowering reports their errors (ablegraal does
// not type-check by default) and host code may link to their functions by
// name. A request for one more function of a compiled program (narrowRequest)
// needs neither.
func libraryPackage(full string) bool {
	return full == "able" || strings.HasPrefix(full, "able.")
}

// alwaysLiveTypePackage reports packages whose types the runtime and the
// lowering construct without naming them (Range, String, Array, Ordering,
// IteratorEnd, runtime errors): their methods are gated by name only.
func alwaysLiveTypePackage(full string) bool {
	return full == kernelPackage || strings.HasPrefix(full, "able.core.")
}

// planDeadCode computes the reachable names of a statically compiled program
// from its package modules. It returns nil when the program must be lowered
// whole.
//
// A method of a struct declared outside the kernel and able.core is reachable
// only when the struct's name is too: a struct value exists only where some
// reachable code names the struct (a literal, a static call, a signature or
// annotation, `Self` inside one of its reachable methods).
//
// The lowering resolves bindings in place (renaming shadowing locals) and keeps
// rewritten copies of some syntax in side tables, so the plan is made twice:
// from the parsed modules before lowering (seed nil) and again, seeded with
// that result, from the lowered modules, whose synthesized functions are
// roots.
func planDeadCode(modules []deadCodeModule, seed *deadCodePlan) *deadCodePlan {
	mode := deadCodeMode()
	if deadCodeDisabled || mode == "off" || mode == "0" || mode == "false" {
		return nil
	}
	dynamic := compilingDynamicRuntimeCode()
	plan := &deadCodePlan{reachable: map[string]bool{}, pruned: map[string]bool{}, gated: map[string]bool{}, whole: map[string]bool{}}
	for _, module := range modules {
		if module.dynamicEntry {
			dynamic = true
		}
		if !narrowRequest() && (module.dynamicEntry || !libraryPackage(module.full)) {
			plan.whole[module.full] = true
		}
	}
	for _, module := range modules {
		if module.ast == nil || alwaysLiveTypePackage(module.full) {
			continue
		}
		for _, stmt := range module.ast.Body {
			if def, ok := stmt.(*ast.StructDefinition); ok && def.ID != nil {
				plan.gated[def.ID.Name] = true
			}
		}
	}
	for _, module := range modules {
		if module.ast == nil || !alwaysLiveTypePackage(module.full) {
			continue
		}
		for _, stmt := range module.ast.Body {
			if def, ok := stmt.(*ast.StructDefinition); ok && def.ID != nil {
				delete(plan.gated, def.ID.Name) // a same-named kernel type stays live
			}
		}
	}
	if plan.useLibraries(modules, dynamic); plan.inLibraries {
		modules = slices.DeleteFunc(slices.Clone(modules), func(module deadCodeModule) bool { return libraryPackage(module.full) })
	}
	decls := map[string][]deadCodeDecl{}
	aliases := map[string][]ast.Node{}
	var roots []ast.Node
	for _, module := range modules {
		if module.ast == nil {
			continue
		}
		if plan.whole[module.full] {
			roots = append(roots, module.ast) // lowered whole
		}
		for _, imp := range module.ast.Imports {
			if imp != nil {
				// Selected and renamed imports name their originals.
				roots = append(roots, imp)
			}
		}
		for _, stmt := range module.ast.Body {
			switch n := stmt.(type) {
			case *ast.DynImportStatement:
				dynamic = true
			case *ast.FunctionDefinition:
				if n.ID != nil && (strings.HasPrefix(n.ID.Name, "$") || strings.HasPrefix(n.ID.Name, "__able")) {
					// Synthesized (package initialization) or lowering helpers:
					// always lowered, so their bodies are roots.
					roots = append(roots, n)
				}
				addDeadCodeDecl(decls, n.ID, n, "")
			case *ast.MethodsDefinition:
				owner := plan.gatedOwner(n.TargetType)
				for _, def := range n.Definitions {
					addDeadCodeDecl(decls, def.ID, def, instanceOwner(def, owner))
				}
			case *ast.ImplementationDefinition:
				owner := plan.gatedOwner(n.TargetType)
				for _, def := range n.Definitions {
					addDeadCodeDecl(decls, def.ID, def, instanceOwner(def, owner))
				}
			case *ast.InterfaceDefinition:
				for _, sig := range n.Signatures {
					if sig != nil && sig.DefaultImpl != nil {
						addDeadCodeDecl(decls, sig.Name, sig, "")
					}
				}
			case *ast.TypeAliasDefinition:
				if n.ID != nil {
					aliases[n.ID.Name] = append(aliases[n.ID.Name], n)
				}
			case *ast.ExternFunctionBody:
				if n.Signature != nil {
					addDeadCodeDecl(decls, n.Signature.ID, n.Signature, "")
				}
			case *ast.ImportStatement:
				// Selected and renamed imports name their originals.
				roots = append(roots, n)
			case *ast.StructDefinition, *ast.UnionDefinition, *ast.PreludeStatement:
				// Declarations: reachable through their names.
			default:
				if stmt != nil {
					roots = append(roots, stmt)
				}
			}
		}
	}
	plan.declared = make(map[string]bool, len(decls))
	for name := range decls {
		plan.declared[name] = true
	}
	var pending []string
	why := map[string]string{}
	current := "(root)"
	mark := func(name string) {
		if name != "" && !plan.reachable[name] {
			plan.reachable[name] = true
			why[name] = current
			pending = append(pending, name)
		}
	}
	scan := func(node ast.Node) {
		ast.Walk(node, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.Identifier:
				if v.Name == "dyn" {
					dynamic = true
				}
				mark(v.Name)
				mark(builtinFunctionValue(v.Name))
			case *ast.DynImportStatement:
				dynamic = true
			case *ast.BinaryExpression:
				if protocol, ok := binaryProtocol(v.Operator); ok {
					mark(protocol.method)
				}
			case *ast.UnaryExpression:
				mark("neg")
				mark("not")
			case *ast.AssignmentExpression:
				op := strings.TrimSuffix(string(v.Operator), "=")
				if protocol, ok := binaryProtocol(op); ok {
					mark(protocol.method)
				}
			}
			return true
		})
	}
	current = "(runtime)"
	for _, name := range alwaysReachableNames {
		if name != "main" || !narrowRequest() {
			mark(name)
		}
	}
	current = "(request)"
	for _, name := range requestedNames() {
		mark(name)
	}
	if seed != nil {
		current = "(source)"
		for name := range seed.reachable {
			mark(name)
		}
		for name := range seed.declared {
			plan.declared[name] = true
		}
	}
	current = "(root)"
	for _, root := range roots {
		scan(root)
	}
	scanned := map[ast.Node]bool{}
	visit := func(decl deadCodeDecl) {
		if !scanned[decl.node] && (decl.owner == "" || plan.reachable[decl.owner]) {
			scanned[decl.node] = true
			scan(decl.node)
		}
	}
	waiting := map[string][]deadCodeDecl{}
	for len(pending) > 0 {
		name := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		current = name
		for _, decl := range decls[name] {
			if decl.owner != "" && !plan.reachable[decl.owner] {
				waiting[decl.owner] = append(waiting[decl.owner], decl)
				continue
			}
			visit(decl)
		}
		for _, decl := range waiting[name] {
			visit(decl)
		}
		delete(waiting, name)
		for _, alias := range aliases[name] {
			scan(alias)
		}
	}
	if names := os.Getenv("ABLE_GRAAL_PRUNE_WHY"); names != "" {
		for _, name := range strings.Split(names, ",") {
			chain := []string{name}
			for at := name; why[at] != "" && len(chain) < 40; at = why[at] {
				chain = append(chain, why[at])
			}
			fmt.Fprintf(os.Stderr, "ablegraal: reachable %s\n", strings.Join(chain, " <- "))
		}
	}
	if nativeImage {
		dynamic = false // The closed build finds whether main reaches it, and where.
	}
	if dynamic || mode == "late" || seed != nil && seed.late != nil {
		plan.late = &lateBodies{}
		if plan.libraries == nil {
			plan.libraries = activeLinkedLibraries()
		}
	}
	return plan
}

// gatedOwner names the struct a methods or impl block targets when its
// methods are gated by that struct's reachability.
func (p *deadCodePlan) gatedOwner(target ast.TypeExpression) string {
	for {
		switch t := target.(type) {
		case *ast.GenericTypeExpression:
			target = t.Base
			continue
		case *ast.SimpleTypeExpression:
			if t.Name != nil && p.gated[t.Name.Name] {
				return t.Name.Name
			}
		}
		return ""
	}
}

// instanceOwner gates only methods that take a receiver: a static method
// (a constructor, `Default.default`, a call through a named impl) runs without
// any value of its type.
func instanceOwner(def *ast.FunctionDefinition, owner string) string {
	if owner == "" || def == nil || !receiverMethod(def, owner) {
		return ""
	}
	return owner
}

// receiverMethod follows spec 9.3: `fn #name` or a first parameter typed Self
// (written Self or the target type's name).
func receiverMethod(def *ast.FunctionDefinition, target string) bool {
	if def.IsMethodShorthand || def.SelfByType {
		return true
	}
	if len(def.Params) == 0 || def.Params[0] == nil {
		return false
	}
	typ := def.Params[0].ParamType
	for {
		generic, ok := typ.(*ast.GenericTypeExpression)
		if !ok {
			break
		}
		typ = generic.Base
	}
	simple, ok := typ.(*ast.SimpleTypeExpression)
	return ok && simple.Name != nil && (simple.Name.Name == "Self" || simple.Name.Name == target)
}

func addDeadCodeDecl(decls map[string][]deadCodeDecl, id *ast.Identifier, node ast.Node, owner string) {
	if id != nil {
		decls[id.Name] = append(decls[id.Name], deadCodeDecl{node: node, owner: owner})
	}
}

// compilingDynamicRuntimeCode reports compiles the runtime asks for: their
// callers link to declarations by name at run time.
func compilingDynamicRuntimeCode() bool {
	return len(incomingScopedProgram) != 0 || incomingDynamicGeneric != nil || len(incomingInterfaceDemands) != 0 || incomingDynamicTypeImports != nil
}

// lowers reports whether fn's body is emitted.
func (p *deadCodePlan) lowers(fn *fnSig) bool {
	lowers := p.selects(fn)
	if lowers && p.keepsEntries() {
		p.late.lowered = append(p.late.lowered, fn)
	}
	return lowers
}

func (p *deadCodePlan) selects(fn *fnSig) bool {
	if p == nil || fn == nil || fn.fn == nil || fn.fn.ID == nil {
		return true
	}
	if fn.jvm == "able_main" && !narrowRequest() || fn.exportedEntry || fn.home == nil || p.whole[fn.home.full] {
		return true
	}
	if p.keepsEntries() && lateTarget(fn) {
		return true
	}
	if p.leavesOutLibrary() {
		if p.wanted[fn.jvm] {
			return true
		}
		if fn.extern != nil || !packageInitializer(fn) {
			p.late.add(fn) // until code of the jar calls it
			return false
		}
	}
	if p.links(fn) || p.keepsEntries() && fn.onDemand {
		p.pruned[fn.jvm] = true
		p.late.add(fn)
		return false
	}
	if p.keepsEntries() && fn.extern != nil {
		return true // host code keeps its state in one class
	}
	name := fn.fn.ID.Name
	if strings.HasPrefix(name, "$") || strings.HasPrefix(name, "__able") || strings.HasPrefix(fn.name, "$") {
		return true
	}
	if fn.home != nil && fn.home.types.globals != nil && fn.fn == fn.home.types.globals.init {
		return true
	}
	if !p.declared[name] {
		return true // synthesized by the lowering (adapters, explicit impl entries)
	}
	if p.reachable[name] && p.ownerReachable(fn) && !(p.keepsEntries() && deadCodeMode() == "late") {
		return p.keepsEntries() || !p.demand.hold(fn, true)
	}
	if !p.keepsEntries() && !p.demand.hold(fn, false) {
		delete(p.pruned, fn.jvm)
		return true
	}
	p.pruned[fn.jvm] = true
	p.late.add(fn)
	if os.Getenv("ABLE_GRAAL_PRUNE_DEBUG") == "3" {
		fmt.Fprintf(os.Stderr, "ablegraal:   prune %s name=%s self=%v/%s reachable=%v\n", fn.jvm, name, fn.self.kind, fn.self.class, p.reachable[name])
	}
	return false
}

// ownerReachable reports whether the struct a method belongs to can have
// values.
func (p *deadCodePlan) ownerReachable(fn *fnSig) bool {
	if fn.self.kind != kindStruct {
		return true
	}
	layout := allStructs[fn.self.class]
	if layout == nil {
		return true
	}
	name := deadCodeStructName(layout)
	return !p.gated[name] || p.reachable[name] || !receiverMethod(fn.fn, name)
}

func deadCodeStructName(layout *structLayout) string {
	name := layout.name
	if layout.template != nil {
		name = layout.template.name
	}
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		name = name[dot+1:]
	}
	return name
}

// check fails the compile when lowered code references a pruned body.
func (p *deadCodePlan) check(pool *constPool) error {
	if p == nil {
		return nil
	}
	var missing []string
	prefix := programClass + "."
	for key := range pool.meth {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		name := key[len(prefix):]
		if paren := strings.IndexByte(name, '('); paren >= 0 {
			name = name[:paren]
		}
		if p.pruned[name] && !p.late.has(name) {
			missing = append(missing, name)
		}
	}
	if p.late != nil {
		for name := range p.elsewhere {
			if p.pruned[name] && !p.late.has(name) {
				missing = append(missing, name)
			}
		}
	}
	missing = append(missing, p.missedOpenFields()...)
	if len(missing) == 0 {
		if deadCodeDebug() {
			var dangling []string
			for name := range p.elsewhere {
				if p.pruned[name] {
					dangling = append(dangling, name)
				}
			}
			sort.Strings(dangling)
			fmt.Fprintf(os.Stderr, "ablegraal: pruned %d function bodies; %d named only by dispatch classes\n", len(p.pruned), len(dangling))
			if os.Getenv("ABLE_GRAAL_PRUNE_DEBUG") == "2" {
				for _, name := range dangling {
					fmt.Fprintf(os.Stderr, "ablegraal:   dangling %s\n", name)
				}
			}
		}
		return nil
	}
	sort.Strings(missing)
	return &deadCodeMissError{names: missing}
}
