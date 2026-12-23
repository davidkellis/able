package graal

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

var typeAliases map[string]ast.TypeExpression
var aliasTemplates map[string]*aliasTemplate
var aliasResolving map[string]bool
var aliasHomes map[string]*pkgScope

type aliasTemplate struct {
	home       *pkgScope
	params     []string
	paramNodes []*ast.GenericParameter
	target     ast.TypeExpression
	where      []*ast.WhereClauseConstraint
}

type kindTag int

const (
	kindVoid kindTag = iota
	kindUnit
	kindLong
	kindFloat
	kindDouble
	kindBool
	kindString
	kindStruct
	kindFuture
	kindArray
	kindResult
	kindOption
	kindNil
	kindInterface
	kindChannel
	kindMutex
	kindDyn
	kindRange
	kindUnion
	kindFunc
	kindIter
	kindNever // Internal type of a path that transfers control without a value.
	kindWide
	kindDefinition
	kindPolyFunc   // Explicitly generic closure; calls demand typed specializations.
	kindFieldValue // Semantic leaf crossing an open nominal-field boundary.
	kindHostHandle // Spec 4.2.1 opaque host identity, never an Able nominal.
)

type valType struct {
	kind         kindTag
	class        string
	elem         *valType
	integerBits  int
	unsigned     bool
	character    bool
	dictionaries []*ifaceLayout
	arguments    []valType
	variants     []valType
	groups       []valType          // Named unions written as members; variants holds their alternatives.
	constructor  *selfConstructor   // Compile-time binding from an explicit HKT self pattern.
	polySource   *genericLambdaPlan // Static binder rules; the shared JVM family is only an ABI.
	openValue    bool               // Explicit dynamically typed API result, without a static receiver contract.
}

func longType() valType          { return valType{kind: kindLong} }
func floatType() valType         { return valType{kind: kindFloat} }
func doubleType() valType        { return valType{kind: kindDouble} }
func (t valType) floating() bool { return t.kind == kindFloat || t.kind == kindDouble }
func (t valType) integer() bool  { return (t.kind == kindLong && !t.character) || t.kind == kindWide }
func (t valType) numeric() bool  { return t.integer() || t.floating() }

func boolType() valType { return valType{kind: kindBool} }
func stringType() valType {
	return valType{kind: kindString, class: "java/lang/String"}
}
func futureType(elem valType) valType {
	elem = valueType(elem)
	return valType{kind: kindFuture, class: futureClass, elem: &elem}
}

func (t valType) futureResult() valType {
	if t.elem == nil {
		panic("future type has no result type")
	}
	return *t.elem
}

func (t valType) same(other valType) bool {
	if t.kind != other.kind || t.class != other.class || t.character != other.character || ((t.kind == kindLong || t.kind == kindWide) && (t.bits() != other.bits() || t.unsigned != other.unsigned)) {
		return false
	}
	if t.kind == kindFunc {
		if len(t.arguments) != len(other.arguments) {
			return false
		}
		for i, parameter := range t.arguments {
			if !parameter.same(other.arguments[i]) {
				return false
			}
		}
	}
	if t.elem == nil || other.elem == nil {
		return t.elem == other.elem
	}
	return t.elem.same(*other.elem)
}

func (t valType) slots() int {
	if t.kind == kindLong || t.kind == kindDouble {
		return 2
	}
	if t.kind == kindVoid {
		return 0
	}
	return 1
}

func (t valType) descriptor() string {
	switch t.kind {
	case kindFloat:
		return "F"
	case kindDouble:
		return "D"
	case kindLong:
		return "J"
	case kindBool:
		return "Z"
	case kindVoid:
		return "V"
	case kindHostHandle, kindFieldValue, kindPolyFunc, kindDefinition, kindWide, kindUnit, kindNil, kindString, kindStruct, kindFuture, kindArray, kindResult, kindOption, kindInterface, kindChannel, kindMutex, kindDyn, kindRange, kindUnion, kindFunc, kindIter:
		return "L" + t.class + ";"
	default:
		return "V"
	}
}

func (t valType) vinfo() vinfo {
	switch t.kind {
	case kindFloat:
		return vinfo{kind: vtFloat}
	case kindDouble:
		return vinfo{kind: vtDouble}
	case kindLong:
		return vinfo{kind: vtLong}
	case kindBool:
		return vinfo{kind: vtInt}
	case kindHostHandle, kindFieldValue, kindPolyFunc, kindDefinition, kindWide, kindUnit, kindNil, kindString, kindStruct, kindFuture, kindArray, kindResult, kindOption, kindInterface, kindChannel, kindMutex, kindDyn, kindRange, kindUnion, kindFunc, kindIter:
		return vinfo{kind: vtObject, class: t.class}
	default:
		return vinfo{kind: vtTop}
	}
}

func methodDesc(params []valType, ret valType) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, param := range params {
		b.WriteString(param.descriptor())
	}
	b.WriteByte(')')
	if ret.kind == kindVoid {
		b.WriteByte('V')
	} else {
		b.WriteString(ret.descriptor())
	}
	return b.String()
}

func initDesc(params int) string {
	return methodDesc(repeatLong(params), valType{kind: kindVoid})
}

func repeatLong(n int) []valType {
	out := make([]valType, n)
	for i := range out {
		out[i] = longType()
	}
	return out
}

type structField struct {
	name string
	typ  valType
}

type structLayout struct {
	owner                *globalScope
	declaration          string
	template             *structTemplate
	name                 string
	className            string
	ambient              bool
	retained             bool // Restored for a value of another program; its methods are not here.
	captures             bool // Restored with the implementations a bounded struct keeps (§10.3.6).
	fields               []structField
	positional           bool
	singleton            bool
	implementsError      bool
	unmetMethods         map[string]error // interface methods whose `where Self: ...` this type fails
	foreignImage         string           // Required original class image for a foreign behavior capability.
	errorMessageJVM      string
	errorCauseJVM        string
	methodImpls          []boundMethod
	genericImpls         []genericImpl
	idPrefix             string
	subst                map[string]valType
	primitiveType        *valType
	runtimeErrorBoundary bool
	kernelErrorKind      string
}

func collectStructs(filename string, module *ast.Module, ifaces map[string]*ifaceLayout, prefix string, seeds ...map[string]*structLayout) (map[string]*structLayout, []*structLayout, error) {
	byName := map[string]*structLayout{}
	if len(seeds) > 0 {
		for name, layout := range seeds[0] {
			byName[name] = layout
		}
	}
	var order []*structLayout
	declared := moduleTypeNames(module)
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.StructDefinition)
		if !ok {
			continue
		}
		if def.ID == nil {
			return nil, nil, fmt.Errorf("%s:%d: struct is missing a name", filename, lineOf(def))
		}
		inferStructFreeGenerics(def, declared, byName, ifaces)
		if len(def.GenericParams) > 0 {
			if err := noteStructTemplate(filename, def, prefix, ifaces); err != nil {
				return nil, nil, err
			}
			continue
		}
		if len(def.WhereClause) > 0 {
			return nil, nil, fmt.Errorf("%s:%d: where clause must name a type parameter", filename, lineOf(def))
		}
		if def.Kind != ast.StructKindNamed && def.Kind != ast.StructKindPositional && def.Kind != ast.StructKindSingleton {
			return nil, nil, fmt.Errorf("%s:%d: only named-field structs are lowered", filename, lineOf(def))
		}
		name := def.ID.Name
		if canonicalFutureStatusName(filename, name) {
			ensureFutureStatusTypes(byName)
			continue
		}
		if _, exists := byName[name]; exists {
			return nil, nil, fmt.Errorf("%s:%d: duplicate struct %s", filename, lineOf(def), name)
		}
		declarationPrefix := dynamicNominalPrefix(prefix, filename, def)
		className := "able/prog/S_" + name
		if declarationPrefix != "" {
			className = "able/prog/S_" + declarationPrefix + "_" + name
		}
		layout := &structLayout{owner: activeGlobals, declaration: foreignNominalDeclaration(filename, def), name: name, className: className, idPrefix: declarationPrefix, positional: def.Kind == ast.StructKindPositional, singleton: def.Kind == ast.StructKindSingleton}
		layout.kernelErrorKind = syncErrorProviderKind(filename, name)
		if runtimeClass := canonicalRuntimeErrorClass(filename, name, module); runtimeClass != "" {
			layout.className = runtimeClass
			layout.runtimeErrorBoundary = true
			className = runtimeClass
		}
		if declaredKernelKind(name) == kindMutex {
			typ := mutexType()
			layout.primitiveType = &typ
		}
		if declaredPrimitiveString(name) {
			typ := stringType()
			layout.primitiveType = &typ
		}
		byName[name] = layout
		allStructs[className] = layout
		if activeGlobals != nil && activeGlobals.home != nil && activeGlobals.home.full == "able.kernel" {
			kernelStructLayouts[name] = layout
		}
		order = append(order, layout)
		if layout.singleton {
			if len(def.Fields) > 0 {
				return nil, nil, fmt.Errorf("%s:%d: singleton struct %s has fields", filename, lineOf(def), name)
			}
		}
	}
	order, err := prepareModuleTypes(filename, module, byName, ifaces, prefix, order)
	if err != nil {
		return nil, nil, err
	}
	// Nominal identity must exist before any field is resolved. This supports
	// forward references and recursive fields without source-order dependence.
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.StructDefinition)
		if !ok || len(def.GenericParams) > 0 || canonicalFutureStatusName(filename, def.ID.Name) {
			continue
		}
		layout := byName[def.ID.Name]
		for i, field := range def.Fields {
			if field == nil {
				return nil, nil, fmt.Errorf("%s:%d: struct field is missing a name", filename, lineOf(def))
			}
			fieldName := ""
			if field.Name != nil {
				fieldName = field.Name.Name
			}
			if layout.positional {
				if fieldName != "" {
					return nil, nil, fmt.Errorf("%s:%d: positional struct %s has a named field", filename, lineOf(field), def.ID.Name)
				}
				fieldName = fmt.Sprintf("f%d", i)
			} else if fieldName == "" {
				return nil, nil, fmt.Errorf("%s:%d: struct field is missing a name", filename, lineOf(def))
			}
			// The checker proved field types' bounds; implementations are
			// not collected yet while struct layouts are.
			structFieldCollection++
			typ, err := resolveTypeEnv(field.FieldType, byName, ifaces, nil)
			structFieldCollection--
			typ = valueType(typ)
			if err != nil {
				return nil, nil, fmt.Errorf("%s:%d: field %s: %w", filename, lineOf(field), fieldName, err)
			}
			if typ.kind == kindVoid {
				return nil, nil, fmt.Errorf("%s:%d: field %s has an unsupported type", filename, lineOf(field), fieldName)
			}
			layout.fields = append(layout.fields, structField{name: fieldName, typ: typ})
			noteHashHandleField(layout, fieldName, field.FieldType)
		}
		if err := validatePrimitiveStringLayout(layout); err != nil {
			return nil, nil, fmt.Errorf("%s:%d: %w", filename, lineOf(def), err)
		}
	}
	for _, layout := range order {
		if err := validateRuntimeErrorBoundary(layout); err != nil {
			return nil, nil, err
		}
	}
	return byName, order, nil
}

type unresolvedTypeName string

func (name unresolvedTypeName) Error() string {
	return fmt.Sprintf("cannot resolve type %s; check its spelling, imports and type arguments", lexicalSourceName(string(name)))
}

func resolveType(t ast.TypeExpression, structs map[string]*structLayout) (valType, error) {
	return resolveTypeEnv(t, structs, nil, nil)
}

func resolveTypeEnv(t ast.TypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	if t == nil {
		return valType{}, fmt.Errorf("missing type")
	}
	if result, ok := t.(*ast.ResultTypeExpression); ok {
		elem, err := resolveTypeEnv(result.InnerType, structs, ifaces, subst)
		if err != nil {
			return valType{}, err
		}
		return outcomeType(kindResult, valueType(elem)), nil
	}
	if nullable, ok := t.(*ast.NullableTypeExpression); ok {
		elem, err := resolveTypeEnv(nullable.InnerType, structs, ifaces, subst)
		if err != nil {
			return valType{}, err
		}
		return nullableTypeOf(valueType(elem)), nil
	}
	if unionExpr, ok := t.(*ast.UnionTypeExpression); ok {
		return resolveInlineUnion(unionExpr, structs, ifaces, subst)
	}
	if fnType, ok := t.(*ast.FunctionTypeExpression); ok {
		return resolveFuncType(fnType, structs, ifaces, subst)
	}
	if generic, ok := t.(*ast.GenericTypeExpression); ok {
		if typ, handled, err := resolveSelfConstructor(generic, structs, ifaces, subst); handled {
			return typ, err
		}
		if base, ok := generic.Base.(*ast.SimpleTypeExpression); ok && base.Name != nil && base.Name.Name == "Iterator" && ifaces["Iterator"] == nil && len(generic.Arguments) == 1 {
			elem, err := resolveTypeEnv(generic.Arguments[0], structs, ifaces, subst)
			if err != nil {
				return valType{}, err
			}
			return generatorType(valueType(elem), structs, ifaces)
		}
		if base, ok := generic.Base.(*ast.SimpleTypeExpression); ok && base.Name != nil && structTemplates[base.Name.Name] == nil && aliasTemplates[base.Name.Name] == nil && (base.Name.Name == "Future" || base.Name.Name == "Channel") && len(generic.Arguments) == 1 {
			elem, err := resolveTypeEnv(generic.Arguments[0], structs, ifaces, subst)
			if base.Name.Name == "Channel" {
				return channelType(valueType(elem)), err
			}
			return futureType(elem), err
		}
		if typ, handled, err := resolveAppliedInterface(generic, structs, ifaces, subst); handled || err != nil {
			return typ, err
		}
		if typ, handled, err := resolveAppliedUnion(generic, structs, ifaces, subst); handled || err != nil {
			return typ, err
		}
		if typ, handled, err := resolveAppliedStruct(generic, structs, ifaces, subst); handled || err != nil {
			return typ, err
		}
		if typ, handled, err := resolveAppliedAlias(generic, structs, ifaces, subst); handled || err != nil {
			return typ, err
		}
		base, ok := generic.Base.(*ast.SimpleTypeExpression)
		if ok && base.Name != nil && base.Name.Name == "Range" && len(generic.Arguments) == 1 {
			// The checker's built-in `Range T`, the type of `a..b` over T.
			elem, err := resolveTypeEnv(generic.Arguments[0], structs, ifaces, subst)
			if err == nil && elem.integer() {
				return rangeType(elem), nil
			}
		}
		if !ok || base.Name == nil {
			return valType{}, unsupportedTypeError(t)
		}
		if base.Name.Name == "Result" && len(generic.Arguments) == 1 {
			// Undeclared, it is the checker's name for `!T` (§11.2.1).
			return resolveTypeEnv(ast.NewResultTypeExpression(generic.Arguments[0]), structs, ifaces, subst)
		}
		if base.Name.Name != "Array" {
			return valType{}, unresolvedTypeName(base.Name.Name)
		}
		if len(generic.Arguments) != 1 {
			return valType{}, fmt.Errorf("Array expects one type argument")
		}
		elem, err := resolveTypeEnv(generic.Arguments[0], structs, ifaces, subst)
		if err != nil {
			return valType{}, err
		}
		return arrayType(valueType(elem)), nil
	}
	simple, ok := t.(*ast.SimpleTypeExpression)
	if !ok || simple.Name == nil {
		return valType{}, unsupportedTypeError(t)
	}
	if typ, ok := resolvedTypes[simple.Name.Name]; ok {
		return typ, nil
	}
	if subst != nil {
		if typ, ok := subst[simple.Name.Name]; ok {
			return typ, nil
		}
	}
	if typ, ok := primitiveInteger(simple.Name.Name); ok {
		return typ, nil
	}
	switch simple.Name.Name {
	case "dyn.Package":
		return dynType(), nil
	case "IoHandle", "ProcHandle":
		return hostHandleType(simple.Name.Name), nil
	case "char":
		return charType(), nil
	case "Mutex":
		if layout := structs[simple.Name.Name]; layout != nil && layout.primitiveType == nil {
			return valType{kind: kindStruct, class: layout.className}, nil
		}
		return mutexType(), nil
	case "f32":
		return floatType(), nil
	case "f64":
		return doubleType(), nil
	case "i64":
		return longType(), nil
	case "bool":
		return boolType(), nil
	case "String", "string":
		return stringType(), nil
	case "nil":
		return nilType(), nil
	case "void":
		return valType{kind: kindVoid}, nil
	case "Error":
		return errorType(), nil
	case "IteratorEnd":
		if layout := structs[simple.Name.Name]; layout != nil {
			return valType{kind: kindStruct, class: layout.className}, nil
		}
		return valType{kind: kindStruct, class: iterEndClass}, nil
	case "Grapheme":
		if layout := structs[simple.Name.Name]; layout != nil {
			return valType{kind: kindStruct, class: layout.className}, nil
		}
		return graphemeValueType(), nil
	default:
		if typ, ok, err := resolveAlias(simple.Name.Name, structs, ifaces, subst); ok || err != nil {
			return typ, err
		}
		if aliasTemplates != nil && aliasTemplates[simple.Name.Name] != nil {
			return valType{}, fmt.Errorf("type %s needs type arguments", simple.Name.Name)
		}
		if iface, ok := ifaces[simple.Name.Name]; ok {
			if len(iface.typeParams) > 0 && iface.template == nil {
				return valType{}, fmt.Errorf("interface %s needs type arguments", iface.name)
			}
			if iface.className == "" {
				return valType{}, fmt.Errorf("interface %s is not lowered yet", iface.name)
			}
			return valType{kind: kindInterface, class: iface.className}, nil
		}
		if layout, ok := structs[simple.Name.Name]; ok {
			if layout.primitiveType != nil {
				return *layout.primitiveType, nil
			}
			return valType{kind: kindStruct, class: layout.className}, nil
		}
		if union, ok := compileUnions[simple.Name.Name]; ok {
			return unionType(union), nil
		}
		return valType{}, unresolvedTypeName(simple.Name.Name)
	}
}

func arrayType(elem valType) valType {
	copied := elem
	return valType{kind: kindArray, class: arrayClassName(elem), elem: &copied}
}

func arrayClassName(elem valType) string {
	switch elem.kind {
	case kindOption, kindResult:
		// Shared Outcome payloads can encode different logical nil values. Their
		// storage helpers must retain the complete element type, including nesting.
		sum := sha256.Sum256([]byte(typeIdentity(elem)))
		return fmt.Sprintf("able/prog/Array_Outcome_%x", sum[:12])
	case kindHostHandle:
		return "able/prog/Array_" + hostHandleName(elem)
	case kindWide:
		return "able/prog/Array_" + elem.integerName()
	case kindFloat:
		return "able/prog/Array_f32"
	case kindDouble:
		return "able/prog/Array_f64"
	case kindLong:
		return "able/prog/Array_" + elem.integerName()
	case kindBool:
		return "able/prog/Array_bool"
	case kindString:
		return "able/prog/Array_String"
	default:
		name := elem.class
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		return "able/prog/Array_" + name
	}
}

func (g *gen) load(slot int, typ valType) {
	if slot < 0 {
		g.loadGlobal(globalFields[-1-slot])
		return
	}
	if cell, ok := g.cellSlot(slot); ok {
		g.a.aload(cell)
		if g.undefinedSlots[slot] != "" {
			g.a.invoke(0xb6, cellClass(typ), "$read", "()"+cellField(typ), true)
		} else {
			g.a.getfield(cellClass(typ), "v", cellField(typ))
		}
		if typ.kind != kindLong && !typ.floating() && typ.kind != kindBool {
			g.a.checkcast(typ.class)
		}
		return
	}
	switch typ.kind {
	case kindFloat, kindDouble:
		g.a.floatLoad(slot, typ.vinfo())
	case kindLong:
		g.a.lload(slot)
	case kindBool:
		g.a.iload(slot)
	default:
		g.a.aload(slot)
	}
}

func (g *gen) store(slot int, typ valType) {
	if slot < 0 {
		field := globalFields[-1-slot]
		if field.dynamic != nil {
			g.storeDynamicGlobal(field, typ)
			return
		}
		if index, ok := g.a.pool.moduleGlobalIndex(field, true); ok {
			g.a.invokeDynamicIndex(index, "("+typ.descriptor()+")V")
			return
		}
		if len(incomingScopedProgram) != 0 {
			g.a.invokeDynamicIndex(g.a.pool.scopedGlobalIndex(field, true), "("+typ.descriptor()+")V")
			return
		}
		g.a.putstatic(programClass, field.jvm, typ.descriptor())
		g.a.iconst(1)
		g.a.putstatic(programClass, field.jvm+"$defined", "Z")
		return
	}
	if cell, ok := g.cellSlot(slot); ok {
		g.storeCell(cell, typ)
		if g.undefinedSlots[slot] != "" {
			g.a.aload(cell)
			g.a.aconstNull()
			g.a.checkcast("java/lang/String")
			g.a.putfield(cellClass(typ), "undefined", "Ljava/lang/String;")
		}
		return
	}
	switch typ.kind {
	case kindFloat, kindDouble:
		g.a.floatStore(slot, typ.vinfo())
	case kindLong:
		g.a.lstore(slot)
	case kindBool:
		g.a.istore(slot)
	default:
		g.a.astore(slot, typ.class)
	}
}

func (g *gen) discard(typ valType) {
	switch typ.kind {
	case kindVoid:
	case kindFloat, kindDouble:
		g.a.floatPop(typ.vinfo())
	case kindLong:
		g.a.popLong()
	case kindBool:
		g.a.popInt()
	default:
		g.a.popCat1()
	}
}

func (g *gen) rawReturn(typ valType) {
	switch typ.kind {
	case kindVoid:
		g.a.retV()
	case kindFloat, kindDouble:
		g.a.floatReturn(typ.vinfo())
	case kindLong:
		g.a.lreturn()
	case kindBool:
		g.a.ireturn()
	default:
		g.a.areturn()
	}
}

func (g *gen) zeroLocal(b binding) {
	if g.scalarArrays != nil && g.scalarArrays.elided[b.slot] {
		return
	}
	if cell, ok := g.cellSlot(b.slot); ok && cell != b.slot {
		g.copyParamToCell(b, cell)
		return
	}
	if b.slot < g.paramSlots {
		return
	}
	if _, ok := g.cellSlot(b.slot); ok {
		g.pushCell(b.typ)
		g.a.astore(b.slot, cellClass(b.typ))
		if name := g.undefinedSlots[b.slot]; name != "" {
			g.a.aload(b.slot)
			g.a.ldcString("Undefined variable '" + sourceVariableName(name) + "'")
			g.a.putfield(cellClass(b.typ), "undefined", "Ljava/lang/String;")
		}
		return
	}
	// Exception scratch slots are overwritten by their handlers before use.
	// Keep verifier types without constructing an unused stack trace.
	if b.typ.class == raisedClass || b.typ.class == breakTargetClass || b.typ.class == "java/lang/Throwable" {
		g.a.aconstNull()
		g.a.checkcast(b.typ.class)
		g.a.astore(b.slot, b.typ.class)
		return
	}
	switch b.typ.kind {
	case kindWide:
		g.a.getstatic(wideClass, "ZERO", b.typ.descriptor())
		g.a.astore(b.slot, b.typ.class)
	case kindUnit:
		g.emitUnit()
		g.a.astore(b.slot, unitClass)
	case kindNil:
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		g.a.astore(b.slot, "java/lang/Object")
	case kindFloat, kindDouble:
		g.a.floatConst(0, b.typ.vinfo())
		g.a.floatStore(b.slot, b.typ.vinfo())
	case kindLong:
		g.a.lconst(0)
		g.a.lstore(b.slot)
	case kindBool:
		g.a.iconst(0)
		g.a.istore(b.slot)
	case kindString:
		g.a.ldcString("")
		g.a.astore(b.slot, b.typ.class)
	case kindStruct:
		g.a.newObject(b.typ.class)
		g.a.dup()
		g.a.invoke(0xb7, b.typ.class, "<init>", "()V", true)
		g.a.astore(b.slot, b.typ.class)
	case kindArray:
		g.a.newObject(b.typ.class)
		g.a.dup()
		g.a.iconst(0)
		g.a.invoke(0xb7, b.typ.class, "<init>", "(I)V", true)
		g.a.astore(b.slot, b.typ.class)
	case kindResult, kindOption:
		g.emitFreshOutcome()
		g.a.astore(b.slot, outcomeClass)
	case kindFieldValue, kindDefinition, kindInterface:
		g.a.aconstNull()
		g.a.checkcast(b.typ.class)
		g.a.astore(b.slot, b.typ.class)
	case kindIter:
		g.a.aconstNull()
		g.a.checkcast(b.typ.class)
		g.a.astore(b.slot, b.typ.class)
	case kindHostHandle, kindFuture, kindChannel, kindMutex:
		g.a.aconstNull()
		g.a.checkcast(b.typ.class)
		g.a.astore(b.slot, b.typ.class)
	case kindDyn:
		g.a.ldcString("")
		g.a.invoke(0xb8, dynClass, "defPackage", "(Ljava/lang/String;)L"+dynPackageClass+";", false)
		g.a.astore(b.slot, dynPackageClass)
	case kindRange:
		g.a.newObject(rangeClass)
		g.a.dup()
		g.a.lconst(0)
		g.a.lconst(0)
		g.a.iconst(0)
		g.a.invoke(0xb7, rangeClass, "<init>", "(JJZ)V", true)
		g.a.astore(b.slot, rangeClass)
	case kindUnion:
		g.a.newObject(b.typ.class)
		g.a.dup()
		g.a.invoke(0xb7, b.typ.class, "<init>", "()V", true)
		g.a.astore(b.slot, b.typ.class)
	case kindPolyFunc, kindFunc:
		g.a.aconstNull()
		g.a.checkcast(b.typ.class)
		g.a.astore(b.slot, b.typ.class)
	}
}

func collectAliases(filename string, module *ast.Module) error {
	if typeAliases == nil {
		typeAliases = map[string]ast.TypeExpression{}
	}
	if module == nil {
		return nil
	}
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.TypeAliasDefinition)
		if !ok {
			continue
		}
		if def.ID == nil || def.ID.Name == "" || def.TargetType == nil {
			return fmt.Errorf("%s:%d: type alias is missing a name", filename, lineOf(def))
		}
		if len(def.GenericParams) == 0 && len(def.WhereClause) > 0 {
			return fmt.Errorf("%s:%d: where clause must name a type parameter", filename, lineOf(def))
		}
		if len(def.GenericParams) > 0 {
			params := make([]string, 0, len(def.GenericParams))
			seen := map[string]bool{}
			for _, param := range def.GenericParams {
				if param == nil || param.Name == nil || param.Name.Name == "" || param.IsInferred {
					return fmt.Errorf("%s:%d: this type alias is not lowered yet", filename, lineOf(def))
				}
				if seen[param.Name.Name] {
					return fmt.Errorf("%s:%d: duplicate type parameter %s", filename, lineOf(param), param.Name.Name)
				}
				seen[param.Name.Name] = true
				params = append(params, param.Name.Name)
			}
			if aliasTemplates == nil {
				aliasTemplates = map[string]*aliasTemplate{}
			}
			if _, exists := aliasTemplates[def.ID.Name]; exists {
				return fmt.Errorf("%s:%d: duplicate type alias %s", filename, lineOf(def), def.ID.Name)
			}
			aliasTemplates[def.ID.Name] = &aliasTemplate{params: params, paramNodes: def.GenericParams, target: def.TargetType, where: def.WhereClause}
			continue
		}
		if _, exists := typeAliases[def.ID.Name]; exists {
			return fmt.Errorf("%s:%d: duplicate type alias %s", filename, lineOf(def), def.ID.Name)
		}
		typeAliases[def.ID.Name] = def.TargetType
	}
	return nil
}

func resolveAlias(name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, bool, error) {
	target, ok := typeAliases[name]
	if !ok {
		return valType{}, false, nil
	}
	if home := aliasHomes[name]; home != nil {
		previous := currentTypes()
		defer previous.activate()
		home.types.activate()
		activeGlobals = previous.globals
		structs, ifaces = home.structs, home.ifaces
		name = home.full + ":" + name
	}
	if aliasResolving[name] {
		return valType{}, true, aliasTerminationError(name)
	}
	if aliasResolving == nil {
		aliasResolving = map[string]bool{}
	}
	aliasResolving[name] = true
	typ, err := resolveTypeEnv(target, structs, ifaces, subst)
	delete(aliasResolving, name)
	if err != nil {
		return valType{}, true, err
	}
	return typ, true, nil
}

func resolveAppliedAlias(generic *ast.GenericTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, bool, error) {
	if generic == nil || aliasTemplates == nil {
		return valType{}, false, nil
	}
	name, ok := typeNameOf(generic.Base)
	if !ok {
		return valType{}, false, nil
	}
	tmpl := aliasTemplates[name]
	if tmpl == nil {
		return valType{}, false, nil
	}
	if len(generic.Arguments) != len(tmpl.params) {
		return valType{}, true, fmt.Errorf("type %s expects %d type arguments", name, len(tmpl.params))
	}
	bound := make(map[string]valType, len(tmpl.params))
	for key, typ := range subst {
		bound[key] = typ
	}
	for i, arg := range generic.Arguments {
		typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
		if err != nil {
			return valType{}, true, err
		}
		bound[tmpl.params[i]] = typ
	}
	// Arguments are a finite source expression and may legitimately apply this
	// same alias again. Only expansion of the alias body is a recursion edge.
	key := fmt.Sprintf("alias:%p", tmpl)
	if aliasResolving[key] {
		return valType{}, true, aliasTerminationError(name)
	}
	if aliasResolving == nil {
		aliasResolving = map[string]bool{}
	}
	aliasResolving[key] = true
	defer delete(aliasResolving, key)
	args := make([]valType, len(tmpl.params))
	for i, paramName := range tmpl.params {
		args[i] = bound[paramName]
	}
	if err := checkAliasBounds(tmpl, args, structs, ifaces); err != nil {
		return valType{}, true, err
	}
	if tmpl.home != nil {
		previous := currentTypes()
		defer previous.activate()
		tmpl.home.types.activate()
		activeGlobals = previous.globals
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	typ, err := resolveTypeEnv(tmpl.target, structs, ifaces, bound)
	if err != nil {
		return valType{}, true, err
	}
	return typ, true, nil
}

func checkAliasBounds(tmpl *aliasTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	return declarationArgumentConstraints(tmpl.home, tmpl.params, tmpl.paramNodes, tmpl.where, args, structs, ifaces)
}

func ifaceNamed(name string, ifaces map[string]*ifaceLayout, structs map[string]*structLayout) *ifaceLayout {
	if name == "" {
		return nil
	}
	if ifaces != nil {
		if iface := ifaces[name]; iface != nil {
			return iface
		}
	}
	typ, ok, err := resolveAlias(name, structs, ifaces, nil)
	if err != nil || !ok || typ.kind != kindInterface {
		return nil
	}
	return interfaceLayoutForClass(ifaces, typ.class)
}

func unsupportedTypeError(t ast.TypeExpression) error {
	encoded, _ := json.Marshal(t)
	return fmt.Errorf("this type is not lowered yet: %s", encoded)
}

// aliasTerminationError reports an alias, or the qualified key of an imported
// one, that expands to itself (§4.7.5).
func aliasTerminationError(name string) error {
	return fmt.Errorf("Type alias expansion does not terminate: '%s' refers to itself", lexicalSourceName(name[strings.LastIndexByte(name, ':')+1:]))
}
