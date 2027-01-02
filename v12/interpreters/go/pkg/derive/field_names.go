package derive

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// fieldNames gives each field of a struct the name that a rule sees: the one in
// the derive, `derive ToJson for User { id: "ID" }`, or else its own (§10.2.7).
// The fields of a positional struct have none.
func fieldNames(impl *ast.ImplementationDefinition, decl *ast.StructDefinition) ([]string, error) {
	names := make([]string, len(decl.Fields))
	var known []string
	positions := map[string]int{}
	for index, field := range decl.Fields {
		if decl.Kind != ast.StructKindPositional && field.Name != nil {
			names[index] = field.Name.Name
			known, positions[field.Name.Name] = append(known, field.Name.Name), index
		}
	}
	given := map[string]bool{}
	for _, entry := range impl.MemberNames {
		written, arguments := namedType(entry.Type)
		index, found := positions[written]
		switch {
		case len(decl.Fields) != 0 && decl.Kind == ast.StructKindPositional:
			return nil, fmt.Errorf("its fields have no names")
		case !found || len(arguments) != 0:
			if len(known) == 0 {
				return nil, fmt.Errorf("%s is not a field; it has none", ast.TypeLabel(entry.Type))
			}
			return nil, fmt.Errorf("%s is not a field; those are %s", ast.TypeLabel(entry.Type), strings.Join(known, ", "))
		case given[written]:
			return nil, fmt.Errorf("%s is named twice", written)
		}
		names[index], given[written] = entry.Name, true
	}
	called := map[string]string{}
	for index, name := range names {
		if name == "" && decl.Kind == ast.StructKindPositional {
			continue
		}
		own := decl.Fields[index].Name.Name
		if first, taken := called[name]; taken {
			return nil, fmt.Errorf("its fields %s and %s are both called %q", first, own, name)
		}
		called[name] = own
	}
	return names, nil
}
