package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCurrentPolicyValidates(t *testing.T) {
	current := loadCurrentPolicy(t)
	resolved, identity, err := validateAndResolve(current)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved) != 31 {
		t.Fatalf("resolved kind count = %d, want 31", len(resolved))
	}
	if identity == ([32]byte{}) {
		t.Fatal("ownership identity is empty")
	}
}

func TestPolicyRejectsOwnershipDrift(t *testing.T) {
	tests := []struct {
		name   string
		change func(*policy)
		want   string
	}{
		{
			name: "missing kind",
			change: func(value *policy) {
				value.Kinds = value.Kinds[:len(value.Kinds)-1]
			},
			want: "expected 31 kind policies",
		},
		{
			name: "duplicate kind",
			change: func(value *policy) {
				value.Kinds[1].Name = value.Kinds[0].Name
			},
			want: "duplicate kind",
		},
		{
			name: "unknown kind",
			change: func(value *policy) {
				value.Kinds[0].Name = "KindNotAble"
			},
			want: "unknown semantic ABI kind",
		},
		{
			name: "missing domain",
			change: func(value *policy) {
				value.Domains = value.Domains[:len(value.Domains)-1]
			},
			want: "expected 7 domains",
		},
		{
			name: "unknown domain",
			change: func(value *policy) {
				value.Kinds[0].Domain = "not_a_domain"
			},
			want: "unknown domain",
		},
		{
			name: "wrong destination class",
			change: func(value *policy) {
				value.Kinds[0].Destination = "immediate_cell"
			},
			want: "requires DestinationSharedHeap",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			current := clonePolicy(t, loadCurrentPolicy(t))
			test.change(&current)
			if _, _, err := validateAndResolve(current); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("validateAndResolve() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func loadCurrentPolicy(t *testing.T) policy {
	t.Helper()
	input, err := os.ReadFile(filepath.Join("..", "..", "ownership_policy.json"))
	if err != nil {
		t.Fatal(err)
	}
	var result policy
	if err := json.Unmarshal(input, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func clonePolicy(t *testing.T, value policy) policy {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var result policy
	if err := json.Unmarshal(encoded, &result); err != nil {
		t.Fatal(err)
	}
	return result
}
