package interpreter

// dropInheritedMethodCopies removes matches that an impl of a derived
// interface only inherits from a base interface when the receiver also has a
// direct impl of that base (`impl Iterable T for Array T` and
// `impl Enumerable A for Array {}` both reach Iterable's `count`). The two
// are one implementation, not an ambiguity; the typechecker applies the same
// rule.
func (i *Interpreter) dropInheritedMethodCopies(matches []methodMatch, methodName string) []methodMatch {
	if len(matches) < 2 {
		return matches
	}
	kept := make([]methodMatch, 0, len(matches))
	for idx, match := range matches {
		entry := match.candidate.entry
		inherited := false
		if entry != nil && !implDefinesMethod(entry, methodName) {
			for other, candidate := range matches {
				otherEntry := candidate.candidate.entry
				if other == idx || otherEntry == nil || otherEntry.interfaceName == entry.interfaceName {
					continue
				}
				if i.interfaceExtendsInterface(entry.interfaceName, otherEntry.interfaceName, map[string]struct{}{}) {
					inherited = true
					break
				}
			}
		}
		if !inherited {
			kept = append(kept, match)
		}
	}
	if len(kept) == 0 {
		return matches
	}
	return kept
}
