package clr

// A variable of a package is a static field and a mark that it has its value,
// which every use tests: a function may run while the packages are still being
// initialized. Graal drops the test and takes the field as a constant, as it
// was so far; RyuJIT does neither. But $initialize ends before main begins, so:
//
//   - A function that the initialization cannot reach needs no test.
//   - There, a variable that gets its value in one place, and a constant one, is
//     that constant. A remainder by it is a multiplication, and the ranges of
//     numbers (spans.go) know it.

// variable names a package variable: the key of its package, and its name.
type variable struct{ module, name string }

// variableOf is the variable that an instruction uses.
func variableOf(in *Insn) (v variable, store, ok bool) {
	if in.Op != opInvokeDynamic || in.Boot.Class != programName+"NativeModules" || in.Boot.Name != "bootstrap" || len(in.BootArg) < 2 {
		return v, false, false
	}
	module, ok := in.BootArg[0].(string)
	name, ok2 := in.BootArg[1].(string)
	args, _ := params(in.Ref.Desc)
	return variable{module, name}, len(args) == 1, ok && ok2
}

// settleEarly finds what can run before the packages have their values. It
// reaches nothing that the program does not reach, since main begins with it.
func (l *linker) settleEarly(initialize *Method) error {
	l.reach(initialize)
	if err := l.settle(); err != nil {
		return err
	}
	l.early = map[*Method]bool{}
	for m := range l.reached {
		l.early[m] = true
	}
	return nil
}

// learnVariables notes which variables have their value when main begins, and
// which never have another than a constant. Functions are not in each other yet.
func (l *linker) learnVariables(methods []*Method) {
	l.late, l.given, l.constants = map[*Method]bool{}, map[variable]bool{}, map[variable]Insn{}
	again := map[variable]bool{}
	for _, m := range methods {
		l.late[m] = !l.early[m]
		b := l.program.Bodies[m]
		for k := range m.Code {
			v, store, ok := variableOf(&m.Code[k])
			if !ok || !store {
				continue
			}
			if b.always(b.Flow.Of[k]) && l.initializes(m) {
				l.given[v] = true
			}
			value := Real(b.Values.Takes[k][0])
			if again[v] || value.Insn < 0 || !isNumber(&m.Code[value.Insn]) {
				delete(l.constants, v)
			} else {
				l.constants[v] = m.Code[value.Insn]
			}
			again[v] = true
		}
	}
}

// putConstants puts them in the place of such variables.
func (l *linker) putConstants(methods []*Method) error {
	for _, m := range methods {
		if l.late[m] && m.rewrite(func(i int) ([]Insn, bool) {
			v, store, ok := variableOf(&m.Code[i])
			constant, known := l.constants[v]
			if !ok || store || !known || !l.given[v] {
				return nil, false
			}
			constant.Site = 0
			return []Insn{constant}, true
		}) {
			if err := l.program.renew(m); err != nil {
				return err
			}
		}
	}
	return nil
}

// initializes reports a method that $initialize has called when it notes that
// its work is done.
func (l *linker) initializes(m *Method) bool {
	from := l.program.own(programClass, "$initialize", "()V")
	b := l.program.Bodies[from]
	done := -1
	for k := range from.Code {
		if in := &from.Code[k]; in.Op == opPutstatic && in.Ref.Name == "$initialized" {
			done = b.Flow.Of[k]
		}
	}
	for k := range from.Code {
		in := &from.Code[k]
		if in.Op != opInvokeStatic || done < 0 || !b.Flow.Dominates(b.Flow.Of[k], done) {
			continue
		}
		if l.program.Find(in.Ref) == m {
			return true
		}
		if in.Ref.Class == programName+"NativeModules" && in.Ref.Name == "initialize" {
			if name, ok := l.text(from, b.Values.Takes[k][2]); ok && l.program.own(programClass, name, "()V") == m {
				return true
			}
		}
	}
	return false
}

// always reports a block that every call that returns has gone through.
func (b *Body) always(block int) bool {
	for i, end := range b.Flow.Blocks {
		if end.order >= 0 && b.Method.Code[end.End-1].Op == opReturn && !b.Flow.Dominates(block, i) {
			return false
		}
	}
	return b.Flow.Blocks[block].order >= 0
}

// isNumber reports an instruction that makes a number out of nothing.
func isNumber(in *Insn) bool {
	if in.Op == opLdc {
		switch in.Const.(type) {
		case int32, int64, float32, float64:
			return true
		}
		return false
	}
	return in.Op >= 0x02 && in.Op <= 0x11
}
