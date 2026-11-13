package graal

import "fmt"

type semanticOperatorKind byte

const (
	semanticBinary semanticOperatorKind = iota
	semanticUnary
	semanticCompare
)

type semanticOperator struct {
	op     string
	kind   semanticOperatorKind
	method *callableCandidate
	total  bool // Eq (not only PartialEq): identical operands are equal (spec 14.1.5).
}

// Inventory only existing protocol evidence. In particular, an operator-shaped
// inherent method does not grant participation, nor does packing demand proofs.
func (g *gen) semanticOperators(typ valType) ([]semanticOperator, error) {
	if typ.kind != kindStruct && typ.kind != kindUnion {
		return nil, nil
	}
	var result []semanticOperator
	for _, op := range []string{"+", "-", "*", "/", "%", ".&", ".|", ".^", ".<<", ".>>", "neg", "not"} {
		protocol, unary := operatorProtocol{}, false
		switch op {
		case "neg":
			protocol, unary = operatorProtocol{"Neg", "neg"}, true
		case "not":
			protocol, unary = operatorProtocol{"Not", "not"}, true
		default:
			protocol, _ = binaryProtocol(op)
		}
		method, err := g.semanticProtocolValue(typ, protocol.iface, protocol.method)
		if err != nil {
			return nil, err
		}
		arity := 2
		if unary {
			arity = 1
		}
		if method != nil && len(method.params) == arity {
			kind := semanticBinary
			if unary {
				kind = semanticUnary
			}
			result = append(result, semanticOperator{op: op, kind: kind, method: method})
		}
	}
	comparisons, err := g.semanticComparisons(typ)
	return append(result, comparisons...), err
}

func (g *gen) semanticOperatorViews(pool *constPool, class string, typ valType, operators []semanticOperator) ([]methodInfo, error) {
	var methods []methodInfo
	for _, kind := range []semanticOperatorKind{semanticBinary, semanticUnary, semanticCompare} {
		unary, comparison := kind == semanticUnary, kind == semanticCompare
		params := []valType{stringType(), fieldValueType()}
		name := "unary"
		if !unary {
			params = append(params, fieldValueType())
			name = "binary"
		}
		if comparison {
			name = "compare"
		}
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		for i, param := range params {
			a.noteLocal(i+1, param.vinfo())
		}
		context := g.callableConversionContext(a, len(params)+1)
		context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
		a.ldcString("")
		a.astore(context.scratchRef, "java/lang/String")
		entry := append([]vinfo(nil), a.locals...)
		count := 0
		for i, operator := range operators {
			if operator.kind != kind {
				continue
			}
			count++
			next := context.fresh("operator_next")
			a.aload(1)
			a.ldcString(operator.op)
			a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			a.ifBranch(0x99, next)
			if comparison && !g.assignable(nilType(), operator.method.params[1]) {
				a.aload(3)
				a.getfield(fieldValueClass, "kind", "I")
				a.iconst(fieldValueKind(nilType()))
				a.ifIcmp(0x9f, next) // Keep the intrinsic nil test when no nil contract applies.
			}
			if comparison && operator.total && (operator.op == "==" || operator.op == "!=") {
				distinct := context.fresh("operator_distinct")
				a.aload(2)
				a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
				a.aload(3)
				a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
				a.ifAcmpne(distinct)
				a.iconst(boolInt(operator.op == "=="))
				a.ireturn()
				a.setStack(nil)
				a.label(distinct)
			}
			arity := len(operator.method.params) - 1
			var resultOp []string
			if comparison {
				resultOp = []string{operator.op}
			}
			bridge, err := g.semanticCallableBridge(pool, typ, g.semanticCallableShape(typ, operator.method), operator.method, arity, resultOp...)
			if err != nil {
				return nil, err
			}
			bridge.name = fmt.Sprintf("operator$%d", i)
			methods = append(methods, bridge)
			if _, err := context.emitKernelOperation(func() (valType, error) {
				a.aload(2)
				if !unary {
					a.aload(3)
				}
				a.invoke(0xb8, class, bridge.name, bridge.desc, false)
				if comparison {
					return boolType(), nil
				}
				return fieldValueType(), nil
			}); err != nil {
				return nil, err
			}
			if comparison {
				a.ireturn()
			} else {
				a.areturn()
			}
			a.setStack(nil)
			a.locals = append([]vinfo(nil), entry...)
			a.label(next)
		}
		if count == 0 {
			continue
		}
		desc := methodDesc(params, fieldValueType())
		if comparison {
			a.iconst(2) // No applicable comparison; boolean results use 0/1.
			a.ireturn()
			desc = methodDesc(params, boolType())
			desc = desc[:len(desc)-1] + "I"
		} else {
			a.aconstNull()
			a.checkcast(fieldValueClass)
			a.areturn()
		}
		method, err := a.finish(0x0001, name, desc)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return methods, nil
}
