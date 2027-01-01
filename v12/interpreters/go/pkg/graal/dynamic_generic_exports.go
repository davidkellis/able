package graal

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const dynamicGenericExportsPath = "META-INF/able-jvm-generic-exports"

// A request describes semantic types, independently of the JVM call carriers.
// The producer specializes its own template with the ordinary inference rules.
type dynamicGenericRequest struct {
	Captured    *capturedGenericSlot            `json:"captured_interface,omitempty"`
	Polymorphic *polymorphicSource              `json:"polymorphic,omitempty"`
	Version     int                             `json:"version"`
	Name        string                          `json:"name,omitempty"`
	Scope       string                          `json:"scope,omitempty"`
	Late        []string                        `json:"late,omitempty"` // pruned functions to compile (late_bodies.go)
	LateNames   []string                        `json:"late_names,omitempty"`
	MoreLate    []string                        `json:"more_late,omitempty"` // one more: the function, its source name, its type
	MemberValue bool                            `json:"member_value,omitempty"`
	View        bool                            `json:"view,omitempty"` // the argument as the interface Result (open_array_interface.go)
	Args        []dynamicGlobalType             `json:"args"`
	Literals    []string                        `json:"literals,omitempty"`
	Types       []dynamicGlobalType             `json:"types,omitempty"`
	Result      *dynamicGlobalType              `json:"result,omitempty"`
	Nominals    map[string]dynamicNominalLayout `json:"nominals,omitempty"`
}

var incomingDynamicGeneric *dynamicGenericRequest

func readDynamicGenericRequest(path string) (*dynamicGenericRequest, error) {
	if path == "" {
		return nil, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var request dynamicGenericRequest
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, fmt.Errorf("invalid dynamic generic request: %w", err)
	}
	if request.Name == "" || request.Version != 1 && request.Version != 5 || (request.Version == 5) != (request.Polymorphic != nil) {
		return nil, fmt.Errorf("invalid dynamic generic request header")
	}
	if len(request.MoreLate) == 3 {
		request.Late = append(request.Late, request.MoreLate[0])
		request.LateNames = append(request.LateNames, request.MoreLate[1:]...)
		request.MoreLate = nil
	}
	if request.Polymorphic != nil {
		if request.Nominals == nil {
			request.Nominals = map[string]dynamicNominalLayout{}
		}
		for name, layout := range request.Polymorphic.Nominals {
			if prior, exists := request.Nominals[name]; exists {
				a, _ := json.Marshal(prior)
				b, _ := json.Marshal(layout)
				if string(a) != string(b) {
					return nil, fmt.Errorf("polymorphic capture nominal identity collides for %s", layout.Name)
				}
			}
			request.Nominals[name] = layout
		}
	}
	return &request, nil
}

func dynamicGenericExportMetadata(functions []*fnSig, entry string) []byte {
	names := map[string]string{}
	seen := map[*pkgScope]bool{}
	for _, fn := range functions {
		if fn.home == nil || fn.home.full != entry || seen[fn.home] {
			continue
		}
		seen[fn.home] = true
		if fn.home.types.globals != nil {
			for name := range fn.home.types.globals.methodNames {
				if dynamicMethodExport(fn.home, name) {
					names[name] = "\tmethod" // a method set can offer it to any holder of a value
				}
			}
		}
		for name, contracts := range implementationMethodExports(fn.home) {
			names[implementationMethodPrefix+name] = "\tmethod\t" + strings.Join(contracts, ",")
		}
		for name, template := range fn.home.generics {
			if template.home == fn.home && publicDynamicFunctionGroup(fn.home, name) {
				names[name] += ""
			}
		}
		for name, declaration := range fn.home.fnByName {
			if declaration != nil && declaration.home == fn.home && len(functionGroup(declaration, nil)) > 1 && publicDynamicFunctionGroup(fn.home, name) {
				names[name] += ""
			}
		}
	}
	var ordered []string
	for name, role := range names {
		ordered = append(ordered, name+role)
	}
	sort.Strings(ordered)
	return []byte("ABLE-JVM-GENERIC-EXPORTS-1\n" + strings.Join(ordered, "\n") + "\n")
}

func publicDynamicFunctionGroup(scope *pkgScope, name string) bool {
	if dynamicMethodExport(scope, name) {
		return true
	}
	for _, declaration := range functionGroup(scope.fnByName[name], scope.generics[name]) {
		if declaration.fn != nil && !declaration.fn.IsPrivate {
			return true
		}
	}
	return false
}

func (g *gen) dynamicGenericCallRequest(call *ast.FunctionCall, name string, args []valType) (string, error) {
	request := dynamicGenericRequest{Version: 1, Name: dynamicEntryName(name)}
	for _, arg := range args {
		request.Args = append(request.Args, describeDynamicGlobalType(arg))
	}
	for _, argument := range call.Arguments {
		literal := ""
		if value := boundaryIntegerLiteral(argument); value != nil {
			literal = value.String()
		}
		request.Literals = append(request.Literals, literal)
	}
	for _, expression := range call.TypeArguments {
		typ, err := resolveTypeEnv(expression, g.structs, g.ifaces, g.subst)
		if err != nil {
			return "", g.fail(call, "%v", err)
		}
		request.Types = append(request.Types, describeDynamicGlobalType(typ))
	}
	if g.hinted && g.hint.kind != kindFieldValue && g.hint.kind != kindVoid {
		result := describeDynamicGlobalType(g.hint)
		request.Result = &result
	} else if expected := g.dynamicGenericExpected; expected != nil && expected.kind != kindFieldValue && expected.kind != kindVoid {
		result := describeDynamicGlobalType(*expected)
		request.Result = &result
	}
	reachable := map[string]dynamicGlobal{}
	for index, typ := range append(append([]dynamicGlobalType(nil), request.Args...), request.Types...) {
		reachable[fmt.Sprint(index)] = dynamicGlobal{Type: typ}
	}
	if request.Result != nil {
		reachable["result"] = dynamicGlobal{Type: *request.Result}
	}
	request.Nominals = saveDynamicNominals(reachable)
	var open []int
	for index, argument := range request.Args {
		if argument.Kind == kindFieldValue && request.Literals[index] == "" {
			open = append(open, index)
		}
	}
	body, err := json.Marshal(request)
	return recordDynamicGenericRequest(body, open), err
}

func applyDynamicGenericRequest(filename string, functions []*fnSig) ([]*fnSig, error) {
	request := incomingDynamicGeneric
	if request == nil || request.Name == lateRequest {
		return functions, nil
	}
	if request.Captured != nil {
		return applyCapturedGenericSlot(request, functions)
	}
	var scope *pkgScope
	for _, fn := range functions {
		if fn.home != nil && (request.Scope == "" && fn.home.full == filename || request.Scope != "" && fn.home.full == request.Scope) {
			scope = fn.home
			break
		}
	}
	method, member := strings.CutPrefix(request.Name, implementationMethodPrefix)
	genericMember := false
	if request.Polymorphic != nil {
		if scope == nil {
			return nil, fmt.Errorf("polymorphic declaration scope is unavailable")
		}
		if err := preparePolymorphicEntry(request, scope); err != nil {
			return nil, err
		}
	} else if request.Scope != "" {
		if len(incomingScopedProgram) == 0 || scope == nil {
			return nil, fmt.Errorf("scoped generic owner is unavailable")
		}
	} else if member {
		if scope == nil {
			return nil, fmt.Errorf("dynamic package has no scope for method %s", method)
		}
		var found bool
		if found, genericMember = implementationMethodExport(scope, method); !found {
			return nil, fmt.Errorf("dynamic method %s is not exported", method)
		}
	} else if scope == nil || !publicDynamicFunctionGroup(scope, request.Name) ||
		scope.generics[request.Name] == nil && len(functionGroup(scope.fnByName[request.Name], nil)) < 2 && !dynamicMethodExport(scope, request.Name) {
		return nil, fmt.Errorf("dynamic generic %s is not exported", request.Name)
	}
	previous := currentTypes()
	defer previous.activate()
	scope.types.activate()
	var params []*ast.FunctionParameter
	var arguments []ast.Expression
	var types []valType
	for index, wire := range request.Args {
		typ, err := wire.restore(scope)
		if err != nil && (wire.Kind == kindStruct || wire.Kind == kindInterface) && request.Polymorphic == nil {
			// The layout names a declaration of the caller's program that this
			// package cannot see (an interface, or a field of interface type).
			// The value stays open: its fields and methods are found when they are used.
			typ, err = dynamicValueType(), nil
		}
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("$dynamic_generic_arg_%d", index)
		annotation, ok := typeExprOf(typ)
		if !ok {
			return nil, fmt.Errorf("dynamic generic argument type is unavailable")
		}
		params = append(params, ast.NewFunctionParameter(ast.ID(name), annotation))
		var argument ast.Expression = ast.ID(name)
		if index < len(request.Literals) && request.Literals[index] != "" {
			value, ok := new(big.Int).SetString(request.Literals[index], 10)
			if !ok {
				return nil, fmt.Errorf("invalid dynamic generic integer literal")
			}
			argument = ast.NewIntegerLiteral(value, nil)
		}
		arguments = append(arguments, argument)
		types = append(types, typ)
	}
	var explicit []ast.TypeExpression
	for _, wire := range request.Types {
		typ, err := wire.restore(scope)
		if err != nil {
			return nil, err
		}
		expression, ok := typeExprOf(typ)
		if !ok {
			return nil, fmt.Errorf("dynamic generic type argument is unavailable")
		}
		explicit = append(explicit, expression)
	}
	call := ast.NewFunctionCall(ast.ID(request.Name), arguments, explicit, false)
	var expression ast.Expression = call
	if request.View {
		target, err := request.Result.restore(scope)
		if err != nil {
			return nil, err
		}
		annotation, ok := typeExprOf(target)
		if !ok {
			return nil, fmt.Errorf("the interface of a requested view is unavailable")
		}
		expression = openViewEntry(arguments[0], annotation)
	} else if (request.Scope != "" || member) && request.Polymorphic == nil {
		if len(arguments) == 0 {
			return nil, fmt.Errorf("scoped member request has no receiver")
		}
		member := ast.NewMemberAccessExpression(arguments[0], ast.ID(method))
		expression = ast.NewFunctionCall(member, arguments[1:], explicit, false)
		if request.MemberValue {
			if len(arguments) != 1 || len(explicit) != 0 {
				return nil, fmt.Errorf("invalid scoped member value request")
			}
			expression = member
		}
	}
	fn := ast.NewFunctionDefinition(ast.ID("$dynamic_generic_entry"), params,
		ast.NewBlockExpression([]ast.Statement{expression}), nil, nil, nil, false, false)
	result := valType{kind: kindVoid}
	// Concrete overload selection never consults the caller's return context.
	// Return its actual result, then let the ordinary boundary check run after
	// the body. Generic families still need their existing inference context.
	if request.Result != nil && !request.View && (genericMember || scope.generics[request.Name] != nil || dynamicGenericMethodExport(scope, request.Name)) {
		var err error
		result, err = request.Result.restore(scope)
		if err != nil {
			return nil, err
		}
		fn.ReturnType, _ = typeExprOf(result)
	}
	sig := &fnSig{name: fn.ID.Name, jvm: fn.ID.Name, fn: fn, params: types, ret: result,
		desc: methodDesc(types, result), inferReturn: fn.ReturnType == nil, home: scope, exportedEntry: true}
	return append(functions, sig), nil
}

// A specialized entry substitutes these source literals into its call. Its
// unused transport parameter must not first adopt an unrelated default width.
func dynamicEntryLiteralArgument(fn *fnSig, index int) bool {
	if !fn.exportedEntry || fn.fn == nil || fn.fn.Body == nil || len(fn.fn.Body.Body) != 1 || index >= len(fn.params) || fn.params[index].kind != kindFieldValue {
		return false
	}
	call, ok := fn.fn.Body.Body[0].(*ast.FunctionCall)
	if !ok {
		return false
	}
	arguments := call.Arguments
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		arguments = append([]ast.Expression{member.Object}, arguments...)
	}
	return index < len(arguments) && untypedInteger(arguments[index]) && integerLiteralValue(arguments[index]) != nil
}
