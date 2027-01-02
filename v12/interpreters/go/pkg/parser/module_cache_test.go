package parser

import (
	"fmt"
	"testing"
)

// Short sources count for more than their length, so that thousands of them do
// not stay.
func TestKeptModulesOfShortSourcesAreBounded(t *testing.T) {
	KeepModules(64 << 10)
	defer KeepModules(0)
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for i := range 200 {
		if _, err := p.ParseModule(fmt.Appendf(nil, "%d + 1\n", i)); err != nil {
			t.Fatal(err)
		}
	}
	if count := len(modules.entries); count == 0 || count > 16 {
		t.Fatalf("%d modules are kept", count)
	}
}
