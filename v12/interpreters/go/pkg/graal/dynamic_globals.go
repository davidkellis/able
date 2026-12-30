package graal

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

const dynamicGlobalsClass = "able/prog/DynGlobals"

type dynamicGlobal struct {
	Origin string            `json:"origin"`
	Key    string            `json:"key"`
	Type   dynamicGlobalType `json:"type"`
}

type dynamicGlobalContext struct {
	producerFunctions map[*ast.FunctionDefinition]*producerFunction

	unavailable map[string]bool
	callables   []string
	files       map[string]bool
	origins     map[string]string
	prior       map[string]dynamicGlobal
	fields      []*globalField
	nominals    map[string]dynamicNominalLayout
	prefixes    map[string]string
	program     string // the running program's own package
}

var compilingDynamicGlobals *dynamicGlobalContext

func newDynamicGlobalContext(files []string, module *ast.Module, prior map[string]dynamicGlobal, origin string, origins map[ast.Node]string) *dynamicGlobalContext {
	context := &dynamicGlobalContext{files: map[string]bool{}, origins: map[string]string{}, prior: map[string]dynamicGlobal{}}
	for _, file := range files {
		context.files[filepath.Clean(file)] = true
	}
	for name, record := range prior {
		context.prior[name] = record
	}
	for _, node := range module.Body {
		switch declaration := node.(type) {
		case *ast.FunctionDefinition:
			delete(context.prior, declaration.ID.Name)
		case *ast.StructDefinition:
			delete(context.prior, declaration.ID.Name)
		case *ast.UnionDefinition:
			delete(context.prior, declaration.ID.Name)
		case *ast.InterfaceDefinition:
			delete(context.prior, declaration.ID.Name)
		case *ast.AssignmentExpression:
			path := origins[node]
			if path == "" {
				path = origin
			}
			for _, name := range globalPatternNames(declaration.Left) {
				context.origins[name.Name] = path
			}
		}
	}
	return context
}

func dynamicGlobalModule(file string, module *ast.Module) bool {
	if compilingDynamicGlobals == nil {
		return false
	}
	if compilingDynamicGlobals.files[filepath.Clean(file)] {
		return true
	}
	for _, node := range module.Body {
		if compilingDynamicGlobals.files[filepath.Clean(sourceOrigins[node])] {
			return true
		}
	}
	return false
}

func seedDynamicGlobals(file string, module *ast.Module, scope *globalScope) error {
	if !dynamicGlobalModule(file, module) {
		return nil
	}
	scope.dynamic = true
	scope.evalBindings = append([]string(nil), compilingDynamicGlobals.callables...)
	names := make([]string, 0, len(compilingDynamicGlobals.prior))
	for name := range compilingDynamicGlobals.prior {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		record := compilingDynamicGlobals.prior[name]
		if scope.byName[name] != nil {
			return fmt.Errorf("dynamic global %s conflicts with an import", name)
		}
		n := strconv.Itoa(len(globalFields))
		copy := record
		field := &globalField{name: name, id: "$global$" + n, jvm: "$value$" + n, slot: -1 - len(globalFields), owner: scope, dynamic: &copy}
		globalFields = append(globalFields, field)
		scope.byName[name], scope.byID[field.id] = field, field
		compilingDynamicGlobals.fields = append(compilingDynamicGlobals.fields, field)
	}
	return nil
}

func noteDynamicGlobal(field *globalField) {
	if !field.owner.dynamic {
		return
	}
	origin := compilingDynamicGlobals.origins[field.name]
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(origin+"\x00"+field.name)))
	field.dynamic = &dynamicGlobal{Origin: origin, Key: key}
	compilingDynamicGlobals.fields = append(compilingDynamicGlobals.fields, field)
}

func saveDynamicGlobals() map[string]dynamicGlobal {
	result := map[string]dynamicGlobal{}
	for _, field := range compilingDynamicGlobals.fields {
		value := *field.dynamic
		if field.ready {
			value.Type = describeDynamicGlobalType(field.typ)
		}
		result[field.name] = value
	}
	return result
}

func (field *globalField) emitted() bool {
	return field.dynamic == nil || field.decl != nil || field.referenced
}

func dynamicGlobalCell(value valType) string {
	suffix := "RefSlot"
	switch value.kind {
	case kindLong:
		suffix = "LongSlot"
	case kindFloat:
		suffix = "FloatSlot"
	case kindDouble:
		suffix = "DoubleSlot"
	case kindBool:
		suffix = "BoolSlot"
	}
	return dynamicGlobalsClass + "$" + suffix
}

func (g *gen) loadDynamicGlobal(field *globalField) {
	class := dynamicGlobalCell(field.typ)
	ready := g.fresh("dynamic_global_ready")
	g.a.getstatic(programClass, field.jvm+"$cell", "L"+class+";")
	g.a.dup()
	g.a.getfield(class, "defined", "Z")
	g.a.ifBranch(0x9a, ready)
	g.a.ldcString("Undefined variable '" + field.name + "'")
	g.a.invoke(0xb8, programClass, "$uninitialized", "(Ljava/lang/String;)V", false)
	g.a.label(ready)
	g.a.invoke(0xb8, dynamicGlobalsClass, "read", "(L"+class+";)"+cellField(field.typ), false)
	if cellField(field.typ) == "Ljava/lang/Object;" {
		g.a.checkcast(field.typ.class)
	}
}

func (g *gen) storeDynamicGlobal(field *globalField, value valType) {
	class := dynamicGlobalCell(field.typ)
	g.a.getstatic(programClass, field.jvm+"$cell", "L"+class+";")
	if value.slots() == 2 {
		g.a.dupX2()
		g.a.popCat1()
	} else {
		g.a.swap()
	}
	g.a.invoke(0xb8, dynamicGlobalsClass, "write", "(L"+class+";"+cellField(field.typ)+")V", false)
	g.a.getstatic(programClass, field.jvm+"$cell", "L"+class+";")
	g.a.iconst(1)
	g.a.putfield(class, "defined", "Z")
}

func emitDynamicGlobalInitialization(pool *constPool) ([]methodInfo, []fieldInfo, error) {
	var fields []fieldInfo
	a := newAssembler(pool)
	for _, field := range globalFields {
		if field.dynamic == nil || !field.emitted() {
			continue
		}
		class := dynamicGlobalCell(field.typ)
		descriptor := "L" + class + ";"
		fields = append(fields, fieldInfo{access: 0x0018, name: field.jvm + "$cell", desc: descriptor})
		a.ldcString(field.dynamic.Key)
		a.ldcString(foreignTypeIdentity(field.typ, map[string]bool{}))
		a.ldcString(cellField(field.typ))
		a.ldcString(field.name)
		if cellField(field.typ) == "Ljava/lang/Object;" {
			a.ldcClass(field.typ.class)
		} else {
			a.aconstNull()
			a.checkcast("java/lang/Class")
		}
		a.invoke(0xb8, dynamicGlobalsClass, "slot", "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;)L"+dynamicGlobalsClass+"$Slot;", false)
		a.checkcast(class)
		a.putstatic(programClass, field.jvm+"$cell", descriptor)
	}
	if len(fields) == 0 {
		return nil, nil, nil
	}
	a.retV()
	method, err := a.finish(0x0008, "<clinit>", "()V")
	return []methodInfo{method}, fields, err
}
