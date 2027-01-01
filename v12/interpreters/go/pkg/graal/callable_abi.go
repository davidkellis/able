package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// Normalize immutable components and Future payload metadata. Future handles
// share canonical task-result storage; other mutable storage keeps its carrier.
func callableABIValue(value valType) valType {
	switch value.kind {
	case kindFunc:
		shape := callableABIShape(functionShape(value))
		shape.ret = valueType(shape.ret)
		// The shape is in its ABI form: making it again would double the work at
		// every level of a function that returns functions.
		normalized := registeredCallable(callableWithABI(shape.params, shape.ret, shape))
		normalized.dictionaries, normalized.constructor = value.dictionaries, value.constructor
		return normalized
	case kindOption, kindResult, kindFuture:
		if value.elem != nil {
			element := callableABIValue(*value.elem)
			value.elem = &element
			if value.kind != kindFuture {
				value.class = outcomeClassOf(value.kind, element)
			}
		}
	case kindArray, kindIter:
		if value.elem != nil {
			element := callableABIValue(*value.elem)
			if sameCallableRepresentation(*value.elem, element) {
				value.elem = &element
			}
		}
	case kindUnion:
		layout := unionValueLayout(value)
		if layout == nil || layout.source != "" {
			return value
		}
		variants := make([]valType, len(layout.variants))
		for i, variant := range layout.variants {
			variants[i] = callableABIValue(variant)
		}
		if members, nullable := splitNilMember(variants); nullable && len(members) > 0 {
			inner := members[0]
			if len(members) > 1 {
				inner = callableABIValue(internInlineUnion(members))
			}
			return nullableTypeOf(inner)
		}
		sort.Slice(variants, func(i, j int) bool { return typeIdentity(variants[i]) < typeIdentity(variants[j]) })
		keys := make([]string, len(variants))
		for i, variant := range variants {
			keys[i] = typeIdentity(variant)
		}
		key := "inferred:callable:" + strings.Join(keys, "|")
		canonical := compileUnions[key]
		if canonical == nil {
			sum := sha256.Sum256([]byte(key))
			canonical = &unionLayout{name: key, className: fmt.Sprintf("able/prog/Ucall_%x", sum[:10]), variants: eraseUnionVariants(variants)}
			registerUnion(key, canonical)
		}
		normalized := unionValueType(canonical, nil, variants)
		normalized.groups = value.groups
		normalized.dictionaries, normalized.constructor = value.dictionaries, value.constructor
		value = normalized
	}
	return value
}

func callableABIShape(shape funcShape) funcShape {
	params := make([]valType, len(shape.params))
	for i, parameter := range shape.params {
		params[i] = callableABIValue(parameter)
	}
	return funcShape{params: params, ret: callableABIValue(shape.ret)}
}

// Outcome has one erased JVM descriptor, but its payload can still need a
// representation conversion. Function values already implement their ABI.
func sameCallableRepresentation(left, right valType) bool {
	if left.kind != right.kind || left.descriptor() != right.descriptor() {
		return false
	}
	if left.kind == kindFuture && left.elem != nil && right.elem != nil {
		return sameCallableRepresentation(futurePayloadABI(*left.elem), futurePayloadABI(*right.elem))
	}
	if left.kind == kindOption || left.kind == kindResult ||
		left.kind == kindFuture || left.kind == kindArray || left.kind == kindIter {
		return left.elem != nil && right.elem != nil && sameCallableRepresentation(*left.elem, *right.elem)
	}
	return true
}

func sameCallableShapeRepresentation(left, right funcShape) bool {
	if len(left.params) != len(right.params) || !sameCallableRepresentation(left.ret, right.ret) {
		return false
	}
	for i, parameter := range left.params {
		if !sameCallableRepresentation(parameter, right.params[i]) {
			return false
		}
	}
	return true
}
