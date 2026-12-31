package graal

import (
	"encoding/binary"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Static package instances are shared across independently compiled dynamic
// consumers. Dynamic declarations keep their existing generation-owned cells.
// A native executable has no such consumers: its code uses the fields.
func nativeModuleKey(scope *globalScope) string {
	if nativeImage || scope == nil || scope.dynamic || scope.home == nil || scopedProgram == nil {
		return ""
	}
	// Reparsed helpers may see the producing dynamic entry as a static scope.
	// Its original owner still supplies native fields or namespace cells.
	if scopedProgram.Dynamic && scope.home.full == scopedProgram.Entry {
		return ""
	}
	for _, module := range scopedProgram.Modules {
		if module.Name == scope.home.full && len(module.Files) != 0 {
			// This canonical package lives within the actual execution capability.
			// Comment edits or new source files do not create a second package.
			return module.Name
		}
	}
	return ""
}

// Operations of NativeModules.bootstrap. Reads of a variable that only its
// declaration assigns are "constant": they are linked to its value. A write
// from anywhere but the package's initializer revokes that, because code added
// to a package at run time is not part of the source declaredOnce looked at.
const (
	globalRead   = "read"
	globalDefine = "define"
	globalAssign = "write"
)

func (g *gen) globalWrite(field *globalField) string {
	if g.fn != nil && g.fn.fn != nil && field.owner != nil && g.fn.fn == field.owner.init {
		return globalDefine
	}
	return globalAssign
}

func (p *constPool) moduleGlobalIndex(field *globalField, operation string) (int, bool) {
	key := nativeModuleKey(field.owner)
	if key == "" {
		return 0, false
	}
	desc := "()" + field.typ.descriptor()
	switch operation {
	case globalRead:
		if field.declaredOnce() {
			operation = "constant"
		}
	default:
		desc = "(" + field.typ.descriptor() + ")V"
	}
	ref := p.methodRef("able/prog/NativeModules", "bootstrap", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/invoke/CallSite;")
	var handle [3]byte
	handle[0] = 6
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	bootstrap := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref), args: []int{p.stringIndex(key), p.stringIndex(field.name)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(bootstrap))
	natIndex := p.nameAndType(operation, desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	return p.addRefs(18, body[:], 1, natIndex), true
}

// declaredOnce reports a package variable that no assignment in its package but
// its declaration names; other packages cannot assign it. A local of the same
// name counts as an assignment too, so the answer does not depend on whether
// names in every body have been resolved.
func (field *globalField) declaredOnce() bool {
	scope := field.owner
	if field.decl == nil || scope == nil || scope.home == nil || scope.home.ast == nil {
		return false
	}
	if scope.assignedNames == nil {
		scope.assignedNames = map[string]map[*ast.AssignmentExpression]bool{}
		ast.Walk(scope.home.ast, func(node ast.Node) bool {
			assignment, ok := node.(*ast.AssignmentExpression)
			if !ok {
				return true
			}
			ast.Walk(assignment.Left, func(target ast.Node) bool {
				if id, ok := target.(*ast.Identifier); ok {
					if scope.assignedNames[id.Name] == nil {
						scope.assignedNames[id.Name] = map[*ast.AssignmentExpression]bool{}
					}
					scope.assignedNames[id.Name][assignment] = true
				}
				return true
			})
			return true
		})
	}
	for _, name := range []string{field.name, field.id} {
		for assignment := range scope.assignedNames[name] {
			if assignment != field.decl {
				return false
			}
		}
	}
	return true
}

func emitNativeModuleInitialization(a *assembler, init *fnSig) bool {
	scope := init.home.types.globals
	key := nativeModuleKey(scope)
	if key == "" {
		return false
	}
	var records []string
	for _, field := range globalFields {
		if field.owner == scope && field.dynamic == nil {
			records = append(records, field.name+"\t"+field.jvm+"\t"+foreignTypeIdentity(field.typ, map[string]bool{}))
		}
	}
	sort.Strings(records)
	a.invoke(0xb8, "java/lang/invoke/MethodHandles", "lookup", "()Ljava/lang/invoke/MethodHandles$Lookup;", false)
	a.ldcString(key)
	a.ldcString(init.jvm)
	a.ldcString(strings.Join(records, "\n"))
	a.invoke(0xb8, "able/prog/NativeModules", "initialize", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V", false)
	return true
}
