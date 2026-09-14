package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

var profileTestSink []*sample

func clearSemanticProfileEnv(t *testing.T) {
	t.Helper()
	t.Setenv(semanticCPUProfileEnv, "")
	t.Setenv(semanticAllocProfileEnv, "")
	t.Setenv(semanticStatsEnv, "")
}

func TestSemanticProfilerIsInertWithoutEnvironment(t *testing.T) {
	clearSemanticProfileEnv(t)
	stop, err := startSemanticProfileFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func TestSemanticProfilerWritesAllocationStats(t *testing.T) {
	clearSemanticProfileEnv(t)
	path := filepath.Join(t.TempDir(), "stats", "main.json")
	t.Setenv(semanticStatsEnv, path)
	stop, err := startSemanticProfileFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	values := make([]*sample, 32)
	for index := range values {
		values[index] = &sample{sensor: int32(index)}
	}
	profileTestSink = values
	defer func() { profileTestSink = nil }()
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var stats semanticAllocationStats
	if err := json.Unmarshal(payload, &stats); err != nil {
		t.Fatal(err)
	}
	if stats.Allocations == 0 || stats.AllocatedBytes == 0 {
		t.Fatalf("allocation stats = %#v", stats)
	}
}
