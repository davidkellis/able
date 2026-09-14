package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

const expectedDefaultOutput = "8188:8188:7466:722:922643,289372,588929,95674:177548,703803,682349,373118:859333,470066,876991,363530:10,10,10,10:936815:66051"
const expectedProfileOutput = "1020:1020:924:96:309666,9926,999443,606371:1232,622825,17381,73920:81019,245289,592497,428586:7,7,7,7:715358:331397"

func TestCheckedArithmeticAndEuclideanRemainder(t *testing.T) {
	if _, failure := checkedAddI32(math.MaxInt32, 1); failure == nil {
		t.Fatal("checkedAddI32 did not report overflow")
	}
	if _, failure := checkedMulI32(math.MaxInt32, 2); failure == nil {
		t.Fatal("checkedMulI32 did not report overflow")
	}
	if _, failure := checkedAddI64(math.MaxInt64, 1); failure == nil {
		t.Fatal("checkedAddI64 did not report overflow")
	}
	if _, failure := checkedMulI64(math.MaxInt64, 2); failure == nil {
		t.Fatal("checkedMulI64 did not report overflow")
	}
	quotient, remainder, failure := checkedDivModI64(-7, 3)
	if failure != nil || quotient != -3 || remainder != 2 {
		t.Fatalf("checkedDivModI64(-7, 3) = %d, %d, %#v", quotient, remainder, failure)
	}
}

func TestArrayBoundsAndNominalIdentity(t *testing.T) {
	nodes, failure := arrayWithCapacity[*treeNode](1)
	if failure != nil {
		t.Fatal(failure.message)
	}
	node := &treeNode{id: 1}
	nodes.push(node)
	if got, readFailure := nodes.readSlot(0); readFailure != nil || got != node {
		t.Fatalf("readSlot(0) = %#v, %#v", got, readFailure)
	}
	if _, readFailure := nodes.readSlot(1); readFailure == nil {
		t.Fatal("out-of-bounds read succeeded")
	}

	state := &foldState{}
	next, failure := state.record(node, 7, false, 0)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if state == next || state.nodes != 0 || next.nodes != 1 {
		t.Fatalf("record identity/state = %p, %p, %d, %d", state, next, state.nodes, next.nodes)
	}
}

func TestFuturePublishesAndMemoizes(t *testing.T) {
	handle := spawn(func() (*treeNode, *control) {
		return &treeNode{id: 42}, nil
	})
	first, failure := handle.value()
	if failure != nil {
		t.Fatal(failure.message)
	}
	second, failure := handle.value()
	if failure != nil {
		t.Fatal(failure.message)
	}
	if first != second || second.id != 42 {
		t.Fatalf("future values = %p, %p, %d", first, second, second.id)
	}
}

func TestDefaultOutput(t *testing.T) {
	output, failure := calculate(defaultLevels)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if output != expectedDefaultOutput {
		t.Fatalf("output = %q, want %q", output, expectedDefaultOutput)
	}
}

func TestProfileOutput(t *testing.T) {
	output, failure := calculate(profileLevels)
	if failure != nil {
		t.Fatal(failure.message)
	}
	if output != expectedProfileOutput {
		t.Fatalf("output = %q, want %q", output, expectedProfileOutput)
	}
}

func TestSemanticProfilerIsInertWithoutEnvironment(t *testing.T) {
	t.Setenv(semanticCPUProfileEnv, "")
	t.Setenv(semanticAllocProfileEnv, "")
	t.Setenv(semanticStatsEnv, "")
	stop, err := startSemanticProfileFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

func TestSemanticProfilerWritesAllocationStats(t *testing.T) {
	t.Setenv(semanticCPUProfileEnv, "")
	t.Setenv(semanticAllocProfileEnv, "")
	path := filepath.Join(t.TempDir(), "stats", "main.json")
	t.Setenv(semanticStatsEnv, path)
	stop, err := startSemanticProfileFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	profileTestSink = make([]*treeNode, 64)
	defer func() { profileTestSink = nil }()
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if payload, err := os.ReadFile(path); err != nil || len(payload) == 0 {
		t.Fatalf("allocation stats = %q, %v", payload, err)
	}
}

var profileTestSink []*treeNode
