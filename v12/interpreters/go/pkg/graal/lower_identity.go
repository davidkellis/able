package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// emitIdentity lowers `same(a, b)` (spec 14.1.5): both operands are boxed
// and compared by able.prog.Identity, which treats objects by reference and
// numbers, bool, char and String by value (floats by bit pattern).
func (g *gen) emitIdentity(call *ast.FunctionCall) error {
	for _, arg := range call.Arguments {
		typ, err := g.emitExpr(arg)
		if err != nil {
			return err
		}
		if typ.kind == kindVoid {
			g.a.aconstNull()
			continue
		}
		g.identityOperand(typ)
	}
	g.a.invoke(0xb8, "able/prog/Identity", "same", "(Ljava/lang/Object;Ljava/lang/Object;)Z", false)
	return nil
}

// identityOperand leaves the value whose identity counts: a union's held
// value, or the boxed primitive.
func (g *gen) identityOperand(typ valType) {
	if typ.kind == kindUnion && typ.class != "" {
		if g.boxedUnionPayload(typ) {
			return
		}
		g.a.getfield(typ.class, "value", "Ljava/lang/Object;")
		return
	}
	g.box(typ)
}

// emitNativeArrayEquality lowers `==`/`!=` between arrays whose elements are
// stored as JVM primitives or strings, comparing their backing storage
// (spec 14.1.5). Other element types use the kernel's Array implementations.
func (g *gen) emitNativeArrayEquality(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" || left.kind != kindArray || right.kind != kindArray || left.elem == nil || right.elem == nil {
		return false, nil
	}
	if !left.elem.same(*right.elem) || !nativeEqualityElement(*left.elem) {
		return false, nil
	}
	layout := layoutArray(left.class, *left.elem)
	desc, helper := layout.dataDesc, "equal"
	if layout.refClass != "" {
		desc = "[Ljava/lang/Object;"
		if left.elem.kind == kindArray {
			helper = "equalNested"
		}
	}
	for _, operand := range []ast.Expression{expr.Left, expr.Right} {
		got, err := g.emitExpr(operand)
		if err != nil {
			return true, err
		}
		if err := g.coerce(got, left, operand); err != nil {
			return true, err
		}
		g.emitOpenArraySnapshot(left.class)
		g.a.dup()
		g.a.getfield(left.class, "data", layout.dataDesc)
		g.a.swap()
		g.a.getfield(left.class, "size", "I")
	}
	g.a.invoke(0xb8, "able/prog/ArrayEquality", helper, "("+desc+"I"+desc+"I)Z", false)
	if expr.Operator == "!=" {
		g.a.iconst(1)
		return true, g.emitBoolCompare("!=")
	}
	return true, nil
}

func nativeEqualityElement(elem valType) bool {
	switch elem.kind {
	case kindLong:
		return !elem.openValue
	case kindDouble, kindFloat, kindBool, kindString:
		return true
	case kindArray:
		// Nested arrays compare natively when their innermost elements do.
		return elem.elem != nil && nativeEqualityElement(*elem.elem)
	}
	return false
}

// emitEqWithIdentityShortcut calls an Eq implementation unless both operands
// are the same object (spec 14.1.5: for an Eq type, identical operands are
// equal without calling eq). The left operand is already on the stack.
func (g *gen) emitEqWithIdentityShortcut(candidate *callableCandidate, value valType, at ast.Node) (valType, error) {
	if err := g.coerce(value, candidate.params[0], at); err != nil {
		return valType{}, err
	}
	arg, want := candidate.arguments[0], candidate.params[1]
	if err := g.noteExpectedLambda(arg, want); err != nil {
		return valType{}, err
	}
	got, err := g.emitExpected(arg, want)
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(got, want, arg); err != nil {
		return valType{}, err
	}
	call, done := g.fresh("eq_call"), g.fresh("eq_done")
	g.a.dupPair()
	g.a.ifAcmpne(call)
	operands := append([]vinfo(nil), g.a.stack...)
	g.a.popPair()
	g.a.iconst(1)
	g.a.gotoLabel(done)
	g.a.setStack(operands)
	g.a.label(call)
	ret, _, err := g.invokeMemberCandidate(candidate, value, at)
	if err != nil {
		return valType{}, err
	}
	g.a.label(done)
	return ret, nil
}

// identityShortcutOperand reports a value lowered as a JVM reference whose
// identity is the Able object's identity.
func identityShortcutOperand(value valType) bool {
	switch value.kind {
	case kindStruct, kindUnion, kindInterface, kindArray:
		return true
	}
	return false
}

// dupPair duplicates the two single-slot references on top of the stack.
func (a *assembler) dupPair() {
	right := a.pop(vtObject)
	left := a.pop(vtObject)
	a.push(left)
	a.push(right)
	a.push(left)
	a.push(right)
	a.u8(0x5c)
}

// popPair drops the two single-slot references on top of the stack.
func (a *assembler) popPair() {
	a.pop(vtObject)
	a.pop(vtObject)
	a.u8(0x58)
}

// ifAcmpne branches when the two references on top of the stack differ.
func (a *assembler) ifAcmpne(label string) {
	a.pop(vtObject)
	a.pop(vtObject)
	a.branch(0xa6, label)
}

// emitSingletonEquality lowers `==`/`!=` where an operand is a singleton
// struct (spec 14.1.5): equal exactly when the other operand is that
// singleton, whatever union or interface holds it.
func (g *gen) emitSingletonEquality(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" || !g.singletonValue(left) && !g.singletonValue(right) {
		return false, nil
	}
	for _, operand := range []ast.Expression{expr.Left, expr.Right} {
		typ, err := g.emitExpr(operand)
		if err != nil {
			return true, err
		}
		g.identityOperand(typ)
	}
	g.a.invoke(0xb8, "able/prog/Identity", "same", "(Ljava/lang/Object;Ljava/lang/Object;)Z", false)
	if expr.Operator == "!=" {
		g.a.iconst(1)
		return true, g.emitBoolCompare("!=")
	}
	return true, nil
}

func (g *gen) singletonValue(typ valType) bool {
	if typ.kind != kindStruct || typ.class == "" {
		return false
	}
	layout := layoutByClassName(g.structs, typ.class)
	return layout != nil && layout.singleton
}

// withholdKernelArrayEquality drops the kernel's PartialEq/Eq/Hash
// implementations for Array: Graal stores arrays natively and lowers their
// equality and hashing itself (emitNativeArrayEquality,
// emitArrayElementEquality, nativeArrayInterfaceCall).
func withholdKernelArrayEquality(full string, module *ast.Module) {
	if full != "able.kernel" || module == nil {
		return
	}
	kept := module.Body[:0:0]
	for _, statement := range module.Body {
		if impl, ok := statement.(*ast.ImplementationDefinition); ok && impl.InterfaceName != nil {
			switch impl.InterfaceName.Name {
			case "PartialEq", "Eq", "Hash":
				if namedTargetType(impl.TargetType, "Array") {
					continue
				}
			}
		}
		kept = append(kept, statement)
	}
	module.Body = kept
}

func namedTargetType(expr ast.TypeExpression, name string) bool {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		return t.Name != nil && t.Name.Name == name
	case *ast.GenericTypeExpression:
		return namedTargetType(t.Base, name)
	}
	return false
}

// arrayEqualityHelperName is a private generic function added to each package
// that compares arrays with `==` (spec 14.1.5); calls specialize it per
// element type like any generic function.
const arrayEqualityHelperName = "__able_array_elements_equal"

const arrayEqualityHelperSource = `private fn __able_array_elements_equal<T>(left: Array T, right: Array T) -> bool where T: PartialEq T {
  count := left.len()
  if count != right.len() { return false }
  idx := 0
  while idx < count {
    if left.read_slot(idx) != right.read_slot(idx) { return false }
    idx += 1
  }
  true
}
`

const mapEqualityHelperName = "__able_hash_map_entries_equal"

const mapEqualityHelperSource = `private fn __able_hash_map_entries_equal<K, V>(left: HashMap K V, right: HashMap K V) -> bool where V: PartialEq V {
  if left.raw_size() != right.raw_size() { return false }
  equal := true
  left.raw_for_each(fn(key: K, value: V) -> void {
    if equal {
      if right.raw_contains(key) {
        mine: ?V := value
        theirs: ?V := right.raw_get(key)
        if mine != theirs { equal = false }
      } else {
        equal = false
      }
    }
  })
  equal
}
`

// supplyArrayEqualityHelper adds the equality helpers to a package that
// compares values: a map's type need not be named there. Units compiled
// without the kernel (dynamic definitions) have no PartialEq to
// bound the helper with, and get none.
func supplyArrayEqualityHelper(module *ast.Module, kernelLoaded bool) error {
	if !kernelLoaded || module == nil || !moduleComparesEquality(module) {
		return nil
	}
	source := arrayEqualityHelperSource + mapEqualityHelperSource
	p, err := parser.NewModuleParser()
	if err != nil {
		return err
	}
	defer p.Close()
	helper, err := p.ParseModule([]byte(source))
	if err != nil {
		return err
	}
	module.Body = append(module.Body, helper.Body...)
	return nil
}

// emitMapEquality lowers `==`/`!=` between kernel HashMaps to the package's
// map equality helper: the same entries, each value equal.
func (g *gen) emitMapEquality(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" {
		return false, nil
	}
	args, ok := kernelHashMapArgs(left)
	if !ok || len(args) != 2 {
		return false, nil
	}
	if _, ok := kernelHashMapArgs(right); !ok {
		return false, nil
	}
	call := ast.NewFunctionCall(ast.ID(mapEqualityHelperName), []ast.Expression{expr.Left, expr.Right}, nil, false)
	if g.elementHasTotalEquality(args[1]) && pureOperand(expr.Left) && pureOperand(expr.Right) {
		if err := g.emitIdentityGuardedCall(expr, call); err != nil {
			return true, err
		}
	} else if _, err := g.emitExpr(call); err != nil {
		return true, err
	}
	if expr.Operator == "!=" {
		g.a.iconst(1)
		return true, g.emitBoolCompare("!=")
	}
	return true, nil
}

// kernelHashMapArgs reports the key and value types of a kernel HashMap.
// Other maps (any struct implementing Map, such as TreeMap) compare through
// their own PartialEq implementations.
func kernelHashMapArgs(typ valType) ([]valType, bool) {
	if template := canonicalMapTemplate(); template != nil && typ.kind == kindStruct {
		if layout := template.specs[typ.class]; layout != nil {
			return nominalArguments(typ, layout), true
		}
	}
	return nil, false
}

func moduleComparesEquality(module *ast.Module) bool {
	found := false
	ast.Walk(module, func(node ast.Node) bool {
		if binary, ok := node.(*ast.BinaryExpression); ok && (binary.Operator == "==" || binary.Operator == "!=") {
			found = true
		}
		// A derived equality compares array fields natively (nativeArrayInterfaceCall).
		if impl, ok := node.(*ast.ImplementationDefinition); ok && impl.Derived {
			found = true
		}
		return !found
	})
	return found
}

// emitArrayElementEquality lowers `==`/`!=` between arrays of other element
// types to the package's array equality helper, comparing elements with their
// own equality. For Eq elements identical arrays are equal at once.
func (g *gen) emitArrayElementEquality(expr *ast.BinaryExpression, left, right valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" || left.kind != kindArray || right.kind != kindArray || left.elem == nil {
		return false, nil
	}
	if g.inDynamicRealm() && !compilingWithoutKernel && (!left.same(right) || !g.elementHasEquality(*left.elem)) {
		// Values the host passed in compare with the host's implementations.
		return true, g.emitOpenComparison(expr)
	}
	call := ast.NewFunctionCall(ast.ID(arrayEqualityHelperName), []ast.Expression{expr.Left, expr.Right}, nil, false)
	if g.elementHasTotalEquality(*left.elem) && pureOperand(expr.Left) && pureOperand(expr.Right) {
		if err := g.emitIdentityGuardedCall(expr, call); err != nil {
			return true, err
		}
	} else if _, err := g.emitExpr(call); err != nil {
		return true, err
	}
	if expr.Operator == "!=" {
		g.a.iconst(1)
		return true, g.emitBoolCompare("!=")
	}
	return true, nil
}

// elementHasEquality reports a PartialEq implementation this unit can see.
func (g *gen) elementHasEquality(elem valType) bool {
	if elem.kind == kindArray && elem.elem != nil {
		return g.elementHasEquality(*elem.elem)
	}
	if elem.kind != kindStruct && elem.kind != kindInterface || g.singletonValue(elem) {
		return true
	}
	candidate, err := g.protocolMethod(elem, "PartialEq", "eq", nil, nil)
	return err == nil && candidate != nil
}

func (g *gen) elementHasTotalEquality(elem valType) bool {
	switch elem.kind {
	case kindLong, kindBool, kindString:
		return true
	case kindFloat, kindDouble:
		return false
	case kindArray:
		return elem.elem != nil && g.elementHasTotalEquality(*elem.elem)
	}
	if g.singletonValue(elem) {
		return true
	}
	candidate, err := g.protocolMethod(elem, "Eq", "eq", nil, nil)
	return err == nil && candidate != nil
}

// emitIdentityGuardedCall compares the operands' references first and makes
// the call only when they differ. Operands are evaluated again for the call,
// so the caller ensures they are side-effect free.
func (g *gen) emitIdentityGuardedCall(expr *ast.BinaryExpression, call *ast.FunctionCall) error {
	if _, err := g.emitExpr(expr.Left); err != nil {
		return err
	}
	if _, err := g.emitExpr(expr.Right); err != nil {
		return err
	}
	differ, done := g.fresh("elements_call"), g.fresh("elements_done")
	g.a.ifAcmpne(differ)
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.iconst(1)
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(differ)
	if _, err := g.emitExpr(call); err != nil {
		return err
	}
	g.a.label(done)
	return nil
}

// pureOperand reports an operand that reads a variable or its fields, which
// can be evaluated twice without observable effects.
func pureOperand(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.Identifier:
		return true
	case *ast.MemberAccessExpression:
		return pureOperand(e.Object)
	}
	return false
}
