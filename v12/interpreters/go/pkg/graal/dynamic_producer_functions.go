package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

const producerFunctionPrefix = "$producer_function$"
const dynamicProducerPackage = "$producer$"

type producerFunction struct {
	identity, name string
}

// Only signatures enter the imported environment. The original executable
// retains its private bindings and state; none of its body or setup is replayed.
func restoreProducerFunctions(state dynamicDeclarationState, p *parser.ModuleParser, module *ast.Module, identity string) (map[*ast.FunctionDefinition]*producerFunction, error) {
	needed := map[string]bool{}
	for _, node := range module.Body {
		iface, ok := node.(*ast.InterfaceDefinition)
		if !ok {
			continue
		}
		for _, signature := range iface.Signatures {
			if signature.DefaultImpl == nil {
				continue
			}
			ast.Walk(signature.DefaultImpl, func(node ast.Node) bool {
				if _, typeNode := node.(ast.TypeExpression); typeNode {
					return false
				}
				if id, ok := node.(*ast.Identifier); ok {
					needed[id.Name] = true
				}
				return true
			})
		}
	}
	groups := map[string][]*ast.FunctionDefinition{}
	for _, record := range state.templates {
		if !strings.HasPrefix(record.key, "function:") || !needed[strings.TrimPrefix(record.key, "function:")] {
			continue
		}
		parsed, err := p.ParseModule([]byte(record.source))
		if err != nil {
			return nil, err
		}
		for _, node := range parsed.Body {
			if fn, ok := node.(*ast.FunctionDefinition); ok {
				groups[fn.ID.Name] = append(groups[fn.ID.Name], fn)
			}
		}
	}
	functions := map[*ast.FunctionDefinition]*producerFunction{}
	// Preserve declaration order and avoid exposing partial overload families.
	for _, record := range state.templates {
		if len(record.key) < len("function:") || record.key[:len("function:")] != "function:" {
			continue
		}
		name := record.key[len("function:"):]
		group := groups[name]
		if len(group) != 1 {
			continue
		}
		fn := group[0]
		if fn.ReturnType == nil || len(fn.GenericParams) != 0 || len(fn.InferredGenericParams) != 0 || len(fn.WhereClause) != 0 {
			continue
		}
		complete := true
		for _, param := range fn.Params {
			complete = complete && param != nil && param.ParamType != nil
		}
		if !complete {
			continue
		}
		fn.ID = ast.ID(producerFunctionPrefix + name)
		fn.Body = ast.NewBlockExpression(nil)
		module.Body = append(module.Body, fn)
		functions[fn] = &producerFunction{identity: identity, name: name}
	}
	return functions, nil
}

// Resolve after the original declaration's aliases, bounds and imported types
// are available. Eligibility follows the native ABI, never alias spelling.
// Unsupported schemes stay reserved instead of binding in the consumer.
func producerSignatureAvailable(fn *ast.FunctionDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	if compilingDynamicGlobals == nil {
		return true
	}
	producer := compilingDynamicGlobals.producerFunctions[fn]
	if producer == nil {
		return true
	}
	result, err := resolveTypeEnv(fn.ReturnType, structs, ifaces, nil)
	if err != nil || !producerNativeType(result) {
		return false
	}
	for _, param := range fn.Params {
		_, typ, err := paramType(param, structs, valType{}, ifaces, nil)
		if err != nil || !producerNativeType(typ) {
			return false
		}
	}
	delete(compilingDynamicGlobals.unavailable, producer.name)
	return true
}

func producerNativeType(typ valType) bool {
	switch typ.kind {
	case kindVoid, kindUnit, kindNil, kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString, kindFuture:
		return true
	}
	return false
}

// Existing namespace cells already carry their origin, type and live location.
// Restoring their metadata does not evaluate the producer initializer.
func producerPrimitiveGlobals(globals map[string]dynamicGlobal, unavailable map[string]bool) map[string]dynamicGlobal {
	result := map[string]dynamicGlobal{}
	for name, global := range globals {
		switch global.Type.Kind {
		case kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString, kindNil, kindUnit:
			result[name] = global
			delete(unavailable, name)
		}
	}
	return result
}
