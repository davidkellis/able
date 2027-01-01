package typechecker

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"able/interpreter-go/pkg/ast"
)

// clauseNameDiagnostics reports a name in a clause that starts with a capital
// letter and names no type (spec 5.2.1). It would be a variable, which matches
// every value, where the author meant a struct such as `case Green =>`. The
// names inside a struct pattern are field values and stay as they are.
func (c *Checker) clauseNameDiagnostics(env *Environment, r *clauseReachability, pattern ast.Pattern) []Diagnostic {
	switch pat := pattern.(type) {
	case *ast.ArrayPattern:
		var diags []Diagnostic
		for _, element := range pat.Elements {
			diags = append(diags, c.clauseNameDiagnostics(env, nil, element)...)
		}
		return diags
	case *ast.Identifier:
		if pat == nil || !capitalized(pat.Name) || c.identifierPatternIsSingleton(env, pat.Name) || c.typeParamInScope(pat.Name) {
			return nil
		}
		value, known := env.Lookup(pat.Name)
		if known && declaresType(env, pat.Name, value) {
			if nominal, ok := value.(StructType); !ok || unqualifiedName(nominal.StructName) == pat.Name || env.isTypeNamespace(pat.Name) {
				return nil
			}
		}
		hint := ""
		if known {
			hint = fmt.Sprintf("; to compare with the value %[1]s write `case x if x == %[1]s`", pat.Name)
		} else {
			hint = r.similarTypesHint(env, pat.Name)
		}
		return []Diagnostic{{Message: fmt.Sprintf("typechecker: `%s` names no type here%s A variable starts with a small letter", pat.Name, sentence(hint)), Node: pat}}
	}
	return nil
}

// clauseTypeNames replaces the plain name of a type in a clause (`case Circle =>`)
// by the pattern that tests for it (spec 5.2.1). A singleton struct stays: its
// name is also its value.
func (c *Checker) clauseTypeNames(env *Environment, pattern ast.Pattern) ast.Pattern {
	switch pat := pattern.(type) {
	case *ast.ArrayPattern:
		for i, element := range pat.Elements {
			pat.Elements[i] = c.clauseTypeNames(env, element)
		}
	case *ast.Identifier:
		if pat == nil || !capitalized(pat.Name) {
			return pattern
		}
		value, known := env.Lookup(pat.Name)
		switch {
		case pat.Name == "Array":
			return ast.AnyArrayPattern(pat)
		case c.typeParamInScope(pat.Name), builtinTypeNames[pat.Name] && (!known || value == nil):
			return ast.NamedTypePattern(pat, false, 0)
		case !known || !declaresType(env, pat.Name, value):
			return pattern
		}
		info, isStruct := patternCoverageStruct(value)
		if isStruct && len(info.Fields) == 0 && len(info.Positional) == 0 {
			return pattern
		}
		if nominal, ok := value.(StructType); ok && len(nominal.TypeParams) != 0 {
			return ast.NamedTypePattern(pat, true, len(nominal.Positional))
		}
		return ast.NamedTypePattern(pat, false, 0)
	}
	return pattern
}

func capitalized(name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(first)
}

func sentence(text string) string {
	if strings.HasSuffix(text, "?") {
		return text
	}
	return text + "."
}

func (r *clauseReachability) similarTypesHint(env *Environment, name string) string {
	if similar := similarTypeNames(env, nil, name); len(similar) != 0 {
		return "; did you mean `" + strings.Join(similar, "`, `") + "`?"
	}
	if hint := packageHint(env, name); hint != "" {
		return hint
	}
	if r == nil {
		return ""
	}
	var members []string
	for _, component := range r.components {
		if member, ok := structName(component); ok {
			members = append(members, member)
		}
	}
	if len(members) > 1 && len(members) < 8 {
		return "; the value is one of " + strings.Join(members, ", ")
	}
	return ""
}
