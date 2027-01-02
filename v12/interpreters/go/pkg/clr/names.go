package clr

import "strings"

// The JVM's runtime has methods whose names begin with "$", which C# does not
// allow. They are called dollar_x in the C# runtime, and so the classes of the
// program, which implement them, call them that too.
func (m *Manifest) rename(classes []*Class) {
	name := func(name string) string {
		if rest, ok := strings.CutPrefix(name, "$"); ok && m.dollars[rest] {
			return dollar + rest
		}
		return strings.ReplaceAll(name, " ", "_") // the texts of both sides have words
	}
	for _, c := range classes {
		for _, method := range c.Methods {
			method.Name = name(method.Name)
			for k := range method.Code {
				in := &method.Code[k]
				in.Ref.Name = name(in.Ref.Name)
			}
		}
	}
}

const dollar = "dollar_"
