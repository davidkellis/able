package typechecker

import "able/interpreter-go/pkg/ast"

// MethodSelectionKind identifies the language mechanism that supplied a
// checked member method. It records semantic provenance, not runtime layout.
type MethodSelectionKind uint8

const (
	MethodSelectionUnknown MethodSelectionKind = iota
	MethodSelectionMethodSet
	MethodSelectionImplementation
	MethodSelectionNativeIndex
)

// MethodSelection records the declaration chosen for a member access.
type MethodSelection struct {
	Kind              MethodSelectionKind
	MethodSet         *ast.MethodsDefinition
	Implementation    *ast.ImplementationDefinition
	Target            Type
	GenericNamedUnion bool
	Function          *ast.FunctionDefinition
	Overloads         []FunctionType
	// InterfaceArguments marks Overloads that are one interface's method for
	// different interface arguments, such as Shl i32 i32 and Shl u8 i32.
	InterfaceArguments bool
	spec               *ImplementationSpec // of a selected implementation
}

// MethodSelectionMap tracks selections by member-access AST node.
type MethodSelectionMap map[ast.Node]MethodSelection

func (m MethodSelectionMap) Clone() MethodSelectionMap {
	if m == nil {
		return nil
	}
	out := make(MethodSelectionMap, len(m))
	for node, selection := range m {
		if selection.Overloads != nil {
			selection.Overloads = append([]FunctionType(nil), selection.Overloads...)
		}
		out[node] = selection
	}
	return out
}

func (c *Checker) recordActiveMethodSelection(selection MethodSelection) {
	if c == nil || c.activeMemberAccess == nil || selection.Kind == MethodSelectionUnknown {
		return
	}
	if c.methodSelections == nil {
		c.methodSelections = make(MethodSelectionMap)
	}
	c.methodSelections[c.activeMemberAccess] = selection
}

func methodSetTargetsGenericNamedUnion(spec MethodSetSpec) bool {
	if len(spec.TypeParams) == 0 {
		return false
	}
	info, ok := structInfoFromType(spec.Target)
	return ok && info.isUnion && info.name != ""
}

func methodSelectionForImplementation(spec ImplementationSpec) MethodSelection {
	return MethodSelection{
		Kind:           MethodSelectionImplementation,
		Implementation: spec.Definition,
		Target:         spec.Target,
		spec:           &spec,
	}
}

// recordProtocolImplementation freezes the exact implementation selected for
// syntax-backed protocols such as Index/IndexMut. Unlike ordinary member
// lookup, protocol syntax must not be redirected by an unrelated same-named
// method set.
func (c *Checker) recordProtocolImplementation(
	node ast.Node,
	subject Type,
	interfaceName string,
) {
	if c == nil || node == nil || subject == nil || interfaceName == "" {
		return
	}
	if IsNativeIndexCarrier(subject) {
		if c.methodSelections == nil {
			c.methodSelections = make(MethodSelectionMap)
		}
		c.methodSelections[node] = MethodSelection{
			Kind:   MethodSelectionNativeIndex,
			Target: subject,
		}
		return
	}
	matches, _ := c.collectImplementationMatches(
		subject,
		InterfaceType{InterfaceName: interfaceName},
		nil,
	)
	if len(matches) == 0 {
		return
	}
	best := matches[0]
	unique := true
	for _, candidate := range matches[1:] {
		comparison := compareImplementationMatches(candidate, best)
		if comparison > 0 {
			best = candidate
			unique = true
			continue
		}
		if comparison == 0 &&
			compareImplementationMatches(best, candidate) == 0 {
			unique = false
		}
	}
	if !unique || best.spec.Definition == nil {
		return
	}
	if c.methodSelections == nil {
		c.methodSelections = make(MethodSelectionMap)
	}
	c.methodSelections[node] = methodSelectionForImplementation(best.spec)
}

// recordRangeProtocolImplementation freezes the unique implementation chosen
// by range syntax. Range dispatch is selected by all three interface
// arguments rather than by the implementation's factory target, so it cannot
// use the receiver-oriented Index/IndexMut path above.
func (c *Checker) recordRangeProtocolImplementation(
	node ast.Node,
	start, end, output Type,
) {
	if c == nil || node == nil || start == nil || end == nil || output == nil {
		return
	}
	actual := []Type{start, end, output}
	matches := make([]implementationMatch, 0)
	for _, spec := range c.implementations {
		if spec.ImplName != "" || spec.InterfaceName != "Range" ||
			len(spec.InterfaceArgs) != len(actual) || spec.Definition == nil {
			continue
		}
		substitution, _, ok := matchInterfaceArgs(
			actual,
			spec.InterfaceArgs,
			spec.TypeParams,
		)
		if !ok {
			continue
		}
		if len(spec.Obligations) != 0 {
			obligations := substituteObligations(
				spec.Obligations,
				substitution,
			)
			if satisfied, _, _ := c.obligationSetSatisfied(obligations); !satisfied {
				continue
			}
		}
		resolved := make([]Type, len(spec.InterfaceArgs))
		for index, argument := range spec.InterfaceArgs {
			resolved[index] = substituteType(argument, substitution)
		}
		matches = append(matches, implementationMatch{
			spec:           spec,
			substitution:   substitution,
			actualArgs:     resolved,
			specificity:    computeImplementationSpecificity(spec),
			constraintKeys: buildImplementationConstraintKeySet(spec),
			isConcrete:     !implementationTargetUsesTypeParams(spec.Target),
		})
	}
	if len(matches) == 0 {
		return
	}
	best := matches[0]
	unique := true
	for _, candidate := range matches[1:] {
		comparison := compareImplementationMatches(candidate, best)
		if comparison > 0 {
			best = candidate
			unique = true
			continue
		}
		if comparison == 0 &&
			compareImplementationMatches(best, candidate) == 0 {
			unique = false
		}
	}
	if unique {
		c.methodSelections[node] = methodSelectionForImplementation(best.spec)
	}
}
