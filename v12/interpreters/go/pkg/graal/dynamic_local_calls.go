package graal

import (
	"able/interpreter-go/pkg/ast"
	"strings"
)

const dynamicLocalABIPath = "META-INF/able-jvm-local-abi"
const dynamicLocalPackage = "$local"

// Only source declarations own package bindings. Generated methods, lexical
// functions, generic specializations and method dictionaries keep their owners.
func dynamicLocalDeclaration(fn *fnSig) bool {
	if fn == nil || fn.importedProducer != nil || fn.fn == nil || fn.home == nil || fn.home.ast == nil || !fn.home.dynamicSource || fn.generic || fn.extern != nil || len(fn.overloads) != 0 || len(fn.captureTypes) != 0 || fn.ret.kind == kindNever {
		return false
	}
	for _, statement := range fn.home.ast.Body {
		if declaration, ok := statement.(*ast.FunctionDefinition); ok && declaration == fn.fn {
			return true
		}
	}
	return false
}

func (g *gen) localDynamicFunction(callee ast.Expression) *fnSig {
	id, ok := callee.(*ast.Identifier)
	if ok {
		if fn := g.fns[id.Name]; fn != nil && fn.importedProducer != nil {
			return fn
		}
	}
	if !ok || !g.inDynamicRealm() {
		return nil
	}
	if g.fn.exportedEntry {
		return nil // The prepared public family already selected this invocation.
	}
	if _, bound := g.lookupBinding(id.Name); bound {
		return nil
	}
	if _, imported := g.dynNames[id.Name]; imported {
		return nil
	}
	fn := g.fns[id.Name]
	if !dynamicLocalDeclaration(fn) || fn.inferReturn || fn.ret.kind == kindDefinition || fn.ret.kind == kindPolyFunc || fn.home != g.fn.home {
		return nil
	}
	return fn
}

// Existing scalar lanes remain open. Aggregate and handle declarations keep
// their native consumer plans rather than re-entering open field/operator rules.
func dynamicLocalOpenResult(ret valType) bool {
	if ret.kind == kindVoid {
		return true
	}
	if (ret.kind == kindOption || ret.kind == kindResult) && ret.elem != nil {
		return dynamicLocalOpenResult(*ret.elem)
	}
	return ret.kind != kindFuture && dynamicScalarArgument(ret)
}

func (g *gen) nativeDynamicResult(expr ast.Expression) (valType, bool) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return valType{}, false
	}
	fn := g.localDynamicFunction(call.Callee)
	if fn == nil || len(completeCallArguments(fn.params, call.Arguments)) != len(fn.params) || dynamicLocalOpenResult(fn.ret) {
		return valType{}, false
	}
	return valueType(fn.ret), true
}

func (g *gen) localDynamicReceiver(expr ast.Expression) (valType, bool) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return valType{}, false
	}
	fn := g.localDynamicFunction(call.Callee)
	if fn == nil || len(completeCallArguments(fn.params, call.Arguments)) != len(fn.params) {
		return valType{}, false
	}
	ret := valueType(fn.ret)
	return ret, ret.kind != kindFieldValue && (dynamicScalarArgument(ret) || ret.kind != kindOption && ret.kind != kindResult)
}

func (g *gen) dynamicCallResult(call *ast.FunctionCall) valType {
	if ret, native := g.nativeDynamicResult(call); native {
		return ret
	}
	if !g.hinted {
		if fn := g.localDynamicFunction(call.Callee); fn != nil {
			if len(completeCallArguments(fn.params, call.Arguments)) < len(fn.params) {
				return fieldValueType()
			}
			ret := valueType(fn.ret)
			return ret
		}
		// A late-bound producer supplies its own result shape. An unconstrained
		// consumer must not invent a scalar contract while planning a value join.
		return dynamicValueType()
	}
	return g.dynamicScalarResult()
}

func dynamicLocalABIMetadata(functions []*fnSig, entry string) []byte {
	var out strings.Builder
	out.WriteString("ABLE-JVM-ABI-1\n")
	for _, fn := range functions {
		if !dynamicLocalDeclaration(fn) || fn.home.full != entry {
			continue
		}
		out.WriteString(fn.jvm + "\t" + dynamicFunctionABI(fn) + "\n")
	}
	return []byte(out.String())
}
