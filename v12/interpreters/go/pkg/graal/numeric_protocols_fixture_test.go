package graal

import "testing"

// Spec 6.1.1: literals adopt operand, literal-only and sibling contexts.
func TestLiteralOperandAdoptionSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_01_literals_operand_adoption/main.able",
		"202 u8\n5000000003 i64\n3000000001\n-128 i8\nf32\n1.5 f64\n205 u8\n1099511627776\nu8\nu8\nu8\ntrue\n")
}

// Spec 14.1.4: Numeric, operator interfaces on primitives, sum/product, and
// literals adopting a Numeric type parameter.
func TestNumericProtocolsSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/14_01_numeric_protocols/main.able",
		"14\n2.5\n10\n24\n0\n1\n6\n3.5\n5\n9\n5.0\n201 u8\n6000000001 i64\n1.5 f32\n")
}

// Ranges are Iterable: method calls run on the kernel Range struct.
func TestRangeIterableSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/14_01_range_iterable/main.able",
		"10\n10\n2\n15\n4\n5\n24\n3\n2\n1\n")
}

// Spec 6.12.0: kernel interfaces are in scope without an import; static
// methods are callable on primitive type names.
func TestKernelInterfacesInScopeSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/06_12_kernel_interfaces_in_scope/main.able",
		"true\n42\n2.5\n<7>\n5\n0\n2\n0.0\nfalse\n")
}
