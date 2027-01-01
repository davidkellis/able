package typechecker

// A parameter typed by a generic interface application (`items: Iterable T`)
// binds its type arguments from the argument's implementation of that
// interface (spec 7.1.4): `HashSet.from([1, 2])` is a `HashSet i32`.
func (c *Checker) implementedInterfaceArguments(expected, actual Type) ([]Type, []Type, bool) {
	name, expectedArgs, ok := interfaceApplication(expected)
	if !ok || len(expectedArgs) == 0 || actual == nil || isUnknownType(actual) {
		return nil, nil, false
	}
	switch actual.(type) {
	case TypeParameterType, InterfaceType:
		return nil, nil, false
	}
	if actualName, _, ok := interfaceApplication(actual); ok && actualName != "" {
		return nil, nil, false
	}
	if name == "Iterable" && len(expectedArgs) == 1 {
		element, found, _ := c.checkedIterableElement(actual)
		if !found || element == nil || isUnknownType(element) {
			return nil, nil, false
		}
		return expectedArgs, []Type{element}, true
	}
	applied, ok := expected.(AppliedType)
	if !ok {
		return nil, nil, false
	}
	iface, ok := applied.Base.(InterfaceType)
	if !ok {
		return nil, nil, false
	}
	if future, task := taskType(actual); task && name == "Awaitable" {
		return expectedArgs, []Type{futureOutcome(future.Result)}, true
	}
	matches, _ := c.collectImplementationMatches(actual, iface, nil)
	if len(matches) == 0 {
		args, ok := c.followedInterfaceArguments(expected, actual)
		return expectedArgs, args, ok && len(args) == len(expectedArgs)
	}
	args := matches[0].actualArgs
	if len(args) != len(expectedArgs) {
		return nil, nil, false
	}
	// `impl Fold T i64 for Count` leaves T to the other arguments.
	var known, found []Type
	for i, arg := range args {
		if arg == nil || typeMentionsUnknown(arg) || containsUnknownType(arg) {
			continue
		}
		for _, match := range matches {
			if len(match.actualArgs) != len(args) || match.actualArgs[i] == nil || !sameType(match.actualArgs[i], arg) {
				return nil, nil, false
			}
		}
		known, found = append(known, expectedArgs[i]), append(found, arg)
	}
	return known, found, len(found) != 0
}

// followedInterfaceArguments are those with which every member of a union
// implements the interface (§10.2.8).
func (c *Checker) followedInterfaceArguments(expected, actual Type) ([]Type, bool) {
	var common []Type
	for _, member := range c.followedMembers(actual) {
		_, args, ok := c.implementedInterfaceArguments(expected, member)
		if !ok || common != nil && !sameTypes(common, args) {
			return nil, false
		}
		common = args
	}
	return common, common != nil
}
