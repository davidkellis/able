package driver

import (
	"slices"
	"testing"
)

func TestSimilarPackages(t *testing.T) {
	index := map[string]*packageLocation{}
	for _, name := range []string{"able.numbers.decimal", "able.collections.array", "able.kernel", "shop.data.store", "shop.main"} {
		index[name] = &packageLocation{files: []string{"x.able"}}
	}
	finder := &packageFinder{index: index}
	for _, test := range []struct {
		name string
		want []string
	}{
		{"able.math.decimal", []string{"able.numbers.decimal"}},
		{"able.colections.array", []string{"able.collections.array"}},
		{"collections.array", []string{"able.collections.array"}},
		{"able.kernal", []string{"able.kernel"}},
		{"shop.store", []string{"shop.data.store"}},
		{"able.nothing.here", nil},
	} {
		if got := finder.similar(test.name); !slices.Equal(got, test.want) {
			t.Errorf("similar(%q) = %v, want %v", test.name, got, test.want)
		}
	}
}
