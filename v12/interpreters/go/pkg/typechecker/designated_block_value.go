package typechecker

// designatedBlockValue reports a block's value that converts to the expected
// interface under the designations the block itself makes (§10.3.5). They end
// with the block, so the conversion happens inside it.
func (c *Checker) designatedBlockValue(value, expected Type) bool {
	if expected == nil || value == nil || isUnknownType(value) || isUnknownType(expected) || len(c.blockImports) == 0 ||
		c.designations == c.blockImports[len(c.blockImports)-1].designations {
		return false
	}
	if _, _, ok := interfaceFromType(value); ok || !c.typeAssignableInExpectedContext(value, expected) {
		return false
	}
	inside := c.designations
	c.designations = c.blockImports[len(c.blockImports)-1].designations
	outside := c.typeAssignableInExpectedContext(value, expected)
	c.designations = inside
	return !outside
}
