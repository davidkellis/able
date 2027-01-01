package clr

// repeat writes copies of a loop behind everything else, and op in front of the
// loop with the first copy as its target. After a jump that stays in the loop
// a copy goes on itself with opTwice, and with opGoto in the next copy, the
// last one in the loop as it was. It gives where the blocks of each copy begin,
// by where they began, or nil if the loop cannot be copied. The copies for
// opGoto stay a loop (flow.go), so that what is looked at once in front of a
// loop is looked at once for all of them.
func (m *Method) repeat(f *Flow, l *Loop, op byte, copies int) []map[int]int {
	header := f.Blocks[l.Header].Start
	if header > 0 && l.Blocks[f.Of[header-1]] && !ends(m.Code[header-1].Op) {
		return nil // the loop falls into its header
	}
	var code []Insn
	moved := func(t int) int { // of a target outside the copies
		if t >= header {
			return t + 1
		}
		return t
	}
	add := func(in Insn, to func(int) int) {
		if in.Target >= 0 {
			in.Target = to(in.Target)
		}
		in.Targets = append([]int(nil), in.Targets...)
		for i, t := range in.Targets {
			in.Targets[i] = to(t)
		}
		code = append(code, in)
	}
	for k, in := range m.Code {
		if k == header {
			code = append(code, Insn{Op: op, Target: -1, PC: in.PC, Site: in.Site})
		}
		add(in, func(t int) int {
			if t == header && !l.Blocks[f.Of[k]] {
				return header // through the new instruction
			}
			return moved(t)
		})
	}
	// Where the copies of blocks begin: some need a jump behind them.
	places, next := make([]map[int]int, copies), len(code)
	falls := func(b *Block) bool { return !ends(m.Code[b.End-1].Op) && !l.Blocks[b.Index+1] }
	for c := range places {
		places[c] = map[int]int{}
		for _, b := range f.Blocks {
			if l.Blocks[b.Index] {
				places[c][b.Start] = next
				if next += b.End - b.Start; falls(b) {
					next++
				}
			}
		}
	}
	code[header].Target = places[0][header]
	last := next // where the last copy goes on
	for c, at := range places {
		to := func(t int) int {
			if t == header && op == opGoto {
				if c+1 == copies {
					return last
				}
				return places[c+1][header]
			}
			if n, ok := at[t]; ok {
				return n
			}
			return moved(t)
		}
		for _, b := range f.Blocks {
			if !l.Blocks[b.Index] {
				continue
			}
			for k := b.Start; k < b.End; k++ {
				add(m.Code[k], to)
			}
			if falls(b) {
				code = append(code, jump(opGoto, moved(b.End)))
			}
		}
	}
	if op == opGoto {
		code = append(code, Insn{Op: opOnce, Target: places[0][header]}, jump(opGoto, header+1))
	}
	for i := range m.Lines {
		m.Lines[i].Insn = moved(m.Lines[i].Insn)
	}
	m.Code = code
	return places
}
