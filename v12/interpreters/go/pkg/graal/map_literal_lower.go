package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type mapLiteralPlan struct {
	typ  valType
	body *ast.BlockExpression
}

var mapLiteralHelpers map[string][2]*fnSig

// Map syntax constructs the canonical map via normal typed Able functions.
// These helpers live in the provider's scope, so consumer shadowing cannot
// replace the language syntax's constructor or insertion operation.
func (g *gen) mapSyntaxHelpers(typ, key, value valType, at ast.Node) [2]*fnSig {
	id := typeKey(typ) + dictionarySpecKey(key) + dictionarySpecKey(value)
	helpers, found := mapLiteralHelpers[id]
	if !found {
		digest := sha256.Sum256([]byte(id))
		bodies := []*ast.BlockExpression{
			ast.Block(ast.CallExpr(ast.Member(ast.ID("HashMap"), "with_capacity"), ast.ID("capacity"))),
			ast.Block(ast.Call("__able_hash_map_set", ast.Member(ast.ID("map"), "handle"), ast.ID("key"), ast.ID("value"))),
		}
		parameters := [][]*ast.FunctionParameter{
			{ast.NewFunctionParameter(ast.ID("capacity"), ast.Ty("i64"))},
			{ast.NewFunctionParameter(ast.ID("map"), ast.Ty("SyntaxMap")), ast.NewFunctionParameter(ast.ID("key"), ast.Ty("SyntaxKey")), ast.NewFunctionParameter(ast.ID("value"), ast.Ty("SyntaxValue"))},
		}
		for i := range helpers {
			name := fmt.Sprintf("$map$%x$%d", digest[:16], i)
			params, ret := []valType{sizeType()}, typ
			if i == 1 {
				params, ret = []valType{typ, key, value}, valType{kind: kindVoid}
			}
			retExpr, _ := typeExprOf(ret)
			if i == 0 {
				retExpr = ast.Ty("SyntaxMap") // keeps the key's implementations
			}
			definition := ast.NewFunctionDefinition(ast.ID(name), parameters[i], bodies[i], retExpr, nil, nil, false, false)
			ast.Walk(definition, func(node ast.Node) bool { inheritSyntaxSource(at, node); return true })
			helpers[i] = &fnSig{name: name, jvm: name, fn: definition, params: params, ret: ret,
				desc: methodDesc(params, ret), home: kernelHashScope,
				subst: map[string]valType{"SyntaxMap": typ, "SyntaxKey": key, "SyntaxValue": value}}
			blanketPending = append(blanketPending, helpers[i])
		}
		mapLiteralHelpers[id] = helpers
	}
	if g.fns == nil {
		g.fns = map[string]*fnSig{}
	}
	for _, helper := range helpers {
		g.fns[helper.name] = helper
	}
	return helpers
}

func (g *gen) scanMapLiteral(literal *ast.MapLiteral) error {
	if plan := g.mapLiterals[literal]; plan != nil {
		return g.scanStmts(plan.body.Body)
	}
	typ, err := g.mapLiteralType(literal)
	if err != nil {
		if g.openEmptyLiteral(literal) {
			// Another branch or result may give it a type; it is scanned again
			// then, and reported by whoever asks for its type otherwise.
			return nil
		}
		return err
	}
	args, _ := g.mapValueArgs(typ)
	classes := []string{kernelHashScope.ifaces["Hash"].className, kernelHashScope.ifaces["Eq"].className}
	// The map keeps the key implementations in effect here (spec 10.3.6).
	args[0], err = bindConstraintDictionaries(g.designatedValue(literal, args[0]), classes, g.structs, g.ifaces)
	if err != nil {
		return g.fail(literal, "map literal key: %v", err)
	}
	if len(args) == 2 && typ.kind == kindStruct {
		typ.arguments = append([]valType(nil), args...)
	}
	helpers := g.mapSyntaxHelpers(typ, args[0], args[1], literal)
	if g.mapLiterals == nil {
		g.mapLiterals = map[*ast.MapLiteral]*mapLiteralPlan{}
	}
	name := fmt.Sprintf("$map$local$%d", g.mapLocals)
	g.mapLocals++
	statements := []ast.Statement{ast.Assign(ast.ID(name), ast.Call(helpers[0].name, ast.Int(int64(len(literal.Elements)))))}
	for _, element := range literal.Elements {
		switch entry := element.(type) {
		case *ast.MapLiteralEntry:
			statements = append(statements, ast.Call(helpers[1].name, ast.ID(name), entry.Key, entry.Value))
		case *ast.MapLiteralSpread:
			spreadType, err := g.inferType(entry.Expression)
			if err != nil {
				return err
			}
			if template := canonicalMapTemplate(); template.specs[spreadType.class] != nil {
				spreadArgs, _ := g.mapValueArgs(spreadType)
				keyExpr, _ := typeExprOf(spreadArgs[0])
				valueExpr, _ := typeExprOf(spreadArgs[1])
				callback := ast.NewLambdaExpression([]*ast.FunctionParameter{
					ast.NewFunctionParameter(ast.ID("$key"), keyExpr), ast.NewFunctionParameter(ast.ID("$value"), valueExpr)},
					ast.Block(ast.Call(helpers[1].name, ast.ID(name), ast.ID("$key"), ast.ID("$value"))), ast.Ty("void"), nil, nil, false)
				statements = append(statements, ast.CallExpr(ast.Member(entry.Expression, "raw_for_each"), callback))
				break
			}
			// Other maps enumerate their entries (spec 6.1.9): `for e in m`.
			loop := ast.NewForLoop(ast.ID("$entry"), entry.Expression,
				ast.Block(ast.Call(helpers[1].name, ast.ID(name), ast.Member(ast.ID("$entry"), "key"), ast.Member(ast.ID("$entry"), "value"))))
			statements = append(statements, loop)
		}
	}
	statements = append(statements, ast.ID(name))
	body := ast.Block(statements...)
	ast.Walk(body, func(node ast.Node) bool {
		if lineOf(node).line == 0 {
			inheritSyntaxSource(literal, node)
		}
		return true
	})
	plan := &mapLiteralPlan{typ: typ, body: body}
	g.mapLiterals[literal] = plan
	if err := g.scanStmts(body.Body); err != nil {
		return err
	}
	// The generated spread callback is absent from the original function AST.
	// Its destination needs the same capture cell as an ordinary source lambda.
	for _, element := range literal.Elements {
		if _, spread := element.(*ast.MapLiteralSpread); spread {
			g.markCaptured(name)
			break
		}
	}
	return nil
}

func (g *gen) emitMapLiteral(literal *ast.MapLiteral) (valType, error) {
	plan := g.mapLiterals[literal]
	if plan == nil {
		if _, err := g.mapLiteralType(literal); err != nil {
			return valType{}, err
		}
		return valType{}, g.fail(literal, "map literal was not planned")
	}
	return g.emitValueBlock(plan.body)
}
