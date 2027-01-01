package graal

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// lambdaAnswers keeps the types of lambda bodies while one function is lowered.
// A call with a lambda argument asks for the body's type for each candidate and
// in each phase, and the body is inferred in a context of its own each time: in
// `xs.map { a => ys.map { b => ... } }` the work grew eightfold with each level.
//
// An answer is kept for the same parameter and expected types, captured types
// and type arguments, and only if it does not rest on a guess about a recursive
// function's result. ABLE_GRAAL_RECEIVER_REUSE (member_receiver_reuse.go) also
// governs it.
type lambdaAnswers map[lambdaQuestion]lambdaAnswer

type lambdaAnswer struct {
	typ    valType
	abrupt bool // no path returns (fnSig.inferredAbrupt)
}

type lambdaQuestion struct {
	body     ast.Node // a lambda is copied when its parameters get types, its body is not
	result   string
	typ      string
	captures string
	subst    string
	self     string
	iface    *ifaceLayout
	home     *pkgScope
	locals   *localReturnScope
	region   *designationScope
}

func (g *gen) lambdaQuestion(lambda *ast.LambdaExpression, function *fnSig) lambdaQuestion {
	var captures, subst strings.Builder
	for i, name := range function.captureNames {
		fmt.Fprintf(&captures, "%s:%s;", name, receiverAnswer(function.captureTypes[i], nil))
	}
	for _, name := range slices.Sorted(maps.Keys(g.subst)) {
		fmt.Fprintf(&subst, "%s:%s;", name, receiverAnswer(g.subst[name], nil))
	}
	var signature strings.Builder
	for _, parameter := range function.params {
		signature.WriteString(receiverAnswer(parameter, nil) + ",")
	}
	for _, parameter := range lambda.Params {
		fmt.Fprintf(&signature, "%p,", parameter.Name)
	}
	if function.inferReturn {
		signature.WriteString("inferred")
	} else {
		signature.WriteString(receiverAnswer(function.ret, nil))
	}
	result := ""
	if lambda.ReturnType != nil {
		result = typechecker.TypeExpressionText(lambda.ReturnType)
	}
	return lambdaQuestion{body: lambda.Body, result: result, typ: signature.String(), captures: captures.String(), subst: subst.String(),
		self: receiverAnswer(function.self, nil), iface: function.defaultIface, home: function.home,
		locals: function.lexicalReturns, region: g.region}
}

// reusedLambdaBody is infer's answer, asked for once for each question.
func (g *gen) reusedLambdaBody(lambda *ast.LambdaExpression, function *fnSig, infer func() (valType, error)) (valType, error) {
	if g.lambdaBodies == nil {
		g.lambdaBodies = lambdaAnswers{}
	}
	recursion := g.returnInference
	if receiverReuse == "off" || len(function.dynImports) != 0 || recursion != nil && recursion.seeding {
		return infer()
	}
	question := g.lambdaQuestion(lambda, function)
	if known, ok := g.lambdaBodies[question]; ok {
		if receiverReuse == "verify" {
			// The form of a function type may have another name for the same union.
			again, err := infer()
			if receiverAnswer(callableABIValue(again), err) != receiverAnswer(callableABIValue(known.typ), nil) || function.inferredAbrupt != known.abrupt {
				panic(fmt.Sprintf("ablegraal: reused lambda result differs: %s vs %s", receiverAnswer(known.typ, nil), receiverAnswer(again, err)))
			}
		}
		function.inferredAbrupt = known.abrupt
		return known.typ, nil
	}
	guesses := 0
	if recursion != nil {
		guesses = recursion.asked
	}
	answer, err := infer()
	if err == nil && (recursion == nil || recursion.asked == guesses) {
		g.lambdaBodies[question] = lambdaAnswer{typ: answer, abrupt: function.inferredAbrupt}
	}
	return answer, err
}
