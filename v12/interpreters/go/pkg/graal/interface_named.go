package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Imports share this declaration identity, including its concrete generic
// instantiations. Its dictionaries never enter implicit implementation lookup.
type namedImplementation struct {
	definition   *ast.ImplementationDefinition
	dictionaries map[string]*ifaceLayout
	template     *interfaceImplTemplate
	i32Ranges    *interfaceImplTemplate // of its copy for i32 ranges, if the target is `Range T`
}

func (impl *namedImplementation) setTemplate(template *interfaceImplTemplate) {
	if template.definition.I32Range {
		impl.i32Ranges = template
	} else {
		impl.template = template
	}
}

func noteNamedImplementation(filename string, module *ast.Module, impl *ast.ImplementationDefinition) error {
	if impl.ImplName == nil {
		return nil
	}
	name := impl.ImplName.Name
	if impl.I32Range && activeGlobals.namedImpls[name] != nil {
		return nil // one name for both
	}
	if namedImplementationNameTaken(activeGlobals, module, name, impl) {
		return fmt.Errorf("%s:%d: named implementation %s conflicts with an existing name", filename, lineOf(impl), name)
	}
	if activeGlobals.home != nil && namedImplementationTypeTaken(activeGlobals.home, name) {
		return fmt.Errorf("%s:%d: named implementation %s conflicts with an imported name", filename, lineOf(impl), name)
	}
	if activeGlobals.namedImpls == nil {
		activeGlobals.namedImpls = map[string]*namedImplementation{}
	}
	activeGlobals.namedImpls[name] = &namedImplementation{definition: impl, dictionaries: map[string]*ifaceLayout{}}
	return nil
}

func namedImplementationNameTaken(globals *globalScope, module *ast.Module, name string, own *ast.ImplementationDefinition) bool {
	if globals != nil && (globals.namedImpls[name] != nil || globals.byName[name] != nil || globals.functionNames[name]) {
		return true
	}
	if module == nil {
		return false
	}
	for _, statement := range module.Body {
		var id *ast.Identifier
		switch def := statement.(type) {
		case *ast.StructDefinition:
			id = def.ID
		case *ast.UnionDefinition:
			id = def.ID
		case *ast.InterfaceDefinition:
			id = def.ID
		case *ast.TypeAliasDefinition:
			id = def.ID
		case *ast.ImplementationDefinition:
			// A constructor's implementation is registered in its completed form.
			if (own == nil || def.ImplName != own.ImplName) && !def.I32Range {
				id = def.ImplName
			}
		}
		if id != nil && id.Name == name {
			return true
		}
	}
	return false
}

func importNamedImplementation(dst *pkgScope, impl *namedImplementation, local string) error {
	globals := dst.types.globals
	if globals != nil && globals.namedImpls[local] == impl {
		return nil
	}
	if globals == nil || namedImplementationNameTaken(globals, dst.ast, local, nil) ||
		namedImplementationTypeTaken(dst, local) {
		return fmt.Errorf("%s: imported named implementation %s conflicts with an existing name", dst.full, local)
	}
	if globals.namedImpls == nil {
		globals.namedImpls = map[string]*namedImplementation{}
	}
	globals.namedImpls[local] = impl
	return nil
}

func namedImplementationTypeTaken(scope *pkgScope, name string) bool {
	return scope.structs[name] != nil || scope.ifaces[name] != nil || scope.fnByName[name] != nil || scope.generics[name] != nil ||
		scope.types.aliases[name] != nil || scope.types.aliasTemplates[name] != nil || scope.types.structTemplates[name] != nil ||
		scope.types.unions[name] != nil || scope.types.unionTemplates[name] != nil || scope.aliases[name] != nil
}

func validateNamedImplementationImports(scope *pkgScope) error {
	for name := range scope.types.globals.namedImpls {
		if namedImplementationTypeTaken(scope, name) {
			return fmt.Errorf("%s: imported named implementation %s conflicts with an existing name", scope.full, name)
		}
	}
	return nil
}

func exportNamedImplementations(dst, src *pkgScope, prefix string, own map[string]bool) error {
	if src.types.globals == nil {
		return nil
	}
	for name, impl := range src.types.globals.namedImpls {
		if !src.private[name] && !own[name] && !strings.Contains(name, ".") {
			if err := importNamedImplementation(dst, impl, prefix+name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *gen) namedImplementationNamespace(expr ast.Expression) (*namedImplementation, bool, error) {
	if id, ok := expr.(*ast.Identifier); ok {
		if _, local := g.lookupBinding(id.Name); local {
			return nil, false, nil
		}
		if activeGlobals != nil && activeGlobals.namedImpls[id.Name] != nil {
			return activeGlobals.namedImpls[id.Name], true, nil
		}
		return nil, false, nil
	}
	member, ok := expr.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, false, nil
	}
	id, ok := member.Object.(*ast.Identifier)
	name, named := member.Member.(*ast.Identifier)
	if !ok || !named || g.aliases[id.Name] == nil {
		return nil, false, nil
	}
	pkg := g.aliases[id.Name]
	if pkg.types.globals == nil || pkg.types.globals.namedImpls[name.Name] == nil {
		return nil, false, nil
	}
	if pkg.private[name.Name] {
		return nil, true, g.fail(expr, "%s is private in %s", name.Name, pkg.full)
	}
	return pkg.types.globals.namedImpls[name.Name], true, nil
}

func (g *gen) namedImplementationDictionary(impl *namedImplementation, args []ast.Expression, at ast.Node) (*ifaceLayout, error) {
	var evidence valType
	if len(impl.definition.GenericParams) > 0 {
		if len(args) > 0 {
			var err error
			evidence, err = g.inferType(args[0])
			if err != nil {
				return nil, err
			}
		} else if g.hinted && g.hint.kind == kindFunc && len(functionShape(g.hint).params) > 0 {
			evidence = functionShape(g.hint).params[0]
		} else {
			return nil, g.fail(at, "generic named implementation needs receiver type evidence")
		}
		evidence = namedPrerequisiteEvidence(impl, evidence)
		if err := ensureNamedImplementation(impl, evidence, g.structs); err != nil {
			return nil, err
		}
	}
	var selected *ifaceLayout
	for _, dictionary := range impl.dictionaries {
		if evidence.kind != kindVoid && (!unionTargetServes(implementationTarget(dictionary), evidence) || !implementationEvidenceAllows(evidence, dictionary)) {
			continue
		}
		if selected != nil {
			return nil, g.fail(at, "named implementation target is ambiguous")
		}
		selected = dictionary
	}
	if selected == nil {
		return nil, g.fail(at, "named implementation has no matching target")
	}
	return selected, nil
}

// A named implementation cannot satisfy its own prerequisites, including
// when the caller already holds that implementation as captured evidence.
func namedPrerequisiteEvidence(impl *namedImplementation, value valType) valType {
	if impl.template == nil {
		return value
	}
	for index, dictionary := range value.dictionaries {
		if dictionary.implementation != nil && dictionary.implementation.family == impl.template {
			remaining := append([]*ifaceLayout(nil), value.dictionaries[:index]...)
			value.dictionaries = append(remaining, value.dictionaries[index+1:]...)
			break
		}
	}
	return value
}
