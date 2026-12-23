package graal

import (
	"maps"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitDynImport(stmt *ast.DynImportStatement) error {
	if err := g.bindDynImport(stmt); err != nil {
		return err
	}
	scope := strings.SplitN(g.foreignAdapterScope(), "\n", 2)[0]
	g.a.invokeDynamicIndex(g.a.pool.dynamicImportIndex(scope, joinPath(stmt.PackagePath)), "()V")
	return nil
}

// Lexical resolution gives each import alias its own identity. Namespace calls
// use the same typed invokedynamic path as selective imports.
func (g *gen) dynFunctionBinding(callee ast.Expression) (dynBinding, bool) {
	switch target := callee.(type) {
	case *ast.Identifier:
		if binding, found := g.dynamicConstructorBinding(target.Name); found {
			return binding, true
		}
		binding, found := g.dynNames[target.Name]
		if !found {
			if fn := g.fns[target.Name]; fn != nil && fn.importedProducer != nil {
				return dynBinding{pkg: dynamicProducerPackage + fn.importedProducer.identity, method: fn.importedProducer.name}, true
			}
			if fn := g.localDynamicFunction(callee); fn != nil {
				return dynBinding{pkg: dynamicLocalPackage, method: fn.jvm}, true
			}
		}
		return binding, found && binding.method != ""
	case *ast.MemberAccessExpression:
		owner, ok := target.Object.(*ast.Identifier)
		member, named := target.Member.(*ast.Identifier)
		if !ok || !named || target.Safe {
			return dynBinding{}, false
		}
		binding, found := g.dynNames[owner.Name]
		if !found || binding.method != "" {
			return dynBinding{}, false
		}
		binding.method = member.Name
		return binding, true
	}
	return dynBinding{}, false
}

func (g *gen) bindModuleDynImports() error {
	if activeGlobals != nil {
		for _, name := range activeGlobals.evalBindings {
			if g.fns[name] == nil && g.generics[name] == nil {
				g.dynNames[name] = dynBinding{pkg: dynamicLocalPackage, method: name}
			}
		}
	}
	if activeGlobals != nil && activeGlobals.init != nil && activeGlobals.init.Body != nil {
		for _, statement := range activeGlobals.init.Body.Body {
			if declaration, ok := statement.(*ast.DynImportStatement); ok {
				if err := g.bindDynImport(declaration); err != nil {
					return err
				}
			}
		}
	}
	if g.fn != nil {
		for name, binding := range g.fn.dynImports {
			g.dynNames[name] = binding
		}
	}
	return nil
}

func (g *gen) capturedDynImports() map[string]dynBinding {
	return maps.Clone(g.dynNames)
}
