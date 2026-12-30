package graal

import (
	"fmt"
	"os"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Receiver reuse.
//
// Inferring `receiver.method(args)` asks for the receiver's type twice:
// partial-application planning (partialCall) and ordinary call inference
// (inferRawType) both call inferMemberReceiver. In a chain every receiver is
// itself such a call, so the work doubled at each link, and each link also
// repeats its member candidate checks: `xs.map {..}.map {..}.map {..}` grew
// sevenfold per link. Nothing between the two requests of one inferType call
// changes the receiver's type, so the call's frame keeps the first answer
// (a successful one).
//
// ABLE_GRAAL_RECEIVER_REUSE=off always recomputes; =verify recomputes on a
// reuse and panics if the answer differs.

type memberReceiverFrame struct {
	owner   *gen
	mem     *ast.MemberAccessExpression
	call    *ast.FunctionCall
	done    bool
	typ     valType
	objects []memberObjectAnswer
}

// memberObjectAnswer is the type of the member's object expression under one
// value context (some plans ask with the caller's hint, others without).
type memberObjectAnswer struct {
	context string
	typ     valType
}

var receiverReuse = receiverReuseMode()

func receiverReuseMode() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("ABLE_GRAAL_RECEIVER_REUSE")))
}

// receiverFrame opens the reuse frame of one inferType call; the returned
// function closes it.
func (g *gen) receiverFrame(expr ast.Expression) func() {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || receiverReuse == "off" {
		return func() {}
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return func() {}
	}
	depth := len(g.receiverFrames)
	g.receiverFrames = append(g.receiverFrames[:depth:depth], &memberReceiverFrame{owner: g, mem: mem, call: call})
	return func() { g.receiverFrames = g.receiverFrames[:depth] }
}

func (g *gen) topReceiverFrame(mem *ast.MemberAccessExpression) *memberReceiverFrame {
	if n := len(g.receiverFrames); n > 0 {
		if top := g.receiverFrames[n-1]; top.owner == g && top.mem == mem {
			return top
		}
	}
	return nil
}

func (g *gen) inferMemberReceiver(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	frame := g.topReceiverFrame(mem)
	if frame != nil && frame.call != call {
		frame = nil
	}
	if frame != nil && frame.done {
		if receiverReuse == "verify" {
			typ, err := g.inferMemberReceiverOnce(mem, call)
			if err == nil {
				typ, err = g.projectedReceiver(typ, mem, call)
			}
			if receiverAnswer(typ, err) != receiverAnswer(frame.typ, nil) {
				panic(fmt.Sprintf("ablegraal: reused receiver type differs: %s vs %s", receiverAnswer(frame.typ, nil), receiverAnswer(typ, err)))
			}
		}
		return frame.typ, nil
	}
	typ, err := g.inferMemberReceiverOnce(mem, call)
	if err == nil {
		typ, err = g.projectedReceiver(typ, mem, call)
	}
	if frame != nil && err == nil {
		// A failure is not kept: it can be transient (a type the first
		// attempt was still lowering), and partial planning ignores it.
		frame.done, frame.typ = true, typ
	}
	return typ, err
}

func receiverAnswer(typ valType, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	return fmt.Sprintf("%s%s open=%v poly=%p ctor=%p", typeIdentity(typ), dictionarySpecKey(typ), typ.openValue, typ.polySource, typ.constructor)
}

// memberObjectType is inferHandleType(mem.Object) for the plans of the
// current call: openMemberCall, openCallableValue, genericLambdaTarget and
// inferMemberReceiver each ask for it, and each answer used to infer the
// whole receiver chain again.
func (g *gen) memberObjectType(mem *ast.MemberAccessExpression) (valType, error) {
	defer g.withoutValueContext()() // the call's context is not that of its receiver
	frame := g.topReceiverFrame(mem)
	if frame == nil {
		return g.inferHandleType(mem.Object)
	}
	context := g.valueContextKey()
	for _, answer := range frame.objects {
		if answer.context == context {
			if receiverReuse == "verify" {
				typ, err := g.inferHandleType(mem.Object)
				if receiverAnswer(typ, err) != receiverAnswer(answer.typ, nil) {
					panic(fmt.Sprintf("ablegraal: reused member object type differs: %s vs %s", receiverAnswer(answer.typ, nil), receiverAnswer(typ, err)))
				}
			}
			return answer.typ, nil
		}
	}
	typ, err := g.inferHandleType(mem.Object)
	if err == nil {
		frame.objects = append(frame.objects, memberObjectAnswer{context: context, typ: typ})
	}
	return typ, err
}

// valueContextKey names the contextual expectations inferType reads.
func (g *gen) valueContextKey() string {
	key := ""
	if g.hinted {
		key = receiverAnswer(g.hint, nil)
	}
	if g.dynamicGenericExpected != nil {
		key += "|generic:" + receiverAnswer(*g.dynamicGenericExpected, nil)
	}
	if g.futureExpected != nil {
		key += "|future:" + receiverAnswer(*g.futureExpected, nil)
	}
	return key
}
