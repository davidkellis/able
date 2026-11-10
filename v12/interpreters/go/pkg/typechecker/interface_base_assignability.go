package typechecker

// A value may upcast along its declared nominal interface bases. Generic
// arguments at each base remain invariant; this is not container covariance.
func interfaceBaseAssignable(from, to Type, active map[string]bool) bool {
	iface, args, ok := resolveInterfaceDecl(from, nil)
	if !ok || active[iface.InterfaceName] {
		return false
	}
	active[iface.InterfaceName] = true
	defer delete(active, iface.InterfaceName)
	bound := make(map[string]Type)
	for i, parameter := range iface.TypeParams {
		bound[parameter.Name] = argumentOrUnknown(args, i)
	}
	for _, pattern := range iface.Bases {
		base := substituteType(pattern, bound)
		if invariantTypeEquivalent(base, to) || interfaceBaseAssignable(base, to, active) {
			return true
		}
	}
	return false
}
