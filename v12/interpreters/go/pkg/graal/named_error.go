package graal

import "able/interpreter-go/pkg/ast"

// namedErrorInterface is the interface that named implementations of Error
// implement. Error itself is a JVM interface of the value's class, so a value
// has one implementation of it, the unnamed one.
func namedErrorInterface() *ifaceLayout {
	if kernelHashScope == nil {
		return nil
	}
	return kernelHashScope.ifaces["NamedError"]
}

func namedErrorClass() string {
	if named := namedErrorInterface(); named != nil {
		return named.className
	}
	return ""
}

// carriedNamedError rejects a conversion to Error that a named implementation
// is selected for: the Error would answer with the unnamed one.
func (g *gen) carriedNamedError(got, want valType, at ast.Node) error {
	if len(got.dictionaries) == 0 || got.same(want) || !holdsInterface(want) {
		return nil
	}
	named := namedErrorInterface()
	for _, dictionary := range got.dictionaries {
		if named == nil || dictionary.className != named.className {
			continue
		}
		for _, member := range append(patternAlternatives(want), want) {
			if member.kind == kindInterface && member.class == errorClass {
				name := dictionary.implementation.definition.ImplName.Name
				return g.fail(at, "%s can't go along with this value: an Error value answers with its type's own implementation; call `%s.message(...)` where the text is needed", name, name)
			}
		}
	}
	return nil
}
