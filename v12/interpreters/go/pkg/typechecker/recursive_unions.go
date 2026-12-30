package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// recursiveUnionDiagnostics rejects the unions that are members of themselves,
// as `union L = i32 | L` is: unlike `Array L`, such a member adds no value.
func recursiveUnionDiagnostics(env *Environment, stmts []ast.Statement) []Diagnostic {
	var diags []Diagnostic
	var recursive []UnionType
	for _, stmt := range stmts {
		def, ok := stmt.(*ast.UnionDefinition)
		if !ok || def.ID == nil {
			continue
		}
		typ, _ := env.Lookup(def.ID.Name)
		union, ok := typ.(UnionType)
		if !ok || union.declared == nil || !directlyRecursive(union) {
			continue
		}
		recursive = append(recursive, union)
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: union %s contains itself directly; recursion must pass through another type, such as a struct or an Array", def.ID.Name),
			Node:    def,
		})
	}
	for _, union := range recursive {
		*union.declared = UnionType{} // Mentions keep only the name.
	}
	return diags
}

func directlyRecursive(union UnionType) bool {
	seen := map[*UnionType]bool{}
	var reaches func(member Type) bool
	reaches = func(member Type) bool {
		switch value := expandAliasForUnion(member).(type) {
		case NullableType:
			return reaches(value.Inner)
		case UnionLiteralType:
			for _, nested := range value.Members {
				if reaches(nested) {
					return true
				}
			}
		case AppliedType:
			return reaches(value.Base)
		case UnionType:
			if value.declared == nil || seen[value.declared] {
				return false
			}
			if value.declared == union.declared {
				return true
			}
			seen[value.declared] = true
			for _, nested := range value.declared.Variants {
				if reaches(nested) {
					return true
				}
			}
		}
		return false
	}
	for _, member := range union.Variants {
		if reaches(member) {
			return true
		}
	}
	return false
}
