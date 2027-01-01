package clr

// What a channel gives is an object in the JVM's version, with the value in it
// or null at the end, and a number in there is an object again. Most programs
// only ask whether it is there and take the value out. Those get both words
// from the channel (Heard in Channels.cs), and nothing is allocated.

const (
	chanType      = "C:" + programName + "Chan"
	receivedClass = programName + "Chan$Received"
	heardClass    = programName + "Heard"
	heardType     = unionPrefix + heardClass
)

// hears reports a receive whose result is only tested for null and opened.
func (p *Program) hears(b *Body, k int) bool {
	in := &b.Method.Code[k]
	return in.Op == opInvokeVirtual && "C:"+in.Ref.Class == chanType && in.Ref.Name == "receive" && p.opened(b, b.Values.Makes[k], false)
}

// opened tells whether that is all that is done with a value; cast after it is
// known to be a Received.
func (p *Program) opened(b *Body, v *Value, cast bool) bool {
	code := b.Method.Code
	for k, takes := range b.Values.Takes {
		for _, t := range takes {
			if t = Real(t); t.choice() && chosen(t, v, map[*Value]bool{}) {
				return false
			} else if t != v {
				continue
			}
			switch in := &code[k]; {
			case in.Op >= opIload && in.Op <= opAload, in.Op >= opIstore && in.Op <= opAstore, in.Op == 0x57:
			case in.Op == opIfNull || in.Op == opIfNonNull:
			case cast && in.Op == opGetfield && in.Ref.Class == receivedClass && in.Ref.Name == "value":
			case !cast && in.Op == opCheckcast && in.Ref.Class == receivedClass:
				if m := b.Values.Makes[k]; m != v && !p.opened(b, m, true) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}

// chosen tells whether a choice may be the value v.
func chosen(c, v *Value, seen map[*Value]bool) bool {
	if seen[c] {
		return false
	}
	seen[c] = true
	for _, in := range c.In {
		if in = Real(in); in == v || in.choice() && chosen(in, v, seen) {
			return true
		}
	}
	return false
}

// hear calls the channel for both words.
func (e *emitter) hear(channel item) {
	m := Member{Type: chanType, Name: "hear", Result: heardType, Pauses: true}
	e.l.mention(chanType)
	e.halves(m, []item{channel}, e.risky)
	if e.risky {
		e.put("barrier", "*")
	}
}

// openHeard takes out the value: a number, if that is what is asked for next.
func (e *emitter) openHeard(it item, k int) {
	e.push(it, "")
	if next := &e.m.Code[k+1]; next.Op == opCheckcast && next.Ref.Class == "java/lang/Long" {
		e.callRuntime(heardType, "numberOf", true, []string{heardType})
		e.made(boxOf("i8"))
		return
	}
	e.callRuntime(heardType, "objectOf", true, []string{heardType})
	e.made("obj")
}
