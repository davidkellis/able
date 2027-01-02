package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// A binding declared from an unsuffixed literal takes the type of its first
// numeric assignment (spec 5.1.3). The compiler looks ahead for that
// assignment itself; the checker, which has walked every scope in order,
// supplies the type when the look-ahead cannot infer one, as for a value that
// depends on names bound by the clauses around it.

func checkedTypeTable(packages map[string]typechecker.LiteralTypeMap) map[boundReceiverKey]ast.TypeExpression {
	table := map[boundReceiverKey]ast.TypeExpression{}
	for _, facts := range packages {
		for node, fact := range facts {
			id, ok := node.(*ast.Identifier)
			if !ok || id == nil || id.Span().Start.Line == 0 {
				continue
			}
			if expr, ok := factTypeExpression(fact.Type); ok {
				table[boundReceiverKeyOf(id, fact.File)] = expr
			}
		}
	}
	return table
}

// checkedLiteralType is the checker's type for the shared local name.
func (g *gen) checkedLiteralType(name string) (valType, bool) {
	declaration := g.sharedLocals.declarations[name]
	if declaration == nil {
		return valType{}, false
	}
	id, ok := declaration.Left.(*ast.Identifier)
	if !ok {
		return valType{}, false
	}
	return g.checkedNameType(id)
}

// nilDeclarationType is the type that the values stored later give a name
// declared by `name := nil` (spec 5.1.2).
func (g *gen) nilDeclarationType(id *ast.Identifier, value ast.Expression) (valType, bool) {
	if _, literal := value.(*ast.NilLiteral); !literal || id == nil || id.Span().Start.Line == 0 {
		return valType{}, false
	}
	if typ, found := g.instanceType(id, func(instance *untypedInstance) map[laterUseKey]ast.TypeExpression { return instance.literals }); found {
		return typ, true
	}
	return g.checkedNameType(id)
}

// checkedNameType is the checker's type for the name that id declares, where it
// noted one.
func (g *gen) checkedNameType(id *ast.Identifier) (valType, bool) {
	if id.Span().Start.Line == 0 {
		return valType{}, false
	}
	key := g.checkedFactKey(id)
	needLiteralFacts(key)
	expr, ok := checkedLaterUse.literals[key]
	if !ok {
		return valType{}, false
	}
	typ, err := g.resolveFactType(expr)
	return typ, err == nil
}

// checkedFactKey finds the checker's fact about id in the file being lowered.
func (g *gen) checkedFactKey(id *ast.Identifier) boundReceiverKey {
	file := sourceOrigins[id]
	if file == "" && g.fn != nil && g.fn.fn != nil {
		file = sourceOrigins[g.fn.fn] // return inference may run before the file is lowered
	}
	if file == "" && g.fn != nil && g.fn.fn != nil && g.fn.fn.ID != nil {
		file = sourceOrigins[g.fn.fn.ID] // the definition is a copy with types for its parameters
	}
	if file == "" {
		file = g.file
	}
	return boundReceiverKeyOf(id, file)
}
