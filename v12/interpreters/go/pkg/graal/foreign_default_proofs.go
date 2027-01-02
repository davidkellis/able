package graal

import (
	"encoding/json"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const foreignDefaultsPath = "META-INF/able-jvm-generic-defaults"

// A forwarding recipe cannot observe the declaration's globals or concrete
// receiver representation. Its calls use the original captured method table.
func foreignDefaultRecipe(method ifaceMethod) (any, bool) {
	if method.sig == nil || method.sig.DefaultImpl == nil || len(method.typeParams) == 0 ||
		len(method.constraints) != 0 || len(method.dependentBounds) != 0 {
		return nil, false
	}
	parameters := map[string]int{}
	for index, param := range method.sig.Params {
		name, err := paramIdent(param)
		if err != nil {
			return nil, false
		}
		parameters[name] = index
	}
	var expression func(ast.Expression) (any, bool)
	expression = func(expr ast.Expression) (any, bool) {
		switch node := expr.(type) {
		case *ast.Identifier:
			if index, ok := parameters[node.Name]; ok && index != 0 {
				return []any{"parameter", index}, true
			}
			if node.Name == "void" {
				return []any{"void"}, true
			}
		case *ast.StringLiteral, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.BooleanLiteral, *ast.NilLiteral, *ast.CharLiteral:
			body, err := json.Marshal(node)
			return json.RawMessage(body), err == nil
		case *ast.FunctionCall:
			if len(node.TypeArguments) != 0 {
				return nil, false
			}
			name := ""
			switch callee := node.Callee.(type) {
			case *ast.MemberAccessExpression:
				object, ok := callee.Object.(*ast.Identifier)
				member, named := callee.Member.(*ast.Identifier)
				if index, parameter := parameters[objectName(object)]; ok && named && parameter && index == 0 && !callee.Safe {
					name = member.Name
				}
			case *ast.ImplicitMemberExpression:
				if callee.Member != nil {
					name = callee.Member.Name
				}
			}
			var target *ifaceMethod
			for _, slot := range interfaceBridgeSlots(method.owner) {
				if slot.name == name && slot.specialization == "" && !slot.selfRet && foreignDefaultNative(slot.ret) {
					native := true
					for _, param := range slot.params {
						native = native && foreignDefaultNative(param)
					}
					if !native {
						continue
					}
					copy := slot
					target = &copy
				}
			}
			if target == nil || len(node.Arguments) != len(target.params) {
				return nil, false
			}
			recipe := []any{"captured-call", name, foreignSlotIdentity(*target)}
			for _, arg := range node.Arguments {
				part, ok := expression(arg)
				if !ok {
					return nil, false
				}
				recipe = append(recipe, part)
			}
			return recipe, true
		}
		return nil, false
	}
	var body []any
	for _, stmt := range method.sig.DefaultImpl.Body {
		if returned, ok := stmt.(*ast.ReturnStatement); ok {
			if returned.Argument == nil {
				body = append(body, []any{"return-void"})
				break
			}
			part, valid := expression(returned.Argument)
			if !valid {
				return nil, false
			}
			body = append(body, []any{"return", part})
			break
		}
		expr, ok := stmt.(ast.Expression)
		if !ok {
			return nil, false
		}
		part, valid := expression(expr)
		if !valid {
			return nil, false
		}
		body = append(body, []any{"expression", part})
	}
	return body, true
}

func objectName(id *ast.Identifier) string {
	if id == nil {
		return ""
	}
	return id.Name
}

func foreignDefaultNative(value valType) bool {
	if value.kind == kindOption || value.kind == kindResult {
		return value.elem != nil && foreignDefaultNative(*value.elem)
	}
	switch value.kind {
	case kindVoid, kindUnit, kindNil, kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString:
		return dictionarySpecKey(value) == ""
	}
	return false
}

func foreignDefaultKey(method ifaceMethod) string {
	return foreignInterfaceFamily(method.owner) + ":" + method.name
}

func foreignDefaultProof(method ifaceMethod) string {
	recipe, valid := foreignDefaultRecipe(method)
	if !valid || method.owner == nil || method.owner.home == nil {
		return ""
	}
	previous := currentTypes()
	defer previous.activate()
	home := method.owner.home
	home.types.activate()
	var symbolic func(ast.TypeExpression) (any, bool)
	symbolic = func(expr ast.TypeExpression) (any, bool) {
		if name, ok := typeNameOf(expr); ok {
			if name == "Self" {
				return []any{"Self"}, true
			}
			for index, parameter := range method.typeParams {
				if name == parameter {
					return []any{"type-argument", index}, true
				}
			}
		}
		if optional, ok := expr.(*ast.NullableTypeExpression); ok {
			part, valid := symbolic(optional.InnerType)
			return []any{"optional", part}, valid
		}
		if result, ok := expr.(*ast.ResultTypeExpression); ok {
			part, valid := symbolic(result.InnerType)
			return []any{"result", part}, valid
		}
		if expr == nil {
			return []any{"void"}, true
		}
		value, err := resolveTypeEnv(expr, home.structs, home.ifaces, method.ifaceSubst)
		if err != nil || !foreignDefaultNative(value) {
			return nil, false
		}
		return []any{"native", foreignTypeIdentity(value, map[string]bool{})}, true
	}
	contract := []any{foreignDefaultKey(method), len(method.typeParams), recipe}
	for _, param := range method.sig.Params {
		part, ok := symbolic(paramTypeExpr(param))
		if !ok {
			return ""
		}
		contract = append(contract, part)
	}
	ret, ok := symbolic(method.sig.ReturnType)
	if !ok {
		return ""
	}
	contract = append(contract, ret)
	body, _ := json.Marshal(contract)
	return foreignIdentity([]string{string(body)})
}

func foreignDefaultMetadata(unit *unitBuild) []byte {
	var rows []string
	for class, view := range interfaceViews {
		if unit != nil && !unit.kept[class] {
			continue
		}
		for _, impl := range view.layout.genericImpls {
			if impl.via != view.iface || impl.method.sig == nil || impl.fn.Body != impl.method.sig.DefaultImpl {
				continue
			}
			// Without a proof the row still says that the view has the default.
			rows = append(rows, strings.Join([]string{strings.ReplaceAll(class, "/", "."), foreignDefaultKey(impl.method), foreignDefaultProof(impl.method)}, "\t"))
		}
	}
	sort.Strings(rows)
	return []byte("ABLE-JVM-GENERIC-DEFAULTS-1\n" + strings.Join(rows, "\n") + "\n")
}
