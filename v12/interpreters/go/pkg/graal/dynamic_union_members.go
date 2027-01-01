package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

const declaredUnionsClass = "able/prog/DeclaredUnions"

// dynamicPackage stands for the loaded package that the code is part of.
const dynamicPackage = "@dynamic"

// unionScope is the scope of a union that a dynimport brings, or nil.
func (g *gen) unionScope(typ valType) *pkgScope {
	layout := allUnions[typ.class]
	if typ.kind != kindUnion || layout == nil || incomingDynamicTypeImports == nil {
		return nil
	}
	for _, scope := range incomingDynamicTypeImports.scopes {
		if scope.producer != "" && scope.types.unions[layout.name] == layout {
			return scope
		}
	}
	return nil
}

// producerServes reports whether the package that declares a union can have a
// method for it, in its `methods` or in an implementation.
func (scope *pkgScope) producerServes(union, method string) bool {
	if scope.producerMembers == nil {
		scope.producerMembers = producerMembers(scope.producerDeclarations)
	}
	return scope.producerMembers[union+"."] || scope.producerMembers[union+"."+method]
}

// producerMembers holds `T.m` for the methods of the types that the
// declarations name, and `T.` for a type with an implementation of an
// interface that they don't declare, whose methods are not known here.
func producerMembers(declarations []dynamicDeclaration) map[string]bool {
	members := map[string]bool{}
	p, err := parser.NewModuleParser()
	if err != nil {
		return members
	}
	defer p.Close()
	interfaces := map[string]*ast.InterfaceDefinition{}
	var implementations []*ast.ImplementationDefinition
	for _, record := range declarations {
		if kind, _, _ := strings.Cut(record.key, ":"); kind != "methods" && kind != "implementation" && kind != "type" {
			continue
		}
		module, err := p.ParseModule([]byte(record.source))
		if err != nil {
			continue
		}
		for _, node := range module.Body {
			switch definition := node.(type) {
			case *ast.InterfaceDefinition:
				interfaces[definition.ID.Name] = definition
			case *ast.ImplementationDefinition:
				implementations = append(implementations, definition)
			case *ast.MethodsDefinition:
				target, _ := typeNameOf(definition.TargetType)
				for _, fn := range definition.Definitions {
					members[target+"."+fn.ID.Name] = true
				}
			}
		}
	}
	for _, definition := range implementations {
		target, _ := typeNameOf(definition.TargetType)
		declared := interfaces[definition.InterfaceName.Name]
		if declared == nil || len(declared.BaseInterfaces) != 0 {
			members[target+"."] = true
			continue
		}
		for _, signature := range declared.Signatures {
			members[target+"."+signature.Name.Name] = true
		}
	}
	return members
}

// emitUnionView returns the view that the package of a declared union gives the
// value in local 0, or goes to adapt with a view of another program's class.
// Any other value falls through.
func (g *gen) emitUnionView(context *gen, target valType, adapt string) {
	a, iface, home := context.a, allIfaces[target.class], g.scopedMemberHome()
	if home == nil || !home.dynamicSource && !activeDeadCode.keepsEntries() ||
		iface == nil || iface.template != nil || iface.origin != nil || len(iface.args) != 0 {
		return
	}
	entry := append([]vinfo(nil), a.locals...)
	plain := g.fresh("view_no_union")
	a.aload(0)
	a.ldcString(iface.name)
	a.invoke(0xb8, declaredUnionsClass, "view", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()), false)
	a.dup()
	a.ifNull(plain)
	a.dup()
	a.astore(0, fieldValueClass)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	a.instanceof(target.class)
	a.ifBranch(0x99, adapt)
	a.aload(0)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	a.checkcast(target.class)
	context.packSuccess(target)
	a.areturn()
	a.setStack([]vinfo{fieldValueType().vinfo()})
	a.locals = append([]vinfo(nil), entry...)
	a.label(plain)
	a.popCat1()
}

// declareUnion notes on an open value the union it was one of, whose
// implementations and methods only the declaring package has.
func (g *gen) declareUnion(typ valType) {
	layout := allUnions[typ.class]
	if typ.kind != kindUnion || layout == nil || layout.template != "" || layout.declaration != nil ||
		g.nominalClass != "" { // a struct's class stays the same when the union is redefined
		return
	}
	pkg := dynamicPackage
	if scope := g.unionScope(typ); scope != nil {
		pkg = scope.producer
	} else if home := g.scopedMemberHome(); home == nil || !home.dynamicSource || home.types.unions[layout.name] != layout {
		return
	}
	g.a.ldcString(pkg)
	g.a.ldcString(layout.name)
	g.a.ldcClass(programClass)
	g.a.invoke(0xb8, declaredUnionsClass, "declare", "("+fieldValueType().descriptor()+"Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;)"+fieldValueType().descriptor(), false)
}
