package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// designation is one named implementation made implicit by a `using`
// statement (§10.3.5, per scope).
type designation struct {
	name *ast.Identifier
	impl *ImplementationSpec
}

// designationSet is the immutable set of designations in effect at a point of
// the source. A nil set means no designation is in effect.
type designationSet struct {
	items []designation
	key   string
}

func newDesignationSet(items []designation) *designationSet {
	if len(items) == 0 {
		return nil
	}
	parts := make([]string, len(items))
	for index, item := range items {
		parts[index] = fmt.Sprintf("%p", item.impl.Definition)
	}
	return &designationSet{items: items, key: strings.Join(parts, ",")}
}

func (s *designationSet) cacheKey() string {
	if s == nil {
		return ""
	}
	return s.key
}

func (s *designationSet) contains(spec *ImplementationSpec) bool {
	if s == nil || spec == nil || spec.Definition == nil {
		return false
	}
	for _, item := range s.items {
		if item.impl.Definition == spec.Definition {
			return true
		}
	}
	return false
}

func (s *designationSet) without(spec *ImplementationSpec) *designationSet {
	if !s.contains(spec) {
		return s
	}
	kept := make([]designation, 0, len(s.items)-1)
	for _, item := range s.items {
		if item.impl.Definition != spec.Definition {
			kept = append(kept, item)
		}
	}
	return newDesignationSet(kept)
}

// stampDesignations records the designations in effect on obligations whose
// proof is deferred until the end of the module.
func (c *Checker) stampDesignations(obligations []ConstraintObligation) []ConstraintObligation {
	if c.designations == nil || len(obligations) == 0 {
		return obligations
	}
	stamped := make([]ConstraintObligation, len(obligations))
	for index, ob := range obligations {
		ob.designations = c.designations
		stamped[index] = ob
	}
	return stamped
}

// resolveDesignations resolves the names of one `using` statement and checks
// that no two of them overlap.
func (c *Checker) resolveDesignations(env *Environment, decl *ast.UsingDeclaration) ([]designation, []Diagnostic) {
	var diags []Diagnostic
	var items []designation
	for _, name := range decl.Implementations {
		if name == nil {
			continue
		}
		impl := lookupUsingImplementation(env, name.Name)
		if impl == nil {
			message := fmt.Sprintf("typechecker: %s does not name a visible implementation", name.Name)
			if value, ok := env.Lookup(name.Name); ok && !isUnknownType(value) {
				message = fmt.Sprintf("typechecker: using requires a named implementation; %s is not one", name.Name)
			}
			diags = append(diags, Diagnostic{Message: message, Node: name})
			continue
		}
		items = append(items, designation{name: name, impl: impl})
	}
	diags = append(diags, c.overlappingDesignations(items)...)
	return items, diags
}

func (c *Checker) overlappingDesignations(items []designation) []Diagnostic {
	var diags []Diagnostic
	for later := 1; later < len(items); later++ {
		for earlier := 0; earlier < later; earlier++ {
			if c.designationsOverlap(items[earlier].impl, items[later].impl) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: using %s and %s designate overlapping implementations of %s", items[earlier].name.Name, items[later].name.Name, items[later].impl.InterfaceName),
					Node:    items[later].name,
				})
			}
		}
	}
	return diags
}

// designationsOverlap reports whether two implementations of the same
// interface could apply to one type.
func (c *Checker) designationsOverlap(a, b *ImplementationSpec) bool {
	if a.InterfaceName != b.InterfaceName {
		return false
	}
	if a.Definition != nil && a.Definition == b.Definition {
		return true
	}
	vars := map[string]bool{}
	for _, param := range a.TypeParams {
		vars["a:"+param.Name] = true
	}
	for _, param := range b.TypeParams {
		vars["b:"+param.Name] = true
	}
	return unifyTargets(tagTypeParams(a.Target, "a:", a.TypeParams), tagTypeParams(b.Target, "b:", b.TypeParams), vars, map[string]Type{})
}

// tagTypeParams renames an implementation's own type parameters apart, so
// two targets unify as independent templates (`Pair T i32` and
// `Pair i32 U` overlap at `Pair i32 i32`).
func tagTypeParams(t Type, prefix string, params []GenericParamSpec) Type {
	if len(params) == 0 {
		return t
	}
	own := map[string]bool{}
	for _, param := range params {
		own[param.Name] = true
	}
	var tag func(Type) Type
	tag = func(t Type) Type {
		switch value := t.(type) {
		case TypeParameterType:
			if own[value.ParameterName] {
				return TypeParameterType{ParameterName: prefix + value.ParameterName}
			}
		case AppliedType:
			args := make([]Type, len(value.Arguments))
			for index, arg := range value.Arguments {
				args[index] = tag(arg)
			}
			return AppliedType{Base: tag(value.Base), Arguments: args}
		}
		return t
	}
	return tag(t)
}

func unifyTargets(a, b Type, vars map[string]bool, subst map[string]Type) bool {
	a, b = resolveUnified(a, vars, subst), resolveUnified(b, vars, subst)
	if param, ok := a.(TypeParameterType); ok && vars[param.ParameterName] {
		if other, ok := b.(TypeParameterType); ok && other.ParameterName == param.ParameterName {
			return true
		}
		subst[param.ParameterName] = b
		return true
	}
	if param, ok := b.(TypeParameterType); ok && vars[param.ParameterName] {
		subst[param.ParameterName] = a
		return true
	}
	appliedA, okA := a.(AppliedType)
	appliedB, okB := b.(AppliedType)
	if okA || okB {
		if !okA || !okB || len(appliedA.Arguments) != len(appliedB.Arguments) || !unifyTargets(appliedA.Base, appliedB.Base, vars, subst) {
			return false
		}
		for index := range appliedA.Arguments {
			if !unifyTargets(appliedA.Arguments[index], appliedB.Arguments[index], vars, subst) {
				return false
			}
		}
		return true
	}
	return formatType(a) == formatType(b)
}

func resolveUnified(t Type, vars map[string]bool, subst map[string]Type) Type {
	for {
		param, ok := t.(TypeParameterType)
		if !ok || !vars[param.ParameterName] {
			return t
		}
		bound, ok := subst[param.ParameterName]
		if !ok {
			return t
		}
		t = bound
	}
}

// applyBlockDesignation brings a block-level `using` statement into effect for
// the rest of the enclosing block. Earlier designations stay in effect for
// the types the new ones do not cover (§10.3.5, sequence and nesting).
func (c *Checker) applyBlockDesignation(env *Environment, decl *ast.UsingDeclaration) []Diagnostic {
	items, diags := c.resolveDesignations(env, decl)
	if len(diags) != 0 {
		return diags
	}
	var combined []designation
	if c.designations != nil {
		combined = append(combined, c.designations.items...)
	}
	c.designations = newDesignationSet(append(combined, items...))
	return nil
}

// topLevelDesignations resolves the file-level `using` statements of a module.
// Each applies to its whole file, not to the package's other files.
func (c *Checker) topLevelDesignations(env *Environment, module *ast.Module) (map[string]*designationSet, []Diagnostic) {
	byFile := make(map[string][]designation)
	var diags []Diagnostic
	for _, stmt := range module.Body {
		decl, ok := stmt.(*ast.UsingDeclaration)
		if !ok || decl == nil {
			continue
		}
		items, itemDiags := c.resolveDesignations(env, decl)
		diags = append(diags, itemDiags...)
		file := c.nodeOrigins[decl]
		byFile[file] = append(byFile[file], items...)
	}
	if len(byFile) == 0 {
		return nil, diags
	}
	sets := make(map[string]*designationSet, len(byFile))
	for file, items := range byFile {
		if len(diags) == 0 {
			diags = append(diags, c.overlappingDesignations(items)...)
		}
		sets[file] = newDesignationSet(items)
	}
	return sets, diags
}

func (c *Checker) topLevelDesignationsFor(sets map[string]*designationSet, stmt ast.Statement) *designationSet {
	if len(sets) == 0 {
		return nil
	}
	return sets[c.nodeOrigins[stmt]]
}

// implicitImplementationVisible reports whether an implementation takes part
// in implicit selection for subject under the designations in effect. A
// designation acts only for the types its target covers: for those it is
// the implementation of its interface, the latest covering one hiding the
// earlier ones and every unnamed one; other types keep theirs (§10.3.5).
func (c *Checker) implicitImplementationVisible(spec *ImplementationSpec, subject Type) bool {
	if c.designations == nil {
		return spec.ImplName == ""
	}
	if subject == nil || isUnknownType(subject) || isTypeParameter(subject) {
		if spec.ImplName != "" {
			return c.designations.contains(spec)
		}
		return true
	}
	covering := c.coveringDesignation(subject, spec.InterfaceName)
	if covering == nil {
		return spec.ImplName == ""
	}
	return covering.impl.Definition == spec.Definition
}

// coveringDesignation returns the latest designation in effect of the named
// interface whose target covers subject, or nil.
func (c *Checker) coveringDesignation(subject Type, interfaceName string) *designation {
	if c.designations == nil {
		return nil
	}
	for index := len(c.designations.items) - 1; index >= 0; index-- {
		item := &c.designations.items[index]
		if item.impl.InterfaceName != interfaceName {
			continue
		}
		if _, _, matched := c.matchImplementationTarget(subject, item.impl.Target, item.impl.TypeParams); matched {
			return item
		}
	}
	return nil
}

// designatedImplementation selects a designation for an obligation, ahead of
// intrinsic and unnamed implementations. A designated implementation never
// satisfies its own prerequisites.
func (c *Checker) designatedImplementation(subject Type, iface InterfaceType, args []Type) (handled bool, ok bool, detail string) {
	set := c.designations
	if set == nil || subject == nil || isUnknownType(subject) || isTypeParameter(subject) {
		return false, false, ""
	}
	for index := len(set.items) - 1; index >= 0; index-- {
		item := set.items[index]
		spec := item.impl
		bindings, _, matched := c.matchImplementationTarget(subject, spec.Target, spec.TypeParams)
		if !matched {
			continue
		}
		if bindings == nil {
			bindings = map[string]Type{}
		}
		bindings["Self"] = subject
		actualArgs := substituteTypes(spec.InterfaceArgs, bindings)
		direct := spec.InterfaceName == iface.InterfaceName && interfaceArgsCompatible(actualArgs, args)
		if !direct && !baseInterfacesInclude(spec.Interface, actualArgs, subject, iface, args, 0) {
			continue
		}
		constraints := substituteObligations(populateObligationSubjects(spec.Obligations, subject), bindings)
		previous := c.designations
		c.designations = set.without(spec)
		satisfied, failure, missing := c.obligationSetSatisfied(constraints)
		c.designations = previous
		if !satisfied {
			if failure == "" {
				failure = fmt.Sprintf("%s does not implement %s", formatType(missing.Subject), formatType(missing.Constraint))
			}
			return true, false, fmt.Sprintf("%s designated by using requires %s", item.name.Name, failure)
		}
		return true, true, ""
	}
	return false, false, ""
}
