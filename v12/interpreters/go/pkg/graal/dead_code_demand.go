package graal

// demandPlan holds back the library functions of a program. The plan by names
// (dead_code.go) says what the program could call, and most of it is methods
// of types and interfaces that share a name with something the program uses.
// The closed build takes those that reached code calls (closed_program.go); an
// open program gets all that the plan admits.
type demandPlan struct {
	order  []*fnSig          // admitted by the plan
	held   map[string]*fnSig // not lowered so far, by method name
	lowers map[*fnSig]bool   // taken
	open   bool              // nothing that the plan admits is held any more
}

// hold keeps fn until it is taken, and reports false when it has been.
func (d *demandPlan) hold(fn *fnSig, admitted bool) bool {
	if d.lowers[fn] || d.open && admitted {
		return false
	}
	if d.held == nil {
		d.held, d.lowers = map[string]*fnSig{}, map[*fnSig]bool{}
	}
	if d.held[fn.jvm] != fn {
		d.held[fn.jvm] = fn
		if admitted {
			d.order = append(d.order, fn)
		}
	}
	return true
}

// take returns the function with the method name, nil if none is held.
func (d *demandPlan) take(name string) *fnSig {
	fn := d.held[name]
	if fn != nil {
		delete(d.held, name)
		d.lowers[fn] = true
	}
	return fn
}

// takeAdmitted takes all that the plan admits, and lets later ones pass.
func (d *demandPlan) takeAdmitted() []*fnSig {
	d.open = true
	var admitted []*fnSig
	for _, fn := range d.order {
		if !d.lowers[fn] {
			delete(d.held, fn.jvm)
			d.lowers[fn] = true
			admitted = append(admitted, fn)
		}
	}
	return admitted
}
