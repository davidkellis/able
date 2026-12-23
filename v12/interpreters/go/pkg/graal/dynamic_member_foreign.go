package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// foreignReceiver reports a struct value whose declaration this program holds
// only as a layout: a package defined at run time received it from another
// program. Its methods are in the package that declares it, so a member that
// is not a field is looked up there when the code runs.
func (g *gen) foreignReceiver(value valType, name string) bool {
	if value.kind != kindStruct {
		return false
	}
	layout := g.layoutByClass(value.class)
	if layout == nil || !layout.retained {
		return false
	}
	for _, field := range layout.fields {
		if field.name == name {
			return false
		}
	}
	return true
}

// emitForeignMember looks for the method in the package that declares the
// receiver's type before a generic candidate of this program takes it: that
// package's method set is visible wherever the value is (spec 9.4), and its
// types need not be known here. A bound method goes to present.
func (g *gen) emitForeignMember(plan *openMemberCallPlan, present string) error {
	name := plan.member.Member.(*ast.Identifier).Name
	packages := map[string]bool{}
	for method := range methodTargetsNamed(name) {
		if !method.static && method.site != nil && method.site.home != nil {
			packages[method.site.home.full] = true
		}
	}
	known := make([]string, 0, len(packages))
	for pkg := range packages {
		known = append(known, pkg)
	}
	sort.Strings(known)
	_, err := g.emitKernelOperation(func() (valType, error) {
		g.load(plan.receiver.slot, fieldValueType())
		g.a.ldcString(name)
		g.a.ldcString("\n" + strings.Join(known, "\n") + "\n")
		g.a.ldcClass(programClass)
		g.a.invoke(0xb8, "able/prog/DynReferences", "foreignMethod",
			"("+fieldValueType().descriptor()+"Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;)"+fieldValueType().descriptor(), false)
		return fieldValueType(), nil
	})
	if err != nil {
		return err
	}
	g.a.dup()
	g.a.ifNonNull(present)
	g.a.popCat1()
	return nil
}
