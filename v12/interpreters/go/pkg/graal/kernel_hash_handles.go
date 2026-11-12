package graal

import "able/interpreter-go/pkg/ast"

const hashDataClass = hashStorageClass + "$Data"
const hashDataDesc = "L" + hashDataClass + ";"

var kernelHashHandleFields map[string]map[string]bool

func canonicalHashHandle(expr ast.TypeExpression, seen map[ast.TypeExpression]bool) bool {
	if kernelHashScope == nil || expr == nil || seen[expr] {
		return false
	}
	seen[expr] = true
	name, ok := typeNameOf(expr)
	if !ok {
		return false
	}
	target := typeAliases[name]
	if target == nil {
		return false
	}
	if target == kernelHashScope.types.aliases["HashMapHandle"] && aliasHomes[name] == kernelHashScope {
		return true
	}
	previous := currentTypes()
	defer previous.activate()
	if home := aliasHomes[name]; home != nil {
		home.types.activate()
	}
	return canonicalHashHandle(target, seen)
}

func noteHashHandleField(layout *structLayout, name string, annotation ast.TypeExpression, bound ...map[string]valType) {
	if len(bound) != 0 {
		if parameter, ok := typeNameOf(annotation); ok {
			if _, generic := bound[0][parameter]; generic {
				return
			}
		}
	}
	if len(layout.fields) == 0 {
		return
	}
	typ := layout.fields[len(layout.fields)-1].typ
	if typ.kind != kindLong || typ.bits() != 64 || typ.unsigned || typ.character {
		return
	}
	if !canonicalHashHandle(annotation, map[ast.TypeExpression]bool{}) {
		return
	}
	if kernelHashHandleFields[layout.className] == nil {
		kernelHashHandleFields[layout.className] = map[string]bool{}
	}
	kernelHashHandleFields[layout.className][name] = true
}

func hashHandleCacheField(name string) string { return "$kernel$hash$" + name }

// Source synchronization publishes the wrapper and its owned Data. Concurrent
// cache fills resolve the same handle through STORE; stale misses only repeat
// that lookup. Identity publication itself uses the volatile handle field.
func hashHandleCacheFields(layout *structLayout) []fieldInfo {
	var fields []fieldInfo
	for _, field := range layout.fields {
		if kernelHashHandleFields[layout.className][field.name] {
			fields = append(fields, fieldInfo{access: 0x1001, name: hashHandleCacheField(field.name), desc: hashDataDesc})
		}
	}
	return fields
}

// Snapshot the public integer and its storage cache before later arguments.
// Invalid handles are checked by the eventual operation, after argument effects.
func (g *gen) emitHashHandle(expr ast.Expression) error {
	if member, ok := expr.(*ast.MemberAccessExpression); ok {
		owner, err := g.inferType(member.Object)
		if err != nil {
			return err
		}
		if layout := g.layoutByClass(owner.class); owner.kind == kindStruct && layout != nil {
			field, err := g.memberField(layout, member.Member)
			if err != nil {
				return err
			}
			if kernelHashHandleFields[owner.class][field.name] {
				if g.hashHandleScratch == nil {
					return g.fail(expr, "hash handle snapshot was not scanned")
				}
				snapshot := g.hashHandleScratch.slot
				if _, err := g.emitExpr(member.Object); err != nil {
					return err
				}
				cache := hashHandleCacheField(field.name)
				g.a.dup()
				g.a.getfield(owner.class, cache, hashDataDesc)
				g.a.astore(g.scratchObj, "java/lang/Object")
				g.a.dup()
				g.a.getfield(owner.class, field.name, field.typ.descriptor())
				g.a.lstore(snapshot)
				g.a.lload(snapshot)
				g.a.aload(g.scratchObj)
				g.a.checkcast(hashDataClass)
				g.a.invoke(0xb6, owner.class, hashResolveMethod(field.name), "(J"+hashDataDesc+")"+hashDataDesc, true)
				g.a.astore(g.scratchObj, "java/lang/Object")
				g.a.lload(snapshot)
				g.a.aload(g.scratchObj)
				g.a.checkcast(hashDataClass)
				return nil
			}
		}
	}
	want := integerType(64, false)
	got, err := g.emitExpected(expr, want)
	if err != nil {
		return err
	}
	if err := g.coerce(got, want, expr); err != nil {
		return err
	}
	g.a.aconstNull()
	g.a.checkcast(hashDataClass)
	return nil
}
