package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func oneRecordFixture(
	timestamp uint32,
	source uint16,
	severity byte,
	kind byte,
	payload []byte,
) []byte {
	data := make([]byte, 12, 12+10+len(payload)+2)
	copy(data, "ABLELOG1")
	binary.LittleEndian.PutUint16(data[8:10], 1)
	record := make([]byte, 10+len(payload)+2)
	binary.LittleEndian.PutUint32(record[0:4], timestamp)
	binary.LittleEndian.PutUint16(record[4:6], source)
	record[6] = severity
	record[7] = kind
	binary.LittleEndian.PutUint16(record[8:10], uint16(len(payload)))
	copy(record[10:], payload)
	bytes := arrayFromSlice(append(data, record...))
	checksum, failure := recordChecksum(
		bytes,
		22,
		int32(len(payload)),
		int64(timestamp),
		int64(source),
		int64(severity),
		int64(kind),
	)
	if failure != nil {
		panic(failure.message)
	}
	binary.LittleEndian.PutUint16(
		record[10+len(payload):],
		uint16(checksum),
	)
	return append(data, record...)
}

func TestCheckedArithmeticAndEuclideanRemainder(t *testing.T) {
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
	quotient, remainder, failure = checkedDivModI64(-7, -3)
	if failure != nil || quotient != 3 || remainder != 2 {
		t.Fatalf("checkedDivModI64(-7, -3) = %d, %d, %#v", quotient, remainder, failure)
	}
}

func TestArrayBoundsAndI64MapSemantics(t *testing.T) {
	values, failure := arrayWithCapacity[int64](2)
	if failure != nil {
		t.Fatal(failure.message)
	}
	values.push(7)
	if got, getFailure := values.readSlot(0); getFailure != nil || got != 7 {
		t.Fatalf("readSlot(0) = %d, %#v", got, getFailure)
	}
	if _, getFailure := values.readSlot(1); getFailure == nil {
		t.Fatal("out-of-bounds read succeeded")
	}

	counts, failure := newI64Map(32)
	if failure != nil {
		t.Fatal(failure.message)
	}
	for key := int64(1); key <= 23; key++ {
		counts.rawSet(key, key*2)
	}
	counts.rawSet(7, 99)
	if got, ok := counts.rawGet(7); !ok || got != 99 {
		t.Fatalf("rawGet(7) = %d, %v", got, ok)
	}
	if _, ok := counts.rawGet(24); ok {
		t.Fatal("missing key was present")
	}
	if counts.hashIndex == nil || counts.hashIndexEntries != 23 {
		t.Fatalf("hash index state = %#v, %d", counts.hashIndex, counts.hashIndexEntries)
	}
}

func TestParseEventResultFailures(t *testing.T) {
	valid := oneRecordFixture(1, 2, 1, 0, []byte("A"))
	bytes := arrayFromSlice(valid)
	checksum, failure := readU16(bytes, 23)
	if failure != nil {
		t.Fatal(failure.message)
	}
	result := parseEvent(bytes, 22, 1, 1, 2, 1, 0, checksum)
	if !result.isOK() || result.value.payloadHash != 2292 {
		t.Fatalf("valid parse = %#v", result)
	}
	if result := parseEvent(bytes, 22, 1, 1, 2, 5, 0, checksum); result.isOK() || result.failure.code != 1 {
		t.Fatalf("severity failure = %#v", result)
	}
	if result := parseEvent(bytes, 22, 1, 1, 2, 1, 0, checksum+1); result.isOK() || result.failure.code != 3 {
		t.Fatalf("checksum failure = %#v", result)
	}
}

func TestOneRecordOutput(t *testing.T) {
	data := oneRecordFixture(1, 2, 1, 0, []byte("A"))
	output, failure := calculate(data, 1)
	if failure != nil {
		t.Fatal(failure.message)
	}
	const expected = "1:1:0:1:1,0,0,0:2:271064:897483"
	if output != expected {
		t.Fatalf("output = %q, want %q", output, expected)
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
	values := make([]*eventRecord, 32)
	for index := range values {
		values[index] = &eventRecord{source: int64(index)}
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

var profileTestSink []*eventRecord
