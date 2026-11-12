package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const polymorphicSourceParameter = "$polymorphic_source"

func preparePolymorphicEntry(request *dynamicGenericRequest, scope *pkgScope) error {
	previous := currentTypes()
	defer previous.activate()
	scope.types.activate()
	record := request.Polymorphic
	record.restoredDictionaries, record.restoredProofs, record.restoringProofs = nil, nil, nil
	var source ast.Node
	for _, group := range polymorphicDeclarations(scope) {
		if group.key == record.Declaration && group.origin == record.Origin && group.method == record.Method && group.ordinal == record.DeclarationOrdinal {
			nodes := polymorphicNodes(group.node)
			if record.Ordinal >= 0 && record.Ordinal < len(nodes) && nodes[record.Ordinal].NodeType() == record.Node {
				source = nodes[record.Ordinal]
			}
		}
	}
	if source == nil {
		return fmt.Errorf("retained polymorphic declaration is unavailable")
	}
	var definition *ast.FunctionDefinition
	switch node := source.(type) {
	case *ast.FunctionDefinition:
		copy := *node
		definition = &copy
	case *ast.LambdaExpression:
		definition = ast.NewFunctionDefinition(ast.ID(request.Name), node.Params, lambdaBlock(node), node.ReturnType, node.GenericParams, node.WhereClause, false, false)
		ast.SetSpan(definition, node.Span())
	default:
		return fmt.Errorf("invalid polymorphic declaration kind")
	}
	definition.ID = ast.ID(request.Name)
	applyUnusedPolymorphicParameters(request, definition)
	wanted := map[string]bool{}
	for _, capture := range record.Captures {
		wanted[capture.Name] = true
	}
	for _, binding := range record.Imports {
		wanted[binding.Name] = true
	}
	free := map[string]string{}
	lambda := ast.NewLambdaExpression(definition.Params, definition.Body, definition.ReturnType, definition.GenericParams, definition.WhereClause, true)
	for _, name := range lambdaFree(lambda) {
		base := lexicalSourceName(name)
		if !wanted[base] {
			continue
		}
		if previous := free[base]; previous != "" && previous != name {
			return fmt.Errorf("retained lexical identity is ambiguous for %s", base)
		}
		free[base] = name
	}
	ambient := map[string]valType{}
	for name, wire := range record.Ambient {
		value, err := restorePolymorphicType(wire, "ambient:"+name, record, scope)
		if err != nil {
			return err
		}
		ambient[name] = value
	}
	self := valType{}
	if record.Self != nil {
		var err error
		self, err = restorePolymorphicType(*record.Self, "self", record, scope)
		if err != nil {
			return err
		}
		ambient["Self"] = self
	}
	argument, _ := typeExprOf(fieldValueType())
	definition.Params = append([]*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID(polymorphicSourceParameter), argument)}, definition.Params...)
	template, err := genericTemplate(record.Origin, definition, scope.structs, scope.ifaces, ambient)
	if err != nil {
		return err
	}
	template.home, template.jvm, template.self = scope, request.Name, self
	template.polyAmbient = ambient
	template.dynImports = map[string]dynBinding{}
	for index, capture := range record.Captures {
		name := free[capture.Name]
		if name == "" {
			return fmt.Errorf("retained capture %s is unavailable", capture.Name)
		}
		value, err := restorePolymorphicType(capture.Type, fmt.Sprint("capture:", index), record, scope)
		if err != nil {
			return err
		}
		template.polyCaptures = append(template.polyCaptures, captured{name: name, typ: value, undefined: capture.Undefined})
	}
	for _, binding := range record.Imports {
		if name := free[binding.Name]; name != "" {
			template.dynImports[name] = dynBinding{pkg: binding.Package, method: binding.Method}
		}
	}
	if err := validatePolymorphicDictionaries(record); err != nil {
		return err
	}
	sourceOrigins[definition] = record.Origin
	scope.generics[request.Name] = template
	return nil
}

func (g *gen) bindPolymorphicCaptures() {
	if g.fn == nil {
		return
	}
	for _, capture := range g.fn.polyCaptures {
		slot := g.nextSlot
		g.nextSlot++ // A cell occupies one JVM local, including primitive captures.
		g.bindings[capture.name] = binding{slot: slot, typ: capture.typ}
		g.boxed[slot] = slot
		if capture.undefined != "" {
			g.undefinedSlots[slot] = capture.undefined
		}
	}
}

func (g *gen) emitPolymorphicCaptures() {
	for index, capture := range g.fn.polyCaptures {
		g.a.aload(0)
		g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		g.a.checkcast(polymorphicClosureClass)
		g.a.iconst(index)
		g.a.invokeInterface(polymorphicClosureClass, "$capture", "(I)Ljava/lang/Object;")
		g.a.checkcast(cellClass(capture.typ))
		g.a.astore(g.bindings[capture.name].slot, cellClass(capture.typ))
	}
}
