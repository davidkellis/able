package dynpackage

import (
	"reflect"
	"strings"
	"testing"
)

func TestResolveNamespace(t *testing.T) {
	for _, tc := range []struct{ base, target, want string }{
		{"host.parent", "", "host.parent"},
		{"host.parent", "Child", "host.parent.Child"},
		{"host.parent", "parent", "host.parent.parent"},
		{"host", "host", "host.host"},
		{"host.parent", "root", "host.parent.root"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var target []string
			if tc.target != "" {
				target = strings.Split(tc.target, ".")
			}
			got := Resolve(strings.Split(tc.base, "."), target)
			if !reflect.DeepEqual(got, strings.Split(tc.want, ".")) {
				t.Fatalf("got %v, want %s", got, tc.want)
			}
		})
	}
}
