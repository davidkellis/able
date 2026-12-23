package driver

import "testing"

func TestVersionSatisfies(t *testing.T) {
	for _, test := range []struct {
		constraint, version string
		want                bool
	}{
		{"1.2.3", "1.2.3", true}, {"1.2.3", "v1.2.3", true}, {"1.2.3", "1.2.4", false}, {"= 1.2", "1.2.0", true},
		{"~>0.16.0", "0.16.9", true}, {"~>0.16.0", "0.17.0", false}, {"~>0.16.4", "0.16.3", false},
		{"~> 1.2", "1.9.0", true}, {"~>1.2", "2.0.0", false}, {"~>1", "1.9.0", true}, {"~>1", "2.0.0", false},
		{"^1.2.3", "1.9.0", true}, {"^1.2.3", "2.0.0", false}, {"^0.2.3", "0.2.9", true}, {"^0.2.3", "0.3.0", false},
		{">=1.0, <2.0", "1.10.0", true}, {">=1.0, <2.0", "2.0.0", false}, {">1.9", "1.10.0", true},
		{"*", "3.0.0", true}, {"*", "3.0.0-rc.1", false}, {">=3.0.0-rc.1", "3.0.0-rc.2", true}, {"1.2.3", "11.2.3", false},
	} {
		if got := VersionSatisfies(test.constraint, test.version); got != test.want {
			t.Errorf("VersionSatisfies(%q, %q) = %v", test.constraint, test.version, got)
		}
	}
}

func TestBestVersion(t *testing.T) {
	versions := []string{"release", "v1.2.0", "v1.2.10", "v1.2.9", "v1.3.0", "v1.2.11-rc.1"}
	for constraint, want := range map[string]string{"~>1.2.0": "v1.2.10", "*": "v1.3.0", ">=2": ""} {
		if got := BestVersion(constraint, versions); got != want {
			t.Errorf("BestVersion(%q) = %q, want %q", constraint, got, want)
		}
	}
}
