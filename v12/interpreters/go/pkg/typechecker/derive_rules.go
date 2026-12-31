//go:build !(js && wasm)

package typechecker

import (
	"regexp"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/shadow"
)

// checkDeriveRules checks the derive rules of a module, whose exports are
// known, as another package would use them.
func (pc *ProgramChecker) checkDeriveRules(mod *driver.Module, packages map[string]*ast.Module) []ModuleDiagnostic {
	probe, origins, _, err := derive.RuleProbe(mod.Package, mod.AST, packages, mod.NodeOrigins)
	if err != nil || probe == nil {
		return nil // an error was reported when the rules were expanded
	}
	name := mod.Package + "$rule"
	env, impls, methods, diags := pc.buildPrelude(probe.Imports, name, nil)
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
		// The struct of the probe is that of the rule.
		diag.Message = probeTarget.ReplaceAllString(shadow.SourceName(diag.Message), "$1 ")
		out = append(out, ModuleDiagnostic{Package: mod.Package, Files: mod.Files, Diagnostic: diag, Source: pc.hintForNode(module, diag.Node)})
	}
	for _, diag := range out {
		for _, statement := range mod.AST.Body {
			rule, ok := statement.(*ast.DeriveRuleDefinition)
			if ok && diag.Source.Line >= rule.Span().Start.Line && diag.Source.Line <= rule.Span().End.Line {
				name := rule.InterfaceName.Name
				// The rule's own package names it without the package.
				pc.brokenRules = append(pc.brokenRules, derivedRuleNote(name), derivedRuleNote(mod.Package+"."+name))
			}
		}
	}
	return out
}

var probeTarget = regexp.MustCompile(`(impl \S.* for \w+) _ `)

// withoutRuleEchoes leaves out what a mistake in a derive rule causes at each
// derive, when the mistake is reported at the rule.
func (pc *ProgramChecker) withoutRuleEchoes(diagnostics []ModuleDiagnostic) []ModuleDiagnostic {
	if len(pc.brokenRules) == 0 {
		return diagnostics
	}
	kept := diagnostics[:0]
	for _, diag := range diagnostics {
		message := diag.Diagnostic.Message
		impl, _ := diag.Diagnostic.Node.(*ast.ImplementationDefinition)
		if impl != nil && impl.Derived && impl.DerivedRule != "" && !strings.Contains(message, "cannot derive") {
			message += derivedRuleNote(impl.DerivedRule)
		}
		echo := false
		for _, note := range pc.brokenRules {
			echo = echo || strings.HasSuffix(message, note)
		}
		if !echo {
			kept = append(kept, diag)
		}
	}
	return kept
}
