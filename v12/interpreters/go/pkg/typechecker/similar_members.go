package typechecker

import (
	"slices"
	"strings"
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
		if similarNames(name, candidate) && !slices.Contains(similar, candidate) {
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
			if similarNames(name, method) {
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
		if similarNames(name, member) {
			return true
		}
	}
	return false
}

// similarNames reports a longer or shorter form (`len`, `len_bytes`) or a
// likely misspelling.
func similarNames(written, member string) bool {
	if written == member {
		return false
	}
	if strings.HasPrefix(member, written+"_") || strings.HasPrefix(written, member+"_") {
		return true
	}
	if strings.EqualFold(strings.ReplaceAll(written, "_", ""), strings.ReplaceAll(member, "_", "")) {
		return true // toUpper, to_upper
	}
	allowed := 0
	switch length := min(len(written), len(member)); {
	case length >= 8:
		allowed = 2
	case length >= 4:
		allowed = 1
	}
	return allowed > 0 && editDistanceWithin(written, member, allowed)
}

// editDistanceWithin reports whether at most limit letters must be inserted,
// removed, replaced or swapped with their neighbour to turn a into b.
func editDistanceWithin(a, b string, limit int) bool {
	if len(a)-len(b) > limit || len(b)-len(a) > limit {
		return false
	}
	before, last := make([]int, len(b)+1), make([]int, len(b)+1)
	for j := range last {
		last[j] = j
	}
	for i := 1; i <= len(a); i++ {
		row := make([]int, len(b)+1)
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			row[j] = min(last[j]+1, row[j-1]+1, last[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], before[j-2]+1)
			}
		}
		before, last = last, row
	}
	return last[len(b)] <= limit
}
