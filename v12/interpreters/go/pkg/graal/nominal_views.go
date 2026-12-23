package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

const nominalViewsPath = "META-INF/able-jvm-nominal-views"

// The code of a nominal class names the formatter and the capability view of a
// field by a key made of the class and the field's type. The program's table
// maps the key to its own generated class, whose name depends on the packages
// it imports and the implementations it has. So the class has one image in
// every program, and a package defined at run time can share it.
var nominalViews map[string]string

func (g *gen) nameNominalView(role string, typ valType, class string) string {
	sum := sha256.Sum256([]byte(role + "\n" + typeIdentity(typ) + "\n" + g.nominalClass))
	key := fmt.Sprintf("#%x", sum[:12])
	if class != "" {
		if nominalViews == nil {
			nominalViews = map[string]string{}
		}
		nominalViews[key] = class
	}
	return key
}

func nominalViewMetadata() []byte {
	keys := make([]string, 0, len(nominalViews))
	for key := range nominalViews {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	for _, key := range keys {
		out.WriteString(key + "\t" + strings.ReplaceAll(nominalViews[key], "/", ".") + "\n")
	}
	return []byte(out.String())
}
