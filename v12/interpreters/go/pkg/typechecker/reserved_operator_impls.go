package typechecker

import "fmt"

// Spec 6.3.3 reserves unnamed primitive operator and comparison implementations
// for the kernel. Named implementations are selected explicitly through using.
var reservedOperatorInterfaces = map[string]bool{
	"Add": true, "Sub": true, "Mul": true, "Div": true, "Rem": true,
	"Neg": true, "Not": true, "BitAnd": true, "BitOr": true, "BitXor": true,
	"Shl": true, "Shr": true, "PartialEq": true, "Eq": true,
	"PartialOrd": true, "Ord": true,
}

func (c *Checker) reservedPrimitiveOperatorImpls() []Diagnostic {
	if c.packageName == kernelPackageName {
		return nil
	}
	start := c.preludeImplCount
	if start < 0 || start > len(c.implementations) {
		start = 0
	}
	var diags []Diagnostic
	for _, spec := range c.implementations[start:] {
		if spec.IsBuiltin || spec.ImplName != "" || spec.Definition == nil || !reservedOperatorInterfaces[spec.InterfaceName] {
			continue
		}
		if !primitiveNumberType(spec.Target) {
			continue
		}
		operandsPrimitive := true
		for _, arg := range spec.InterfaceArgs {
			if !primitiveNumberType(arg) {
				operandsPrimitive = false
				break
			}
		}
		if !operandsPrimitive {
			continue
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: impl %s for %s is reserved for the kernel: operators between primitive numbers follow the language rules", spec.InterfaceName, typeName(spec.Target)),
			Node:    spec.Definition,
		})
	}
	return diags
}

func primitiveNumberType(t Type) bool {
	_, ok := primitiveNumericTarget(t)
	return ok
}

// `void` is successful completion and `nil` is absence, so neither may also
// be a failure: no implementation of Error may target them (§11.2), including
// through an alias, `?T` or a union target containing them.
func (c *Checker) reservedErrorImpls() []Diagnostic {
	start := c.preludeImplCount
	if start < 0 || start > len(c.implementations) {
		start = 0
	}
	var diags []Diagnostic
	for _, spec := range c.implementations[start:] {
		if spec.IsBuiltin || spec.Definition == nil || spec.InterfaceName != "Error" {
			continue
		}
		reserved := ""
		_, every := spec.Target.(TypeParameterType)
		_, _, iface := interfaceFromType(spec.Target)
		if every || iface {
			reason := "it would cover void and nil too, which cannot be an Error"
			if iface {
				reason = "an error has the implementation of its own type"
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: impl Error for %s is not allowed: %s; write one for each type", typeName(spec.Target), reason),
				Node:    spec.Definition,
			})
			continue
		}
		if c.targetCoversMember(spec.Target, isVoidType) {
			reserved = "void is successful completion"
		} else if c.targetCoversMember(spec.Target, isNilType) {
			reserved = "nil marks absence"
		}
		if reserved == "" {
			continue
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: impl Error for %s is not allowed: %s and cannot be an Error", typeName(spec.Target), reserved),
			Node:    spec.Definition,
		})
	}
	return diags
}

func (c *Checker) targetCoversMember(target Type, member func(Type) bool) bool {
	components, known := c.patternCoverageComponents(target)
	if !known {
		return false
	}
	for _, component := range components {
		if member(normalizeSpecialType(unwrapPatternCoverageAlias(component))) {
			return true
		}
	}
	return false
}
