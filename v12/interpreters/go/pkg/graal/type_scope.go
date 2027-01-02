package graal

import "able/interpreter-go/pkg/ast"

// Type spelling is package-local; emitted layouts are retained by JVM identity.
type typeScope struct {
	globals         *globalScope
	aliases         map[string]ast.TypeExpression
	aliasHomes      map[string]*pkgScope
	aliasTemplates  map[string]*aliasTemplate
	structTemplates map[string]*structTemplate
	unions          map[string]*unionLayout
	unionTemplates  map[string]*unionTemplate
	unionMethods    []unionMethodTemplate
	structMethods   []structMethodTemplate
}

var allUnions map[string]*unionLayout
var allStructs map[string]*structLayout

func currentTypes() typeScope {
	return typeScope{activeGlobals, typeAliases, aliasHomes, aliasTemplates, structTemplates, compileUnions, unionTemplates, unionMethodTemplates, structMethodTemplates}
}

func (scope typeScope) activate() {
	activeGlobals = scope.globals
	typeAliases, aliasTemplates, structTemplates = scope.aliases, scope.aliasTemplates, scope.structTemplates
	aliasHomes = scope.aliasHomes
	compileUnions, unionTemplates = scope.unions, scope.unionTemplates
	unionMethodTemplates, structMethodTemplates = scope.unionMethods, scope.structMethods
}

func emptyTypes() typeScope {
	return typeScope{aliases: map[string]ast.TypeExpression{}, aliasHomes: map[string]*pkgScope{}, aliasTemplates: map[string]*aliasTemplate{},
		structTemplates: map[string]*structTemplate{}, unions: map[string]*unionLayout{}, unionTemplates: map[string]*unionTemplate{}}
}

func enterFunctionTypes(fn *fnSig) func() {
	previous, evidence := currentTypes(), bodyEvidence
	if fn.home != nil {
		fn.home.types.activate()
	}
	bodyEvidence = receivedEvidence{fn.whereEvidence, receivedConstructors(fn.subst)}
	leaveRegion := outsideImportRegions()
	return func() {
		leaveRegion()
		previous.activate()
		bodyEvidence = evidence
	}
}

// enterParameterTypes enters the scope that spells fn's parameter types. The
// implementations stay those visible at the call: an argument converts to an
// interface parameter in the caller (§10.3.4, §13.5), whose own impls the
// declaring package does not see.
func enterParameterTypes(fn *fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string]*structLayout, map[string]*ifaceLayout, func()) {
	if fn.home == nil {
		return structs, ifaces, func() {}
	}
	previous := currentTypes()
	fn.home.types.activate()
	activeGlobals = previous.globals
	return fn.home.structs, fn.home.ifaces, previous.activate
}

// bodyEvidence holds the implementations the function being compiled received
// for its where clauses from the implementing package's scope.
var bodyEvidence receivedEvidence

type receivedEvidence struct {
	implementations []*ifaceLayout
	constructors    []*selfConstructor // constructor_parameters.go
}

func registerUnion(name string, layout *unionLayout) {
	if compileUnions != nil { // a scope without unions of its own has none
		compileUnions[name] = layout
	}
	allUnions[layout.className] = layout
}
