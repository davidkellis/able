package interpreter

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) toHostValue(typeExpr ast.TypeExpression, value runtime.Value, targetType reflect.Type) (reflect.Value, error) {
	if value == nil {
		return reflect.Zero(targetType), nil
	}
	for {
		switch v := value.(type) {
		case runtime.InterfaceValue:
			value = v.Underlying
			continue
		case *runtime.InterfaceValue:
			if v != nil {
				value = v.Underlying
				continue
			}
		}
		break
	}
	hostVal, err := i.coerceRuntimeToHost(typeExpr, value, targetType)
	if err != nil {
		return reflect.Value{}, err
	}
	rv := reflect.ValueOf(hostVal)
	if !rv.IsValid() {
		return reflect.Zero(targetType), nil
	}
	if rv.Type().AssignableTo(targetType) {
		return rv, nil
	}
	if rv.Type().ConvertibleTo(targetType) {
		return rv.Convert(targetType), nil
	}
	return reflect.Value{}, fmt.Errorf("extern argument cannot convert %s to %s", rv.Type(), targetType)
}

func (i *Interpreter) coerceRuntimeToHost(typeExpr ast.TypeExpression, value runtime.Value, targetType reflect.Type) (any, error) {
	if typeExpr != nil {
		if expanded := expandTypeAliases(typeExpr, i.typeAliases, nil); expanded != nil {
			typeExpr = expanded
		}
	} else {
		return i.coerceRuntimeByKind(value, targetType)
	}
	switch t := typeExpr.(type) {
	case *ast.UnionTypeExpression:
		for _, member := range t.Members {
			if member == nil {
				continue
			}
			if i.matchesType(member, value) {
				return i.coerceRuntimeToHost(member, value, targetType)
			}
		}
		return i.coerceRuntimeByKind(value, targetType)
	case *ast.NullableTypeExpression:
		if _, ok := value.(runtime.NilValue); ok {
			return nil, nil
		}
		if targetType.Kind() != reflect.Pointer {
			// Struct-to-map coercion routes field targets through interface{},
			// so nullable values should flow through the inner coercion path.
			if targetType.Kind() == reflect.Interface {
				return i.coerceRuntimeToHost(t.InnerType, value, reflect.TypeOf((*any)(nil)).Elem())
			}
			innerVal, err := i.coerceRuntimeToHost(t.InnerType, value, targetType)
			if err == nil {
				return innerVal, nil
			}
			return nil, fmt.Errorf("extern nullable type expects pointer target")
		}
		elemVal, err := i.coerceRuntimeToHost(t.InnerType, value, targetType.Elem())
		if err != nil {
			return nil, err
		}
		ptr := reflect.New(targetType.Elem())
		if elemVal != nil {
			ev := reflect.ValueOf(elemVal)
			if ev.IsValid() && ev.Type().ConvertibleTo(targetType.Elem()) {
				ptr.Elem().Set(ev.Convert(targetType.Elem()))
			}
		}
		return ptr.Interface(), nil
	case *ast.GenericTypeExpression:
		if base, ok := t.Base.(*ast.SimpleTypeExpression); ok && base != nil && normalizeKernelAliasName(base.Name.Name) == "Array" {
			if targetType.Kind() == reflect.Slice && targetType.Elem().Kind() == reflect.Uint8 && externIsArrayU8Type(t) {
				if bytes, ok := externLendU8(value); ok {
					return bytes, nil
				}
			}
			arr, err := i.toArrayValue(value)
			if err != nil {
				return nil, err
			}
			var elemExpr ast.TypeExpression
			if len(t.Arguments) > 0 {
				elemExpr = t.Arguments[0]
			}
			// Struct-to-map coercion routes field targets through interface{}, so array
			// element coercion must tolerate non-slice targets.
			if targetType.Kind() != reflect.Slice {
				out := make([]any, len(arr.Elements))
				for idx, elem := range arr.Elements {
					hostElem, err := i.coerceRuntimeToHost(elemExpr, elem, reflect.TypeOf((*any)(nil)).Elem())
					if err != nil {
						return nil, err
					}
					out[idx] = hostElem
				}
				return out, nil
			}
			elemType := targetType.Elem()
			slice := reflect.MakeSlice(targetType, len(arr.Elements), len(arr.Elements))
			for idx, elem := range arr.Elements {
				hostElem, err := i.coerceRuntimeToHost(elemExpr, elem, elemType)
				if err != nil {
					return nil, err
				}
				ev := reflect.ValueOf(hostElem)
				if !ev.IsValid() {
					continue
				}
				if ev.Type().AssignableTo(elemType) {
					slice.Index(idx).Set(ev)
					continue
				}
				if ev.Type().ConvertibleTo(elemType) {
					slice.Index(idx).Set(ev.Convert(elemType))
				}
			}
			return slice.Interface(), nil
		}
	case *ast.SimpleTypeExpression:
		name := normalizeKernelAliasName(t.Name.Name)
		switch name {
		case "String":
			return i.coerceStringValue(value)
		case "bool":
			if v, ok := value.(runtime.BoolValue); ok {
				return v.Val, nil
			}
		case "char":
			if v, ok := value.(runtime.CharValue); ok {
				return v.Val, nil
			}
		case "IoHandle", "ProcHandle":
			if hv, ok := value.(*runtime.HostHandleValue); ok && hv != nil {
				return hv.Value, nil
			}
			return nil, nil
		case "f32", "f64":
			if f, ok := value.(runtime.FloatValue); ok {
				return f.Val, nil
			}
			if f, ok := value.(*runtime.FloatValue); ok && f != nil {
				return f.Val, nil
			}
			if iv, ok := value.(runtime.IntegerValue); ok {
				return bigIntToFloat(iv.BigInt()), nil
			}
			if iv, ok := value.(*runtime.IntegerValue); ok && iv != nil {
				return bigIntToFloat(iv.BigInt()), nil
			}
		case "i8", "i16", "i32", "i64":
			return coerceIntValue(value, name)
		case "u8", "u16", "u32", "u64":
			return coerceUintValue(value, name)
		case "i128", "u128":
			return coerceBigInt(value)
		}
		if def, ok := i.lookupStructDefinition(name); ok {
			return i.structToHostValue(def, value)
		}
	}
	if targetType.Kind() == reflect.Interface {
		return value, nil
	}
	return nil, fmt.Errorf("unsupported extern argument type")
}

func (i *Interpreter) coerceRuntimeByKind(value runtime.Value, targetType reflect.Type) (any, error) {
	switch targetType.Kind() {
	case reflect.String:
		return i.coerceStringValue(value)
	case reflect.Bool:
		if v, ok := value.(runtime.BoolValue); ok {
			return v.Val, nil
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		num, err := toInt64(value)
		if err != nil {
			return nil, err
		}
		return reflect.ValueOf(num).Convert(targetType).Interface(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		num, err := toUint64(value)
		if err != nil {
			return nil, err
		}
		return reflect.ValueOf(num).Convert(targetType).Interface(), nil
	case reflect.Float32, reflect.Float64:
		if f, ok := value.(runtime.FloatValue); ok {
			return reflect.ValueOf(f.Val).Convert(targetType).Interface(), nil
		}
		if f, ok := value.(*runtime.FloatValue); ok && f != nil {
			return reflect.ValueOf(f.Val).Convert(targetType).Interface(), nil
		}
	case reflect.Interface:
		return value, nil
	case reflect.Pointer:
		if _, ok := value.(runtime.NilValue); ok {
			return nil, nil
		}
		elemVal, err := i.coerceRuntimeByKind(value, targetType.Elem())
		if err != nil {
			return nil, err
		}
		ptr := reflect.New(targetType.Elem())
		ev := reflect.ValueOf(elemVal)
		if ev.IsValid() && ev.Type().ConvertibleTo(targetType.Elem()) {
			ptr.Elem().Set(ev.Convert(targetType.Elem()))
		}
		return ptr.Interface(), nil
	case reflect.Slice:
		arr, err := i.toArrayValue(value)
		if err != nil {
			return nil, err
		}
		elemType := targetType.Elem()
		slice := reflect.MakeSlice(targetType, len(arr.Elements), len(arr.Elements))
		for idx, elem := range arr.Elements {
			hostElem, err := i.coerceRuntimeByKind(elem, elemType)
			if err != nil {
				return nil, err
			}
			ev := reflect.ValueOf(hostElem)
			if ev.IsValid() && ev.Type().ConvertibleTo(elemType) {
				slice.Index(idx).Set(ev.Convert(elemType))
			}
		}
		return slice.Interface(), nil
	}
	return nil, fmt.Errorf("unsupported extern argument type")
}

func (i *Interpreter) fromHostResults(def *ast.ExternFunctionBody, results []reflect.Value) (runtime.Value, error) {
	if def == nil || def.Signature == nil {
		return runtime.NilValue{}, nil
	}
	if ret, ok := def.Signature.ReturnType.(*ast.ResultTypeExpression); ok {
		if len(results) != 2 {
			return nil, fmt.Errorf("extern result expects two return values")
		}
		// A host error is the Able Error result of the call, not a raise
		// (spec 16.2, 16.3).
		errVal := results[1]
		if !errVal.IsNil() {
			if err, ok := errVal.Interface().(error); ok {
				return runtime.ErrorValue{Message: err.Error()}, nil
			}
			return runtime.ErrorValue{Message: "extern host error"}, nil
		}
		return i.fromHostValue(ret.InnerType, results[0])
	}
	if len(results) == 0 || def.Signature.ReturnType == nil {
		return runtime.VoidValue{}, nil
	}
	return i.fromHostValue(def.Signature.ReturnType, results[0])
}

func (i *Interpreter) fromHostValue(typeExpr ast.TypeExpression, value reflect.Value) (runtime.Value, error) {
	if typeExpr != nil {
		if expanded := expandTypeAliases(typeExpr, i.typeAliases, nil); expanded != nil {
			typeExpr = expanded
		}
	}
	for value.IsValid() && value.Kind() == reflect.Interface {
		if value.IsNil() {
			value = reflect.Value{}
			break
		}
		value = value.Elem()
	}
	if !value.IsValid() {
		if _, ok := typeExpr.(*ast.NullableTypeExpression); ok {
			return runtime.NilValue{}, nil
		}
		if simple, ok := typeExpr.(*ast.SimpleTypeExpression); ok && simple != nil {
			if normalizeKernelAliasName(simple.Name.Name) == "void" {
				return runtime.VoidValue{}, nil
			}
		}
		if _, ok := typeExpr.(*ast.UnionTypeExpression); !ok {
			return nil, fmt.Errorf("extern value is nil")
		}
	}
	switch t := typeExpr.(type) {
	case *ast.UnionTypeExpression:
		if preferred := externUnionPreferredMemberForHostValue(t, value); preferred != nil {
			if converted, err := i.fromHostValue(preferred, value); err == nil {
				return converted, nil
			}
		}
		memberErrors := make([]string, 0, len(t.Members))
		for _, member := range t.Members {
			if member == nil {
				continue
			}
			converted, err := i.fromHostValue(member, value)
			if err == nil {
				return converted, nil
			}
			memberErrors = append(memberErrors, fmt.Sprintf("%s: %v", typeKey(member), err))
		}
		if len(memberErrors) > 0 {
			return nil, fmt.Errorf("unsupported extern return type %s (%s)", typeKey(t), strings.Join(memberErrors, "; "))
		}
		return runtime.NilValue{}, nil
	case *ast.NullableTypeExpression:
		if value.Kind() == reflect.Pointer {
			if value.IsNil() {
				return runtime.NilValue{}, nil
			}
			return i.fromHostValue(t.InnerType, value.Elem())
		}
		if value.Kind() == reflect.Invalid {
			return runtime.NilValue{}, nil
		}
		return i.fromHostValue(t.InnerType, value)
	case *ast.GenericTypeExpression:
		if base, ok := t.Base.(*ast.SimpleTypeExpression); ok && base != nil && normalizeKernelAliasName(base.Name.Name) == "Array" {
			if value.Kind() != reflect.Slice {
				return nil, fmt.Errorf("extern expected slice result")
			}
			if externIsArrayU8Type(t) {
				if bytes, ok := externReflectU8SliceBytes(value); ok {
					return i.newOwnedU8ArrayValueFromBytes(bytes), nil
				}
			}
			if externIsArrayStringType(t) {
				if result, ok := externReflectStringSliceResult(i, value); ok {
					return result, nil
				}
			}
			var elemExpr ast.TypeExpression
			if len(t.Arguments) > 0 {
				elemExpr = t.Arguments[0]
			}
			elements := make([]runtime.Value, value.Len())
			for idx := 0; idx < value.Len(); idx++ {
				elemVal, err := i.fromHostValue(elemExpr, value.Index(idx))
				if err != nil {
					return nil, err
				}
				elements[idx] = elemVal
			}
			return i.newArrayValue(elements, len(elements)), nil
		}
		return nil, fmt.Errorf("unsupported extern return type %s", typeKey(t))
	case *ast.SimpleTypeExpression:
		name := normalizeKernelAliasName(t.Name.Name)
		switch name {
		case "String":
			if result, ok := externReflectStringResult(value); ok {
				return result, nil
			}
			return runtime.StringValue{Val: fmt.Sprint(value.Interface())}, nil
		case "bool":
			if value.Kind() == reflect.Bool {
				return runtime.BoolValue{Val: value.Bool()}, nil
			}
		case "char":
			switch value.Kind() {
			case reflect.Int32, reflect.Int, reflect.Int64:
				return runtime.CharValue{Val: rune(value.Int())}, nil
			}
		case "IoHandle", "ProcHandle":
			return runtime.NewHostHandleValue(name, value.Interface())
		case "f32", "f64":
			if value.Kind() == reflect.Float32 || value.Kind() == reflect.Float64 {
				return runtime.FloatValue{Val: value.Convert(reflect.TypeOf(float64(0))).Float(), TypeSuffix: runtime.FloatType(name)}, nil
			}
		case "i8", "i16", "i32", "i64":
			if value.Kind() >= reflect.Int && value.Kind() <= reflect.Int64 {
				if name == "i32" {
					return boxedOrSmallIntegerValue(runtime.IntegerI32, value.Int()), nil
				}
				return runtime.NewSmallInt(value.Int(), runtime.IntegerType(name)), nil
			}
		case "u8", "u16", "u32":
			if value.Kind() >= reflect.Uint && value.Kind() <= reflect.Uint64 {
				return boxedOrSmallIntegerValue(runtime.IntegerType(name), int64(value.Uint())), nil
			}
		case "u64", "usize":
			if value.Kind() >= reflect.Uint && value.Kind() <= reflect.Uint64 {
				uintVal := value.Uint()
				if uintVal <= math.MaxInt64 {
					return runtime.NewSmallInt(int64(uintVal), runtime.IntegerType(name)), nil
				}
				return runtime.NewBigIntValue(bigIntFromUint(uintVal), runtime.IntegerType(name)), nil
			}
		case "i128", "u128":
			if value.Kind() == reflect.Pointer {
				if bi, ok := value.Interface().(*big.Int); ok && bi != nil {
					return runtime.NewBigIntValue(new(big.Int).Set(bi), runtime.IntegerType(name)), nil
				}
			}
		case "void":
			return runtime.VoidValue{}, nil
		}
		if def, ok := i.lookupStructDefinition(name); ok {
			return i.structFromHostValue(def, value)
		}
		if unionDef, ok := i.unionDefinitions[name]; ok && unionDef != nil && unionDef.Node != nil {
			unionExpr := &ast.UnionTypeExpression{Members: unionDef.Node.Variants}
			return i.fromHostValue(unionExpr, value)
		}
	}
	return nil, fmt.Errorf("unsupported extern return type %s", typeKey(typeExpr))
}

func (i *Interpreter) lookupStructDefinition(name string) (*runtime.StructDefinitionValue, bool) {
	if i == nil || i.global == nil {
		return nil, false
	}
	if pkgName, structName, ok := i.qualifiedStructLookupName(name); ok {
		if def, ok := i.lookupStructDefinitionInPackage(pkgName, structName); ok {
			return def, true
		}
	}
	if def, ok := i.global.StructDefinition(name); ok && def != nil {
		return def, true
	}
	if val, err := i.global.Get(name); err == nil {
		if def, conv := toStructDefinitionValue(val, name); conv == nil && def != nil {
			return def, true
		}
	}
	if def, ok := i.lookupStructDefinitionInPackage(i.currentPackage, name); ok {
		return def, true
	}
	seen := map[string]struct{}{}
	if i.currentPackage != "" {
		seen[i.currentPackage] = struct{}{}
	}
	for pkgName := range i.packageEnvs {
		if _, ok := seen[pkgName]; ok {
			continue
		}
		seen[pkgName] = struct{}{}
		if def, ok := i.lookupStructDefinitionInPackage(pkgName, name); ok {
			return def, true
		}
	}
	for pkgName := range i.dynamicPackageEnvs {
		if _, ok := seen[pkgName]; ok {
			continue
		}
		seen[pkgName] = struct{}{}
		if def, ok := i.lookupStructDefinitionInPackage(pkgName, name); ok {
			return def, true
		}
	}
	for pkgName := range i.packageRegistry {
		if _, ok := seen[pkgName]; ok {
			continue
		}
		seen[pkgName] = struct{}{}
		if def, ok := i.lookupStructDefinitionInPackage(pkgName, name); ok {
			return def, true
		}
	}
	return nil, false
}

func (i *Interpreter) qualifiedStructLookupName(name string) (string, string, bool) {
	if i == nil {
		return "", "", false
	}
	name = strings.TrimSpace(name)
	if name == "" || !strings.Contains(name, ".") {
		return "", "", false
	}
	bestPkg := ""
	consider := func(pkgName string) {
		pkgName = strings.TrimSpace(pkgName)
		if pkgName == "" {
			return
		}
		candidates := []string{pkgName}
		parts := strings.Split(pkgName, ".")
		if len(parts) >= 2 && parts[len(parts)-1] == parts[len(parts)-2] {
			collapsed := strings.Join(parts[:len(parts)-1], ".")
			if collapsed != "" && collapsed != pkgName {
				candidates = append(candidates, collapsed)
			}
		}
		for _, candidate := range candidates {
			if !strings.HasPrefix(name, candidate+".") {
				continue
			}
			if len(candidate) > len(bestPkg) {
				bestPkg = candidate
			}
		}
	}
	consider(i.currentPackage)
	for pkgName := range i.packageEnvs {
		consider(pkgName)
	}
	for pkgName := range i.dynamicPackageEnvs {
		consider(pkgName)
	}
	for pkgName := range i.packageRegistry {
		consider(pkgName)
	}
	if bestPkg == "" {
		return "", "", false
	}
	pkgName := bestPkg
	if pkgName != "" {
		for _, knownPkg := range append([]string{i.currentPackage}, append(append(make([]string, 0, len(i.packageEnvs)), mapKeys(i.packageEnvs)...), append(mapKeys(i.dynamicPackageEnvs), mapKeys(i.packageRegistry)...)...)...) {
			knownPkg = strings.TrimSpace(knownPkg)
			if knownPkg == "" {
				continue
			}
			if knownPkg == bestPkg {
				pkgName = knownPkg
				break
			}
			parts := strings.Split(knownPkg, ".")
			if len(parts) >= 2 && parts[len(parts)-1] == parts[len(parts)-2] {
				collapsed := strings.Join(parts[:len(parts)-1], ".")
				if collapsed == bestPkg {
					pkgName = knownPkg
					break
				}
			}
		}
	}
	structName := strings.TrimSpace(name[len(bestPkg)+1:])
	if structName == "" || strings.Contains(structName, ".") {
		return "", "", false
	}
	return pkgName, structName, true
}

func mapKeys[V any](items map[string]V) []string {
	if len(items) == 0 {
		return nil
	}
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	return keys
}

// LookupStructDefinition searches all known environments and packages for a struct definition.
func (i *Interpreter) LookupStructDefinition(name string) (*runtime.StructDefinitionValue, bool) {
	if i == nil {
		return nil, false
	}
	return i.lookupStructDefinition(name)
}

// SeedStructDefinitions copies discoverable struct definitions into dst.
// It is used by compiled runtimes so static struct lookups can avoid
// registry fallback paths once the interpreter has loaded program packages.
func (i *Interpreter) SeedStructDefinitions(dst *runtime.Environment) int {
	if i == nil || dst == nil {
		return 0
	}
	nameSet := map[string]struct{}{}
	collect := func(name string, val runtime.Value) {
		name = strings.TrimSpace(name)
		if name == "" || val == nil {
			return
		}
		if _, err := toStructDefinitionValue(val, name); err != nil {
			return
		}
		nameSet[name] = struct{}{}
	}
	if i.global != nil {
		for name, val := range i.global.Snapshot() {
			collect(name, val)
		}
		for name := range i.global.StructSnapshot() {
			name = strings.TrimSpace(name)
			if name != "" {
				nameSet[name] = struct{}{}
			}
		}
	}
	for _, bucket := range i.packageRegistry {
		for name, val := range bucket {
			collect(name, val)
		}
	}
	for _, env := range i.packageEnvs {
		if env == nil {
			continue
		}
		for name, val := range env.Snapshot() {
			collect(name, val)
		}
		for name := range env.StructSnapshot() {
			name = strings.TrimSpace(name)
			if name != "" {
				nameSet[name] = struct{}{}
			}
		}
	}
	for _, env := range i.dynamicPackageEnvs {
		if env == nil {
			continue
		}
		for name, val := range env.Snapshot() {
			collect(name, val)
		}
		for name := range env.StructSnapshot() {
			name = strings.TrimSpace(name)
			if name != "" {
				nameSet[name] = struct{}{}
			}
		}
	}
	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	sort.Strings(names)

	seeded := 0
	for _, name := range names {
		if _, ok := dst.StructDefinition(name); ok {
			continue
		}
		def, ok := i.lookupStructDefinition(name)
		if !ok || def == nil {
			continue
		}
		dst.DefineStruct(name, def)
		seeded++
		if def.Node != nil && def.Node.ID != nil && def.Node.ID.Name != "" && def.Node.ID.Name != name {
			canonical := def.Node.ID.Name
			if _, ok := dst.StructDefinition(canonical); !ok {
				dst.DefineStruct(canonical, def)
				seeded++
			}
		}
	}
	return seeded
}

func (i *Interpreter) lookupStructDefinitionInPackage(pkgName, name string) (*runtime.StructDefinitionValue, bool) {
	if i == nil || name == "" || pkgName == "" {
		return nil, false
	}
	if env := i.PackageEnvironment(pkgName); env != nil {
		if def, ok := env.StructDefinition(name); ok && def != nil {
			return def, true
		}
		if val, err := env.Get(name); err == nil {
			if def, conv := toStructDefinitionValue(val, name); conv == nil && def != nil {
				return def, true
			}
		}
	}
	bucket, ok := i.packageRegistry[pkgName]
	if !ok || bucket == nil {
		return nil, false
	}
	val, ok := bucket[name]
	if !ok {
		return nil, false
	}
	def, conv := toStructDefinitionValue(val, name)
	if conv == nil && def != nil {
		return def, true
	}
	return nil, false
}

func (i *Interpreter) structToHostValue(def *runtime.StructDefinitionValue, value runtime.Value) (any, error) {
	if def == nil || def.Node == nil || def.Node.ID == nil {
		return nil, fmt.Errorf("struct definition missing")
	}
	if def.Node.Kind == ast.StructKindSingleton || len(def.Node.Fields) == 0 {
		return def.Node.ID.Name, nil
	}
	var inst *runtime.StructInstanceValue
	switch v := value.(type) {
	case *runtime.StructInstanceValue:
		inst = v
	case *runtime.StructDefinitionValue:
		if v != nil && v.Node != nil && v.Node.ID != nil && v.Node.ID.Name == def.Node.ID.Name {
			return def.Node.ID.Name, nil
		}
	}
	if inst == nil {
		return nil, fmt.Errorf("expected %s struct instance", def.Node.ID.Name)
	}
	if def.Node.Kind == ast.StructKindPositional && len(inst.Positional) > 0 {
		out := make([]any, len(inst.Positional))
		for idx, elem := range inst.Positional {
			var fieldType ast.TypeExpression
			if idx < len(def.Node.Fields) && def.Node.Fields[idx] != nil {
				fieldType = def.Node.Fields[idx].FieldType
			}
			hostElem, err := i.coerceRuntimeToHost(fieldType, elem, reflect.TypeOf((*any)(nil)).Elem())
			if err != nil {
				return nil, err
			}
			out[idx] = hostElem
		}
		return out, nil
	}
	out := make(map[string]any)
	for _, field := range def.Node.Fields {
		if field == nil || field.Name == nil {
			continue
		}
		fieldName := field.Name.Name
		fieldVal, ok := structNamedFieldValue(inst, fieldName)
		if !ok {
			if field.FieldType != nil {
				if _, ok := field.FieldType.(*ast.NullableTypeExpression); ok {
					out[fieldName] = nil
					continue
				}
			}
			return nil, fmt.Errorf("missing %s.%s", def.Node.ID.Name, fieldName)
		}
		hostVal, err := i.coerceRuntimeToHost(field.FieldType, fieldVal, reflect.TypeOf((*any)(nil)).Elem())
		if err != nil {
			return nil, err
		}
		out[fieldName] = hostVal
	}
	return out, nil
}

func (i *Interpreter) structFromHostValue(def *runtime.StructDefinitionValue, value reflect.Value) (runtime.Value, error) {
	if def == nil || def.Node == nil || def.Node.ID == nil {
		return nil, fmt.Errorf("struct definition missing")
	}
	if value.Kind() == reflect.Invalid {
		return nil, fmt.Errorf("expected %s struct value", def.Node.ID.Name)
	}
	if def.Node.Kind == ast.StructKindSingleton || len(def.Node.Fields) == 0 {
		if value.Kind() == reflect.String && value.String() == def.Node.ID.Name {
			return &runtime.StructInstanceValue{Definition: def, Fields: map[string]runtime.Value{}}, nil
		}
		return nil, fmt.Errorf("expected %s struct value", def.Node.ID.Name)
	}
	if def.Node.Kind == ast.StructKindPositional && value.Kind() == reflect.Slice {
		positional := make([]runtime.Value, value.Len())
		for idx := 0; idx < value.Len(); idx++ {
			var fieldType ast.TypeExpression
			if idx < len(def.Node.Fields) && def.Node.Fields[idx] != nil {
				fieldType = def.Node.Fields[idx].FieldType
			}
			elem, err := i.fromHostValue(fieldType, value.Index(idx))
			if err != nil {
				return nil, err
			}
			positional[idx] = elem
		}
		return &runtime.StructInstanceValue{Definition: def, Positional: positional}, nil
	}
	fields := make(map[string]runtime.Value)
	if value.Kind() == reflect.Map {
		for _, field := range def.Node.Fields {
			if field == nil || field.Name == nil {
				continue
			}
			fieldName := field.Name.Name
			key := reflect.ValueOf(fieldName)
			if key.Type().AssignableTo(value.Type().Key()) {
				key = key.Convert(value.Type().Key())
			} else if key.Type().ConvertibleTo(value.Type().Key()) {
				key = key.Convert(value.Type().Key())
			} else {
				continue
			}
			entry := value.MapIndex(key)
			if !entry.IsValid() {
				if field.FieldType != nil {
					if _, ok := field.FieldType.(*ast.NullableTypeExpression); ok {
						fields[fieldName] = runtime.NilValue{}
						continue
					}
				}
				return nil, fmt.Errorf("missing %s.%s", def.Node.ID.Name, fieldName)
			}
			converted, err := i.fromHostValue(field.FieldType, entry)
			if err != nil {
				return nil, err
			}
			fields[fieldName] = converted
		}
		return &runtime.StructInstanceValue{Definition: def, Fields: fields}, nil
	}
	if value.Kind() == reflect.Struct {
		for _, field := range def.Node.Fields {
			if field == nil || field.Name == nil {
				continue
			}
			fieldName := field.Name.Name
			entry := value.FieldByName(fieldName)
			if !entry.IsValid() {
				if field.FieldType != nil {
					if _, ok := field.FieldType.(*ast.NullableTypeExpression); ok {
						fields[fieldName] = runtime.NilValue{}
						continue
					}
				}
				return nil, fmt.Errorf("missing %s.%s", def.Node.ID.Name, fieldName)
			}
			converted, err := i.fromHostValue(field.FieldType, entry)
			if err != nil {
				return nil, err
			}
			fields[fieldName] = converted
		}
		return &runtime.StructInstanceValue{Definition: def, Fields: fields}, nil
	}
	return nil, fmt.Errorf("expected %s struct value", def.Node.ID.Name)
}

func (i *Interpreter) coerceStringValue(value runtime.Value) (string, error) {
	switch v := value.(type) {
	case runtime.StringValue:
		return v.Val, nil
	case *runtime.StringValue:
		if v == nil {
			return "", fmt.Errorf("string value is nil")
		}
		return v.Val, nil
	case *runtime.StructInstanceValue:
		if v == nil || v.Definition == nil || v.Definition.Node == nil || v.Definition.Node.ID == nil {
			return "", fmt.Errorf("string value is invalid")
		}
		if v.Definition.Node.ID.Name != "String" {
			return "", fmt.Errorf("expected String struct")
		}
		var bytesVal runtime.Value
		if v.Fields != nil {
			bytesVal = v.Fields["bytes"]
		}
		if bytesVal == nil && len(v.Positional) > 0 {
			bytesVal = v.Positional[0]
		}
		arr, err := i.toArrayValue(bytesVal)
		if err != nil {
			return "", err
		}
		if _, err := i.ensureArrayState(arr, 0); err != nil {
			return "", err
		}
		buf := make([]byte, len(arr.Elements))
		for idx, elem := range arr.Elements {
			num, err := toInt64(elem)
			if err != nil {
				return "", err
			}
			if num < 0 || num > 0xff {
				return "", fmt.Errorf("string byte out of range")
			}
			buf[idx] = byte(num)
		}
		return string(buf), nil
	}
	return "", fmt.Errorf("expected String value")
}

func coerceIntValue(value runtime.Value, kind string) (any, error) {
	num, err := toInt64(value)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "i8":
		return int8(num), nil
	case "i16":
		return int16(num), nil
	case "i32":
		return int32(num), nil
	case "i64":
		return int64(num), nil
	}
	return num, nil
}

func coerceUintValue(value runtime.Value, kind string) (any, error) {
	num, err := toUint64(value)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "u8":
		return uint8(num), nil
	case "u16":
		return uint16(num), nil
	case "u32":
		return uint32(num), nil
	case "u64":
		return uint64(num), nil
	}
	return num, nil
}

func coerceBigInt(value runtime.Value) (any, error) {
	switch v := value.(type) {
	case runtime.IntegerValue:
		return new(big.Int).Set(v.BigInt()), nil
	case *runtime.IntegerValue:
		if v == nil {
			return nil, fmt.Errorf("integer is nil")
		}
		return new(big.Int).Set(v.BigInt()), nil
	}
	return nil, fmt.Errorf("expected integer")
}

func toInt64(value runtime.Value) (int64, error) {
	switch v := value.(type) {
	case runtime.IntegerValue:
		if n, ok := v.ToInt64(); ok {
			return n, nil
		}
	case *runtime.IntegerValue:
		if v != nil {
			if n, ok := v.ToInt64(); ok {
				return n, nil
			}
		}
	}
	return 0, fmt.Errorf("expected integer")
}

func toUint64(value runtime.Value) (uint64, error) {
	switch v := value.(type) {
	case runtime.IntegerValue:
		bi := v.BigInt()
		if bi.IsUint64() {
			return bi.Uint64(), nil
		}
	case *runtime.IntegerValue:
		if v != nil {
			bi := v.BigInt()
			if bi.IsUint64() {
				return bi.Uint64(), nil
			}
		}
	}
	return 0, fmt.Errorf("expected unsigned integer")
}

func bigIntFromUint(val uint64) *big.Int {
	b := new(big.Int)
	b.SetUint64(val)
	return b
}
