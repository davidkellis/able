package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Primitive operations and the language's kernel carriers also exist when no
// source package supplies a callable declaration. A typed adapter delegates to
// the ordinary emitter; only its prepared receiver and arguments cross spawn.
// Nominal declarations continue through the shared callable pool.
func (g *gen) spawnedCarrierCall(call *ast.FunctionCall, receiver valType, name string) (*fnSig, error) {
	switch receiver.kind {
	case kindString, kindLong, kindWide, kindArray, kindChannel, kindMutex, kindFuture:
	default:
		return nil, nil
	}
	if len(call.TypeArguments) != 0 {
		return nil, g.fail(call, "carrier operation %s takes no type arguments", name)
	}
	result, err := g.inferRawType(call)
	if err != nil {
		return nil, err
	}
	contexts := g.callArgumentParameters(call)
	if receiver.kind == kindString {
		switch name {
		case "starts_with", "ends_with", "contains", "split":
			contexts = []valType{stringType()}
		case "replace":
			contexts = []valType{stringType(), stringType()}
		}
	}
	strict := false
	if receiver.integer() && !receiver.character {
		if _, _, intrinsic := splitIntOp(name); intrinsic {
			contexts, strict = []valType{receiver}, true
		}
	}
	if receiver.kind == kindChannel && receiver.elem != nil && (name == "send" || name == "try_send") {
		contexts = []valType{*receiver.elem}
	}
	params := []valType{receiver}
	for i, argument := range call.Arguments {
		previous, hinted, raw := g.hint, g.hinted, g.rawFuture
		g.hinted, g.rawFuture = false, false
		if i < len(contexts) {
			g.hint, g.hinted = contexts[i], true
			g.rawFuture = contexts[i].kind == kindFuture || contexts[i].kind == kindFieldValue
			if err := g.noteExpectedLambda(argument, contexts[i]); err != nil {
				g.hint, g.hinted, g.rawFuture = previous, hinted, raw
				return nil, err
			}
		}
		typ, err := g.inferType(argument)
		g.hint, g.hinted, g.rawFuture = previous, hinted, raw
		if err != nil {
			return nil, err
		}
		if i < len(contexts) {
			if strict && !typ.same(contexts[i]) {
				return nil, g.fail(argument, "%s requires an operand of type %s", name, receiver.integerName())
			}
			typ = contexts[i] // Required conversion belongs to caller preparation.
		}
		params = append(params, typ)
	}
	sig, err := g.carrierCallAdapter(call, name, params, valueType(result))
	if err != nil {
		return nil, err
	}
	member := call.Callee.(*ast.MemberAccessExpression)
	plan := &partialPlan{sig: sig, ret: sig.ret,
		captures: []partialCapture{{expr: member.Object, typ: receiver}}}
	plan.captureArguments(params[1:], call.Arguments)
	return capturedSpawnSignature(plan), nil
}

func (g *gen) carrierCallAdapter(call *ast.FunctionCall, name string, params []valType, result valType) (*fnSig, error) {
	home := g.file
	if g.fn.home != nil {
		home = g.fn.home.full
	}
	identity := home + ":" + name + ":" + typeKey(result)
	for _, typ := range params {
		identity += ":" + typeKey(typ) + dictionarySpecKey(typ)
	}
	digest := sha256.Sum256([]byte(identity))
	key := fmt.Sprintf("carrier_lookup_%x", digest[:])
	if sig := allFunctionSpecs[key]; sig != nil {
		return sig, nil
	}
	jvm := fmt.Sprintf("carrier_call_%d", lambdaSerial)
	lambdaSerial++
	definition := &ast.FunctionDefinition{ID: ast.ID(jvm)}
	var arguments []ast.Expression
	for i, typ := range params {
		expr, ok := typeExprOf(typ)
		if !ok {
			return nil, g.fail(call, "carrier callable parameter is not representable")
		}
		parameter := fmt.Sprintf("$carrier_arg%d", i)
		definition.Params = append(definition.Params, ast.Param(parameter, expr))
		if i > 0 {
			arguments = append(arguments, ast.ID(parameter))
		}
	}
	var ok bool
	definition.ReturnType, ok = typeExprOf(result)
	if !ok {
		return nil, g.fail(call, "carrier callable result is not representable")
	}
	definition.Body = ast.Block(ast.CallExpr(ast.Member(ast.ID("$carrier_arg0"), name), arguments...))
	inheritSyntaxSource(call, definition)
	sig := &fnSig{name: jvm, jvm: jvm, params: params, ret: result, desc: methodDesc(params, result),
		fn: definition, home: g.fn.home, self: g.fn.self, subst: g.subst}
	sig.nativeNonSuspending = nonSuspendingCarrierOperation(params[0], name)
	allFunctionSpecs[key] = sig
	blanketPending = append(blanketPending, sig)
	return sig, nil
}
