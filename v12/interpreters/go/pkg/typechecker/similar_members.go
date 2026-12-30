package typechecker

import (
	"slices"
	"strings"

	"able/interpreter-go/internal/spelling"
)

// similarMemberNote is an addition to a message about a missing member: names
// close to it that object does have, such as `len_bytes` for `len` on a String,
// or the right spelling of a mistyped one.
func (c *Checker) similarMemberNote(object Type, name string) string {
	if object == nil || name == "" {
		return ""
	}
	var similar []string
	note := func(candidate string) {
		if spelling.Similar(name, candidate) && !slices.Contains(similar, candidate) {
			similar = append(similar, candidate)
		}
	}
	for _, field := range memberFieldNames(object) {
		note(field)
	}
	for _, spec := range c.methodSets {
		if !hasSimilarName(spec.Methods, name) {
			continue
		}
		if _, _, matched := matchMethodTarget(object, spec.Target, spec.TypeParams); !matched {
			continue
		}
		for method, fn := range spec.Methods {
			private := spec.Package != "" && fn.Definition != nil && fn.Definition.IsPrivate
			if !spec.TypeQualified[method] && !private {
				note(method)
			}
		}
	}
	for _, spec := range c.implementations {
		if spec.ImplName != "" || !hasSimilarName(spec.Methods, name) && !hasSimilarName(spec.Interface.DefaultMethods, name) {
			continue
		}
		if _, _, matched := matchMethodTarget(object, spec.Target, spec.TypeParams); !matched {
			continue
		}
		for _, method := range slices.Concat(sortedNames(spec.Methods), sortedNames(spec.Interface.DefaultMethods)) {
			if spelling.Similar(name, method) {
				if _, _, found, _ := c.lookupMethodInImplementations(object, method, true); found {
					note(method)
				}
			}
		}
	}
	if len(similar) == 0 || len(similar) > 4 {
		return ""
	}
	slices.Sort(similar)
	return "; did you mean " + strings.Join(similar, ", ") + "?"
}

func memberFieldNames(object Type) []string {
	switch t := object.(type) {
	case StructType:
		return sortedNames(t.Fields)
	case StructInstanceType:
		return sortedNames(t.Fields)
	case AppliedType:
		return memberFieldNames(t.Base)
	}
	return nil
}

func sortedNames[V any](members map[string]V) []string {
	names := make([]string, 0, len(members))
	for name := range members {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func hasSimilarName[V any](members map[string]V, name string) bool {
	for member := range members {
		if spelling.Similar(name, member) {
			return true
		}
	}
	return false
}
