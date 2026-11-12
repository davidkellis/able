package graal

// Interface signatures and dependent bases use names from their declaration,
// even when a concrete implementation is instantiated in an importing package.
func enterInterfaceTypes(iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string]*structLayout, map[string]*ifaceLayout, func()) {
	if iface == nil || iface.home == nil || iface.home.types.globals == nil {
		return structs, ifaces, func() {}
	}
	previous := currentTypes()
	iface.home.types.activate()
	return iface.home.structs, iface.home.ifaces, previous.activate
}
