package typechecker

import "fmt"

// Spec 6.3.3: operators between two primitive numbers follow the language
// rules, so implementations of the operator and comparison interfaces whose
// implementing type and operand types are all primitive numbers are reserved
// for the kernel.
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
		if spec.IsBuiltin || spec.Definition == nil || !reservedOperatorInterfaces[spec.InterfaceName] {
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
