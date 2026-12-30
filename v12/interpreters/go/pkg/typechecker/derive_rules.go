//go:build !(js && wasm)

package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/driver"
)

// checkDeriveRules checks the derive rules of a module, whose exports are
// known, as another package would use them.
func (pc *ProgramChecker) checkDeriveRules(mod *driver.Module, packages map[string]*ast.Module) []ModuleDiagnostic {
	probe, origins, _, err := derive.RuleProbe(mod.Package, mod.AST, packages, mod.NodeOrigins)
	if err != nil || probe == nil {
		return nil // an error was reported when the rules were expanded
	}
	name := mod.Package + "$rule"
	env, impls, methods, diags := pc.buildPrelude(probe.Imports, name)
	checker := New()
	checker.SetPrelude(env, impls, methods)
	checker.importBinder = pc.blockImportBinder(name, moduleNominalTypeNames(probe))
	checker.SetNodeOrigins(origins)
	checker.packageName = name
	checker.genericLiterals = newGenericLiteralRegistry()
	found, err := checker.CheckModule(probe)
	if err != nil {
		return nil
	}
	module := &driver.Module{Package: mod.Package, AST: probe, Files: mod.Files, NodeOrigins: origins}
	var out []ModuleDiagnostic
	for _, diag := range append(diags, found...) {
		out = append(out, ModuleDiagnostic{Package: mod.Package, Files: mod.Files, Diagnostic: diag, Source: pc.hintForNode(module, diag.Node)})
	}
	return out
}

// withoutRuleEchoes leaves out what a mistake in a derive rule causes at each
// derive, when the mistake is reported at the rule.
func withoutRuleEchoes(diagnostics []ModuleDiagnostic, packages map[string]*ast.Module) []ModuleDiagnostic {
	var notes []string
	for _, diag := range diagnostics {
		for _, statement := range moduleBody(packages[diag.Package]) {
			rule, ok := statement.(*ast.DeriveRuleDefinition)
			if ok && diag.Source.Line >= rule.Span().Start.Line && diag.Source.Line <= rule.Span().End.Line {
				name := rule.InterfaceName.Name
				// The rule's own package names it without the package.
				notes = append(notes, derivedRuleNote(name), derivedRuleNote(diag.Package+"."+name))
			}
		}
	}
	if len(notes) == 0 {
		return diagnostics
	}
	kept := diagnostics[:0]
	for _, diag := range diagnostics {
		echo := false
		for _, note := range notes {
			echo = echo || strings.HasSuffix(diag.Diagnostic.Message, note)
		}
		if !echo {
			kept = append(kept, diag)
		}
	}
	return kept
}

func moduleBody(module *ast.Module) []ast.Statement {
	if module == nil {
		return nil
	}
	return module.Body
}
