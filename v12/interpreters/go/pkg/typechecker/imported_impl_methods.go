package typechecker

import (
	"fmt"
	"strings"
)

// ambiguousImplementationMethod explains a call that several equally specific
// implementations in scope answer (§9.4 step 4, §13.5).
func (c *Checker) ambiguousImplementationMethod(contenders []implementationMethodCandidate, object Type, name string) string {
	matches := make([]implementationMatch, len(contenders))
	sameInterface := true
	for i, candidate := range contenders {
		matches[i] = candidate.match
		matches[i].substitution, matches[i].actualArgs = nil, nil
		sameInterface = sameInterface && candidate.match.spec.InterfaceName == contenders[0].match.spec.InterfaceName
	}
	if !sameInterface {
		var labels []string
		for _, match := range matches {
			labels = append(labels, formatImplementationCandidateLabelForAmbiguity(match.spec, object, nil))
		}
		if res := c.interfaceFromName(matches[0].spec.InterfaceName); res.err == "" && c.interfaceStaticMethod(res.iface, name) {
			return fmt.Sprintf("ambiguous method '%s' for %s: %s; only code with one of the bounds can choose: `fn %s_of<T>() where T: %s { T.%s() }`",
				name, formatType(object), strings.Join(uniqueSortedStrings(labels), ", "), name, matches[0].spec.InterfaceName, name)
		}
		return fmt.Sprintf("ambiguous method '%s' for %s: %s; call it through its interface, as in `%s.%s(value, ...)`",
			name, formatType(object), strings.Join(uniqueSortedStrings(labels), ", "), matches[0].spec.InterfaceName, name)
	}
	iface := InterfaceType{InterfaceName: matches[0].spec.InterfaceName}
	if res := c.interfaceFromName(iface.InterfaceName); res.err == "" && res.iface.InterfaceName != "" {
		iface = res.iface
	}
	return formatAmbiguousImplementationDetail(iface, object, matches)
}
