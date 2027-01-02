package graal

import (
	"path/filepath"
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/shadow"
	"able/interpreter-go/pkg/typechecker"
)

// A generic body is compiled once per concrete type, but the members of a
// value typed by a type parameter come from the parameter's bounds alone
// (spec §9.4): in `fn show<T: Pet>(p: T) { p.name() }` a Dog's fields, inherent
// methods and other interfaces have no part. The checker knows which
// receivers are type parameters; its facts are matched by source position,
// because the compiler lowers its own AST.
type boundReceiverKey struct {
	file string
	name laterUseKey
}

func boundReceiverKeyOf(id *ast.Identifier, file string) boundReceiverKey {
	if file != "" && !filepath.IsAbs(file) {
		if absolute, err := filepath.Abs(file); err == nil {
			file = absolute
		}
	}
	return boundReceiverKey{file: filepath.Clean(file), name: laterUseKeyOf(id)}
}

func boundReceiverTable(result typechecker.CheckResult) map[boundReceiverKey]typechecker.BoundReceiver {
	table := map[boundReceiverKey]typechecker.BoundReceiver{}
	for _, facts := range result.Bound {
		for node, fact := range facts {
			if id, ok := node.(*ast.Identifier); ok && id != nil && id.Span().Start.Line != 0 {
				table[boundReceiverKeyOf(id, fact.File)] = fact
			}
		}
	}
	return table
}

// boundReceiver finds what the checker knows of the member access in site.
func (g *gen) boundReceiver(site []ast.Node, value valType) (typechecker.BoundReceiver, bool) {
	if len(site) == 0 || checkedLaterUse.bound == nil && checkedLaterUse.loadBound == nil {
		return typechecker.BoundReceiver{}, false
	}
	var id *ast.Identifier
	for _, node := range site {
		if member, ok := node.(*ast.MemberAccessExpression); ok && member != nil && id == nil {
			id, _ = member.Member.(*ast.Identifier)
		}
	}
	if id == nil || id.Span().Start.Line == 0 {
		return typechecker.BoundReceiver{}, false
	}
	// Facts found on demand serve contested members alone, whether or not an
	// earlier question has loaded them: the order of questions decides nothing.
	if checkedLaterUse.loadBound != nil && !g.contestedMember(value, id.Name, freeFunctionName(site, id.Name)) {
		return typechecker.BoundReceiver{}, false
	}
	key := g.checkedFactKey(id)
	needFacts(&checkedLaterUse.bound, &checkedLaterUse.partial.bound, key,
		func(library *libraryFacts) map[boundReceiverKey]typechecker.BoundReceiver { return library.bound },
		checkedLaterUse.loadBound, boundReceiverTable)
	if len(checkedLaterUse.bound) == 0 {
		return typechecker.BoundReceiver{}, false
	}
	fact, ok := checkedLaterUse.bound[key]
	return fact, ok
}

// contestedMember reports a member of a specialized body's value that more
// than one declaration could supply, so that checking on demand pays.
func (g *gen) contestedMember(value valType, name, function string) bool {
	if len(g.subst) == 0 {
		return false
	}
	if value.kind == kindInterface {
		return g.severalInterfaceMethods(value, name)
	}
	sources := map[any]bool{}
	if value.kind == kindStruct {
		if layout := g.layoutByClass(value.class); layout != nil {
			for _, field := range layout.fields {
				if field.name == name {
					sources["field"] = true
				}
			}
		}
	}
	if hasFunctionReceiver(g.fns[function], g.generics[function]) {
		sources["function"] = true
	}
	if errorMethodName(name) && g.implementsError(value) {
		sources[errorClass] = true
	}
	for _, method := range methodTargetsNamed(name) {
		if g.methodSetVisible(method) {
			if _, matches := method.receiverBindings(value); matches {
				sources["method"] = true
			}
		}
	}
	for _, layout := range implementationLayoutsFor(value, g.structs) {
		for _, bound := range layout.methodImpls {
			if bound.method.declaredName() == name {
				sources[boundMethodOwner(bound)] = true
			}
		}
		for _, generic := range layout.genericImpls {
			if generic.method.declaredName() == name && generic.method.owner != nil {
				sources[shadow.SourceName(generic.method.owner.name)] = true
			}
		}
	}
	return len(sources) > 1
}

// Like the bounds, it is named as the program wrote it (package shadow).
func boundMethodOwner(method boundMethod) string {
	if method.method.owner != nil {
		return shadow.SourceName(method.method.owner.name)
	}
	return shadow.SourceName(method.iface.name)
}

// boundReceiverMethods keeps the methods the receiver's bounds declare.
func boundReceiverMethods(receiver typechecker.BoundReceiver, found []boundMethod) []boundMethod {
	if len(receiver.Interfaces) == 0 {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(found), func(method boundMethod) bool {
		return !slices.Contains(receiver.Interfaces, boundMethodOwner(method))
	})
}

// boundStatic reports `T.make()` on a type parameter whose bounds declare
// make: a static method of the concrete type's own does not serve it.
func (g *gen) boundStatic(site ast.Node) bool {
	member, ok := site.(*ast.MemberAccessExpression)
	if !ok || member == nil {
		return false
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok {
		return false
	}
	typ, isParameter := g.subst[owner.Name]
	if !isParameter {
		return false
	}
	receiver, bounded := g.boundReceiver([]ast.Node{member}, typ)
	return bounded && len(receiver.Interfaces) != 0
}
