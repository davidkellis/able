package semanticruntime_test

import "testing"

func TestSemanticExecutorDeclaredVoidContractMatchesReferenceFixtures(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		{"07_03_declared_void_implicit_coercion", []string{"true", "1"}},
		{"07_03_declared_void_explicit_coercion", []string{"true", "7"}},
	}
	for index, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			program := loadIndexFixture(t, current.name, uint64(2_300+index))
			for run := 0; run < 3; run++ {
				executeIndexFixture(t, program, current.want)
			}
		})
	}
}
