package flow

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func typeNameOrDynamic(expression ast.TypeExpression) string {
	if expression == nil {
		return "dynamic"
	}
	return typeName(expression)
}

func typeName(expression ast.TypeExpression) string {
	switch value := expression.(type) {
	case *ast.SimpleTypeExpression:
		if value.Name != nil {
			return value.Name.Name
		}
	case *ast.GenericTypeExpression:
		arguments := make([]string, len(value.Arguments))
		for index, argument := range value.Arguments {
			arguments[index] = typeName(argument)
		}
		return typeName(value.Base) + "<" + strings.Join(arguments, ",") + ">"
	case *ast.FunctionTypeExpression:
		parameters := make([]string, len(value.ParamTypes))
		for index, parameter := range value.ParamTypes {
			parameters[index] = typeName(parameter)
		}
		return "fn(" + strings.Join(parameters, ",") + ")->" + typeName(value.ReturnType)
	case *ast.NullableTypeExpression:
		return typeName(value.InnerType) + "?"
	case *ast.ResultTypeExpression:
		return typeName(value.InnerType) + "!"
	case *ast.UnionTypeExpression:
		members := make([]string, len(value.Members))
		for index, member := range value.Members {
			members[index] = typeName(member)
		}
		return strings.Join(members, "|")
	case *ast.WildcardTypeExpression:
		return "_"
	}
	return "dynamic"
}

func collectImports(module *ast.Module) map[string]string {
	result := make(map[string]string)
	for _, statement := range module.Imports {
		parts := make([]string, 0, len(statement.PackagePath))
		for _, part := range statement.PackagePath {
			if part != nil {
				parts = append(parts, part.Name)
			}
		}
		path := strings.Join(parts, ".")
		qualifier := ""
		if statement.Alias != nil {
			qualifier = statement.Alias.Name
		} else if len(parts) != 0 {
			qualifier = parts[len(parts)-1]
		}
		if qualifier != "" {
			result[qualifier] = path
		}
		for _, selector := range statement.Selectors {
			if selector == nil || selector.Name == nil {
				continue
			}
			name := selector.Name.Name
			if selector.Alias != nil {
				name = selector.Alias.Name
			}
			result[name] = path
		}
	}
	return result
}

func collectTypeAliases(module *ast.Module) map[string]string {
	result := make(map[string]string)
	for _, statement := range module.Body {
		alias, ok := statement.(*ast.TypeAliasDefinition)
		if !ok || alias.ID == nil || len(alias.GenericParams) != 0 {
			continue
		}
		result[alias.ID.Name] = typeName(alias.TargetType)
	}
	for name, target := range result {
		result[name] = normalizeTypeAlias(target, result, map[string]bool{name: true})
	}
	return result
}

func collectInterfaceTypes(
	module *ast.Module,
	provided map[string]bool,
) map[string]bool {
	result := make(map[string]bool, len(provided))
	for name, enabled := range provided {
		if enabled {
			result[baseFlowTypeName(name)] = true
		}
	}
	for _, statement := range module.Body {
		definition, ok := statement.(*ast.InterfaceDefinition)
		if !ok || definition.ID == nil {
			continue
		}
		result[baseFlowTypeName(definition.ID.Name)] = true
	}
	return result
}

func baseFlowTypeName(name string) string {
	name = strings.TrimSpace(name)
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return strings.TrimSpace(name)
}

func normalizeTypeAlias(name string, aliases map[string]string, seen map[string]bool) string {
	target, ok := aliases[name]
	if !ok || seen[name] {
		return name
	}
	next := make(map[string]bool, len(seen)+1)
	for current := range seen {
		next[current] = true
	}
	next[name] = true
	return normalizeTypeAlias(target, aliases, next)
}

func (lower *lowerer) normalizedTypeName(expression ast.TypeExpression) string {
	return normalizeTypeAlias(typeNameOrDynamic(expression), lower.typeAliases, make(map[string]bool))
}

func collectFunctionReturns(module *ast.Module, aliases map[string]string) map[string]string {
	result := make(map[string]string)
	for _, statement := range module.Body {
		function, ok := statement.(*ast.FunctionDefinition)
		if !ok || function.ID == nil {
			continue
		}
		genericNames := make(map[string]bool, len(function.GenericParams))
		for _, parameter := range function.GenericParams {
			if parameter != nil && parameter.Name != nil {
				genericNames[parameter.Name.Name] = true
			}
		}
		if typeExpressionUsesGeneric(function.ReturnType, genericNames) {
			result[function.ID.Name] = "dynamic"
			continue
		}
		result[function.ID.Name] = normalizeTypeAlias(
			typeNameOrDynamic(function.ReturnType), aliases, make(map[string]bool),
		)
	}
	return result
}

func typeExpressionUsesGeneric(
	expression ast.TypeExpression,
	genericNames map[string]bool,
) bool {
	if expression == nil || len(genericNames) == 0 {
		return false
	}
	switch value := expression.(type) {
	case *ast.SimpleTypeExpression:
		return value.Name != nil && genericNames[value.Name.Name]
	case *ast.GenericTypeExpression:
		if typeExpressionUsesGeneric(value.Base, genericNames) {
			return true
		}
		for _, argument := range value.Arguments {
			if typeExpressionUsesGeneric(argument, genericNames) {
				return true
			}
		}
	case *ast.FunctionTypeExpression:
		for _, parameter := range value.ParamTypes {
			if typeExpressionUsesGeneric(parameter, genericNames) {
				return true
			}
		}
		return typeExpressionUsesGeneric(value.ReturnType, genericNames)
	case *ast.NullableTypeExpression:
		return typeExpressionUsesGeneric(value.InnerType, genericNames)
	case *ast.ResultTypeExpression:
		return typeExpressionUsesGeneric(value.InnerType, genericNames)
	case *ast.UnionTypeExpression:
		for _, member := range value.Members {
			if typeExpressionUsesGeneric(member, genericNames) {
				return true
			}
		}
	}
	return false
}

func collectGlobalTypes(module *ast.Module, aliases map[string]string) map[string]string {
	result := make(map[string]string)
	for _, statement := range module.Body {
		assignment, ok := statement.(*ast.AssignmentExpression)
		if !ok {
			continue
		}
		name, annotation, ok := assignmentTargetInfo(assignment.Left)
		if !ok {
			continue
		}
		if annotation != nil {
			result[name] = normalizeTypeAlias(typeName(annotation), aliases, make(map[string]bool))
			continue
		}
		result[name] = literalTypeName(assignment.Right)
	}
	return result
}

func assignmentTargetInfo(target ast.AssignmentTarget) (string, ast.TypeExpression, bool) {
	switch value := target.(type) {
	case *ast.Identifier:
		return value.Name, nil, true
	case *ast.TypedPattern:
		name, ok := patternBindingName(value.Pattern)
		return name, value.TypeAnnotation, ok
	default:
		return "", nil, false
	}
}

func patternBindingName(pattern ast.Pattern) (string, bool) {
	identifier, ok := pattern.(*ast.Identifier)
	if !ok || identifier == nil {
		return "", false
	}
	return identifier.Name, true
}

func literalTypeName(expression ast.Expression) string {
	switch value := expression.(type) {
	case *ast.IntegerLiteral:
		return integerTypeName(value.IntegerType)
	case *ast.FloatLiteral:
		if value.FloatType != nil && *value.FloatType == ast.FloatTypeF32 {
			return "f32"
		}
		return "f64"
	case *ast.StringLiteral:
		return "String"
	case *ast.BooleanLiteral:
		return "bool"
	case *ast.CharLiteral:
		return "char"
	case *ast.NilLiteral:
		return "nil"
	default:
		return "dynamic"
	}
}

func integerTypeName(value *ast.IntegerType) string {
	if value == nil {
		return "i32"
	}
	return string(*value)
}

func integerAux(value *ast.IntegerType) uint32 {
	if value == nil {
		return 0
	}
	order := []ast.IntegerType{
		ast.IntegerTypeI8, ast.IntegerTypeI16, ast.IntegerTypeI32, ast.IntegerTypeI64, ast.IntegerTypeI128,
		ast.IntegerTypeU8, ast.IntegerTypeU16, ast.IntegerTypeU32, ast.IntegerTypeU64, ast.IntegerTypeU128,
	}
	for index, candidate := range order {
		if *value == candidate {
			return uint32(index + 1)
		}
	}
	return math.MaxUint32
}

func floatAux(value *ast.FloatType) uint32 {
	if value != nil && *value == ast.FloatTypeF32 {
		return 1
	}
	return 2
}

func signedMagnitude(value *big.Int) []byte {
	if value == nil || value.Sign() == 0 {
		return []byte{0}
	}
	abs := new(big.Int).Abs(value).Bytes()
	sign := byte(0)
	if value.Sign() < 0 {
		sign = 1
	}
	return append([]byte{sign}, abs...)
}

func (lower *lowerer) emitLiteral(node ast.Expression) (uint32, bool, error) {
	var tag, aux uint32
	var data []byte
	typeName := literalTypeName(node)
	switch value := node.(type) {
	case *ast.IntegerLiteral:
		var err error
		typeName, tag, aux, data, err = lower.integerLiteralEncoding(value)
		if err != nil {
			return 0, true, err
		}
	case *ast.FloatLiteral:
		tag, aux = semanticabi.TagKindFloat, floatAux(value.FloatType)
		data = make([]byte, 8)
		binary.LittleEndian.PutUint64(data, math.Float64bits(value.Value))
	case *ast.StringLiteral:
		tag, data = semanticabi.TagKindString, []byte(value.Value)
	case *ast.BooleanLiteral:
		tag, data = semanticabi.TagKindBool, []byte{0}
		if value.Value {
			data[0] = 1
		}
	case *ast.CharLiteral:
		tag, data = semanticabi.TagKindChar, []byte(value.Value)
	case *ast.NilLiteral:
		tag = semanticabi.TagKindNil
	default:
		return 0, false, nil
	}
	typeID := lower.tables.typeIndex(typeName)
	register := lower.newRegister(typeID)
	constant := lower.tables.constant(tag, aux, data)
	if err := lower.emit(node, semanticabi.OpLoadConst, register, constant); err != nil {
		return 0, true, err
	}
	return register, true, nil
}

func (lower *lowerer) emitVoid(node ast.Node) (uint32, error) {
	typeID := lower.tables.typeIndex("void")
	register := lower.newRegister(typeID)
	constant := lower.tables.constant(semanticabi.TagKindVoid, 0, nil)
	return register, lower.emit(node, semanticabi.OpLoadConst, register, constant)
}

func (lower *lowerer) emitNil(node ast.Node) (uint32, error) {
	typeID := lower.tables.typeIndex("nil")
	register := lower.newRegister(typeID)
	constant := lower.tables.constant(semanticabi.TagKindNil, 0, nil)
	return register, lower.emit(node, semanticabi.OpLoadConst, register, constant)
}

func (lower *lowerer) dynamicType() uint32 { return lower.tables.typeIndex("dynamic") }
func (lower *lowerer) boolType() uint32    { return lower.tables.typeIndex("bool") }

func (lower *lowerer) joinTypes(left, right uint32) uint32 {
	if left == right {
		return left
	}
	return lower.dynamicType()
}

func expressionName(expression ast.Expression) string {
	switch value := expression.(type) {
	case *ast.Identifier:
		return value.Name
	case *ast.MemberAccessExpression:
		left, right := expressionName(value.Object), expressionName(value.Member)
		if left != "" && right != "" {
			return left + "." + right
		}
	}
	return ""
}

func (lower *lowerer) hostCapability(callee ast.Expression) (string, string, uint32, ast.Expression, bool) {
	name := expressionName(callee)
	switch name {
	case "__able_mutex_new":
		return "able.host.mutex.new", "dynamic", uint32(semanticabi.ProgramEffectMutex), nil, true
	case "__able_mutex_lock":
		return "able.host.mutex.lock", "void", uint32(semanticabi.ProgramEffectMutex), nil, true
	case "__able_mutex_unlock":
		return "able.host.mutex.unlock", "void", uint32(semanticabi.ProgramEffectMutex), nil, true
	case "__able_channel_new":
		return "able.host.channel.new", "dynamic", uint32(semanticabi.ProgramEffectChannel), nil, true
	case "__able_channel_send":
		return "able.host.channel.send", "void", uint32(semanticabi.ProgramEffectChannel), nil, true
	case "__able_channel_receive":
		return "able.host.channel.receive", "dynamic", uint32(semanticabi.ProgramEffectChannel), nil, true
	case "__able_channel_try_send":
		return "able.host.channel.try_send", "bool", uint32(semanticabi.ProgramEffectChannel), nil, true
	case "__able_channel_try_receive":
		return "able.host.channel.try_receive", "dynamic", uint32(semanticabi.ProgramEffectChannel), nil, true
	case "__able_channel_close":
		return "able.host.channel.close", "void", uint32(semanticabi.ProgramEffectChannel), nil, true
	case "__able_channel_is_closed":
		return "able.host.channel.is_closed", "bool", uint32(semanticabi.ProgramEffectChannel), nil, true
	}
	if receiverName, member, ok := splitQualified(name); ok {
		if receiver, found := lower.lookup(receiverName); found {
			receiverType := lower.image.Strings[lower.image.Types[receiver.typeID].Name]
			if index := strings.IndexByte(receiverType, '<'); index >= 0 {
				receiverType = receiverType[:index]
			}
			switch {
			case (receiverType == "Mutex" || receiverType == "KernelMutex") &&
				member == "lock":
				return "able.host.mutex.lock", "void", uint32(semanticabi.ProgramEffectMutex), ast.ID(receiverName), true
			case (receiverType == "Mutex" || receiverType == "KernelMutex") &&
				member == "unlock":
				return "able.host.mutex.unlock", "void", uint32(semanticabi.ProgramEffectMutex), ast.ID(receiverName), true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member == "send":
				return "able.host.channel.send", "void", uint32(semanticabi.ProgramEffectChannel), ast.ID(receiverName), true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member == "receive":
				return "able.host.channel.receive", "dynamic", uint32(semanticabi.ProgramEffectChannel), ast.ID(receiverName), true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member == "try_send":
				return "able.host.channel.try_send", "bool", uint32(semanticabi.ProgramEffectChannel), ast.ID(receiverName), true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member == "try_receive":
				return "able.host.channel.try_receive", "dynamic", uint32(semanticabi.ProgramEffectChannel), ast.ID(receiverName), true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member == "close":
				return "able.host.channel.close", "void", uint32(semanticabi.ProgramEffectChannel), ast.ID(receiverName), true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member == "is_closed":
				return "able.host.channel.is_closed", "bool", uint32(semanticabi.ProgramEffectChannel), ast.ID(receiverName), true
			}
		}
	}
	switch name {
	case "print":
		return "able.host.print", "void", uint32(semanticabi.ProgramEffectNativeCall), nil, true
	case "future_yield":
		return "able.host.future.yield", "void", uint32(semanticabi.ProgramEffectFuture), nil, true
	case "future_cancelled":
		return "able.host.future.cancelled", "bool", uint32(semanticabi.ProgramEffectFuture), nil, true
	case "future_flush":
		return "able.host.future.flush", "void", uint32(semanticabi.ProgramEffectFuture), nil, true
	case "future_pending_tasks":
		return "able.host.future.pending_tasks", "i32", uint32(semanticabi.ProgramEffectFuture), nil, true
	}
	if qualifier, member, ok := splitQualified(name); ok &&
		qualifier == "Channel" &&
		(lower.imports[qualifier] == "able.kernel" ||
			lower.imports[qualifier] == "able.concurrency") &&
		member == "new" {
		return "able.host.channel.new", "dynamic", uint32(semanticabi.ProgramEffectChannel), nil, true
	}
	if qualifier, member, ok := splitQualified(name); ok &&
		qualifier == "Mutex" && lower.imports[qualifier] == "able.kernel" &&
		member == "new" {
		return "able.host.mutex.new", "Mutex", uint32(semanticabi.ProgramEffectMutex), nil, true
	}
	if memberCall, ok := callee.(*ast.MemberAccessExpression); ok {
		member, memberErr := requireIdentifier(memberCall.Member)
		if memberErr == nil {
			receiverType := lower.receiverTypeName(memberCall.Object)
			switch {
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member.Name == "send":
				return "able.host.channel.send", "void", uint32(semanticabi.ProgramEffectChannel), memberCall.Object, true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member.Name == "receive":
				return "able.host.channel.receive", "dynamic", uint32(semanticabi.ProgramEffectChannel), memberCall.Object, true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member.Name == "try_send":
				return "able.host.channel.try_send", "bool", uint32(semanticabi.ProgramEffectChannel), memberCall.Object, true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member.Name == "try_receive":
				return "able.host.channel.try_receive", "dynamic", uint32(semanticabi.ProgramEffectChannel), memberCall.Object, true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member.Name == "close":
				return "able.host.channel.close", "void", uint32(semanticabi.ProgramEffectChannel), memberCall.Object, true
			case (receiverType == "Channel" || receiverType == "KernelChannel") &&
				member.Name == "is_closed":
				return "able.host.channel.is_closed", "bool", uint32(semanticabi.ProgramEffectChannel), memberCall.Object, true
			case receiverType == "Future" && member.Name == "cancel":
				return "able.host.future.cancel", "void", uint32(semanticabi.ProgramEffectFuture), memberCall.Object, true
			case receiverType == "Future" && member.Name == "value":
				return "able.host.future.value", "dynamic", uint32(semanticabi.ProgramEffectFuture), memberCall.Object, true
			case receiverType == "Future" && member.Name == "status":
				return "able.host.future.status", "dynamic", uint32(semanticabi.ProgramEffectFuture), memberCall.Object, true
			case (receiverType == "Mutex" || receiverType == "KernelMutex") &&
				member.Name == "lock":
				return "able.host.mutex.lock", "void", uint32(semanticabi.ProgramEffectMutex), memberCall.Object, true
			case (receiverType == "Mutex" || receiverType == "KernelMutex") &&
				member.Name == "unlock":
				return "able.host.mutex.unlock", "void", uint32(semanticabi.ProgramEffectMutex), memberCall.Object, true
			}
		}
	}
	qualified := name
	if qualifier, member, ok := splitQualified(name); ok {
		if packageName, imported := lower.imports[qualifier]; imported {
			qualified = packageName + "." + member
		}
	}
	if effect, ok := lower.hostEffects[qualified]; ok {
		return qualified, effect.ReturnType, uint32(effect.EffectKind), nil, true
	}
	returnType, ok := lower.hostFunctions[qualified]
	return qualified, returnType, uint32(semanticabi.ProgramEffectNativeCall), nil, ok
}

func (lower *lowerer) receiverTypeName(expression ast.Expression) string {
	identifier, ok := expression.(*ast.Identifier)
	if !ok || identifier == nil {
		return ""
	}
	value, ok := lower.lookup(identifier.Name)
	if !ok {
		return ""
	}
	name := lower.image.Strings[lower.image.Types[value.typeID].Name]
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return name
}

func appendUnique(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}

func requireIdentifier(expression ast.Expression) (*ast.Identifier, error) {
	identifier, ok := expression.(*ast.Identifier)
	if !ok || identifier == nil {
		return nil, fmt.Errorf("semanticabi flow: expected identifier, got %T", expression)
	}
	return identifier, nil
}
