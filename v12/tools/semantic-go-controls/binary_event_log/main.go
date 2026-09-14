package main

import (
	"fmt"
	"os"
)

const (
	defaultRounds int32 = 1_024
	profileRounds int32 = 4_096
	checksumMod   int64 = 1_000_003
)

type eventRecord struct {
	timestamp   int64
	source      int64
	severity    int64
	kind        int64
	payloadHash int64
}

type eventResult struct {
	value   *eventRecord
	failure *control
}

type i64Result struct {
	value   int64
	failure *control
}

func eventError(code int32) *control {
	return &control{
		kind:    controlDecode,
		code:    code,
		message: "invalid binary event record",
	}
}

func (result eventResult) isOK() bool {
	return result.failure == nil
}

func (result eventResult) unwrapOr(fallback *eventRecord) *eventRecord {
	if result.failure != nil {
		return fallback
	}
	return result.value
}

func (result eventResult) mapI64(
	transform func(*eventRecord) (int64, *control),
) i64Result {
	if result.failure != nil {
		return i64Result{failure: result.failure}
	}
	value, failure := transform(result.value)
	return i64Result{value: value, failure: failure}
}

func (result i64Result) unwrapOr(fallback int64) int64 {
	if result.failure != nil {
		return fallback
	}
	return result.value
}

func addProduct(value, term, factor int64) (int64, *control) {
	product, failure := checkedMulI64(term, factor)
	if failure != nil {
		return 0, failure
	}
	return checkedAddI64(value, product)
}

func readU16(bytes *array[byte], offset int32) (int64, *control) {
	first, failure := bytes.readSlot(offset)
	if failure != nil {
		return 0, failure
	}
	secondOffset, failure := checkedAddI32(offset, 1)
	if failure != nil {
		return 0, failure
	}
	second, failure := bytes.readSlot(secondOffset)
	if failure != nil {
		return 0, failure
	}
	return addProduct(int64(first), int64(second), 256)
}

func readU32(bytes *array[byte], offset int32) (int64, *control) {
	value, failure := readU16(bytes, offset)
	if failure != nil {
		return 0, failure
	}
	thirdOffset, failure := checkedAddI32(offset, 2)
	if failure != nil {
		return 0, failure
	}
	third, failure := bytes.readSlot(thirdOffset)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, int64(third), 65_536)
	if failure != nil {
		return 0, failure
	}
	fourthOffset, failure := checkedAddI32(offset, 3)
	if failure != nil {
		return 0, failure
	}
	fourth, failure := bytes.readSlot(fourthOffset)
	if failure != nil {
		return 0, failure
	}
	return addProduct(value, int64(fourth), 16_777_216)
}

func validHeader(bytes *array[byte]) (bool, *control) {
	if bytes.len() < 12 {
		return false, nil
	}
	const magic = "ABLELOG1"
	for index := int32(0); index < int32(len(magic)); {
		current, failure := bytes.readSlot(index)
		if failure != nil {
			return false, failure
		}
		if current != magic[index] {
			return false, nil
		}
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return false, failure
		}
	}
	return true, nil
}

func recordChecksum(
	bytes *array[byte],
	payloadStart int32,
	payloadLength int32,
	timestamp int64,
	source int64,
	severity int64,
	kind int64,
) (int64, *control) {
	low, failure := checkedRemI64(timestamp, 65_536)
	if failure != nil {
		return 0, failure
	}
	high, failure := checkedFloorDivI64(timestamp, 65_536)
	if failure != nil {
		return 0, failure
	}
	value, failure := checkedAddI64(low, high)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, source, 3)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, severity, 5)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, kind, 7)
	if failure != nil {
		return 0, failure
	}
	for index := int32(0); index < payloadLength; {
		slot, indexFailure := checkedAddI32(payloadStart, index)
		if indexFailure != nil {
			return 0, indexFailure
		}
		current, indexFailure := bytes.readSlot(slot)
		if indexFailure != nil {
			return 0, indexFailure
		}
		weight, indexFailure := checkedAddI64(int64(index), 1)
		if indexFailure != nil {
			return 0, indexFailure
		}
		value, failure = addProduct(value, int64(current), weight)
		if failure != nil {
			return 0, failure
		}
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return 0, failure
		}
	}
	return checkedRemI64(value, 65_536)
}

func parseEvent(
	bytes *array[byte],
	payloadStart int32,
	payloadLength int32,
	timestamp int64,
	source int64,
	severity int64,
	kind int64,
	checksum int64,
) eventResult {
	if severity > 4 {
		return eventResult{failure: eventError(1)}
	}
	if kind > 3 {
		return eventResult{failure: eventError(2)}
	}
	computed, failure := recordChecksum(
		bytes,
		payloadStart,
		payloadLength,
		timestamp,
		source,
		severity,
		kind,
	)
	if failure != nil {
		return eventResult{failure: failure}
	}
	if computed != checksum {
		return eventResult{failure: eventError(3)}
	}

	payloadHash := int64(17)
	for index := int32(0); index < payloadLength; {
		slot, indexFailure := checkedAddI32(payloadStart, index)
		if indexFailure != nil {
			return eventResult{failure: indexFailure}
		}
		current, indexFailure := bytes.readSlot(slot)
		if indexFailure != nil {
			return eventResult{failure: indexFailure}
		}
		if current < 32 || current > 126 {
			return eventResult{failure: eventError(4)}
		}
		payloadHash, failure = checkedMulI64(payloadHash, 131)
		if failure != nil {
			return eventResult{failure: failure}
		}
		payloadHash, failure = checkedAddI64(payloadHash, int64(current))
		if failure != nil {
			return eventResult{failure: failure}
		}
		payloadHash, failure = checkedRemI64(payloadHash, checksumMod)
		if failure != nil {
			return eventResult{failure: failure}
		}
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return eventResult{failure: failure}
		}
	}
	return eventResult{value: &eventRecord{
		timestamp:   timestamp,
		source:      source,
		severity:    severity,
		kind:        kind,
		payloadHash: payloadHash,
	}}
}

func scoreEvent(record *eventRecord, sequence, salt int64) (int64, *control) {
	value, failure := checkedRemI64(record.timestamp, checksumMod)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, record.source, 31)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, record.severity, 17)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, record.kind, 13)
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedAddI64(value, record.payloadHash)
	if failure != nil {
		return 0, failure
	}
	value, failure = addProduct(value, sequence, 3)
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedAddI64(value, salt)
	if failure != nil {
		return 0, failure
	}
	for step := int64(0); step < 3; {
		value, failure = checkedMulI64(value, 67)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, record.source)
		if failure != nil {
			return 0, failure
		}
		value, failure = addProduct(value, record.kind, step)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, salt)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedRemI64(value, checksumMod)
		if failure != nil {
			return 0, failure
		}
		step, failure = checkedAddI64(step, 1)
		if failure != nil {
			return 0, failure
		}
	}
	return value, nil
}

func updateAcceptedChecksum(
	checksum int64,
	value int64,
	source int64,
	kind int64,
	sequence int64,
) (int64, *control) {
	checksum, failure := addProduct(checksum, value, 7)
	if failure != nil {
		return 0, failure
	}
	checksum, failure = addProduct(checksum, source, 19)
	if failure != nil {
		return 0, failure
	}
	checksum, failure = addProduct(checksum, kind, 23)
	if failure != nil {
		return 0, failure
	}
	checksum, failure = addProduct(checksum, sequence, 3)
	if failure != nil {
		return 0, failure
	}
	return checkedRemI64(checksum, checksumMod)
}

func updateRejectedChecksum(
	checksum int64,
	fallback int64,
	kind int64,
	sequence int64,
) (int64, *control) {
	checksum, failure := addProduct(checksum, fallback, 11)
	if failure != nil {
		return 0, failure
	}
	checksum, failure = addProduct(checksum, kind, 13)
	if failure != nil {
		return 0, failure
	}
	checksum, failure = addProduct(checksum, sequence, 5)
	if failure != nil {
		return 0, failure
	}
	return checkedRemI64(checksum, checksumMod)
}

func calculate(data []byte, rounds int32) (string, *control) {
	bytes := arrayFromSlice(data)
	headerOK, failure := validHeader(bytes)
	if failure != nil {
		return "", failure
	}
	if !headerOK {
		return "invalid binary event log", nil
	}
	recordCountValue, failure := readU16(bytes, 8)
	if failure != nil {
		return "", failure
	}
	recordCount, failure := checkedI64ToI32(recordCountValue)
	if failure != nil {
		return "", failure
	}
	buckets, failure := arrayWithCapacity[int64](4)
	if failure != nil {
		return "", failure
	}
	for index := int32(0); index < 4; {
		buckets.push(0)
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return "", failure
		}
	}
	sourceCounts, failure := newI64Map(32)
	if failure != nil {
		return "", failure
	}
	var accepted, rejected, sequence, total, checksum int64
	const salt int64 = 29
	scorer := func(record *eventRecord, current int64) (int64, *control) {
		return scoreEvent(record, current, salt)
	}

	for round := int32(0); round < rounds; {
		offset := int32(12)
		for recordIndex := int32(0); recordIndex < recordCount; {
			timestamp, readFailure := readU32(bytes, offset)
			if readFailure != nil {
				return "", readFailure
			}
			sourceOffset, readFailure := checkedAddI32(offset, 4)
			if readFailure != nil {
				return "", readFailure
			}
			source, readFailure := readU16(bytes, sourceOffset)
			if readFailure != nil {
				return "", readFailure
			}
			severityOffset, readFailure := checkedAddI32(offset, 6)
			if readFailure != nil {
				return "", readFailure
			}
			severityByte, readFailure := bytes.readSlot(severityOffset)
			if readFailure != nil {
				return "", readFailure
			}
			kindOffset, readFailure := checkedAddI32(offset, 7)
			if readFailure != nil {
				return "", readFailure
			}
			kindByte, readFailure := bytes.readSlot(kindOffset)
			if readFailure != nil {
				return "", readFailure
			}
			lengthOffset, readFailure := checkedAddI32(offset, 8)
			if readFailure != nil {
				return "", readFailure
			}
			payloadLengthValue, readFailure := readU16(bytes, lengthOffset)
			if readFailure != nil {
				return "", readFailure
			}
			payloadLength, readFailure := checkedI64ToI32(payloadLengthValue)
			if readFailure != nil {
				return "", readFailure
			}
			payloadStart, readFailure := checkedAddI32(offset, 10)
			if readFailure != nil {
				return "", readFailure
			}
			payloadEnd, readFailure := checkedAddI32(payloadStart, payloadLength)
			if readFailure != nil {
				return "", readFailure
			}
			storedChecksum, readFailure := readU16(bytes, payloadEnd)
			if readFailure != nil {
				return "", readFailure
			}
			offset, readFailure = checkedAddI32(payloadEnd, 2)
			if readFailure != nil {
				return "", readFailure
			}

			resolved := parseEvent(
				bytes,
				payloadStart,
				payloadLength,
				timestamp,
				source,
				int64(severityByte),
				int64(kindByte),
				storedChecksum,
			)
			if resolved.isOK() {
				accepted, failure = checkedAddI64(accepted, 1)
				if failure != nil {
					return "", failure
				}
				fallbackRecord := &eventRecord{}
				record := resolved.unwrapOr(fallbackRecord)
				value := resolved.mapI64(func(current *eventRecord) (int64, *control) {
					return scorer(current, sequence)
				}).unwrapOr(0)
				bucket, bucketFailure := checkedI64ToI32(record.kind)
				if bucketFailure != nil {
					return "", bucketFailure
				}
				bucketValue, bucketFailure := buckets.readSlot(bucket)
				if bucketFailure != nil {
					return "", bucketFailure
				}
				bucketValue, bucketFailure = checkedAddI64(bucketValue, 1)
				if bucketFailure != nil {
					return "", bucketFailure
				}
				if bucketFailure = buckets.writeSlot(bucket, bucketValue); bucketFailure != nil {
					return "", bucketFailure
				}
				count, countFailure := checkedAddI64(
					mapCount(sourceCounts, record.source),
					1,
				)
				if countFailure != nil {
					return "", countFailure
				}
				sourceCounts.rawSet(record.source, count)
				total, failure = checkedAddI64(total, value)
				if failure != nil {
					return "", failure
				}
				checksum, failure = updateAcceptedChecksum(
					checksum,
					value,
					record.source,
					record.kind,
					sequence,
				)
				if failure != nil {
					return "", failure
				}
			} else {
				rejected, failure = checkedAddI64(rejected, 1)
				if failure != nil {
					return "", failure
				}
				sequenceRemainder, fallbackFailure := checkedRemI64(sequence, 101)
				if fallbackFailure != nil {
					return "", fallbackFailure
				}
				fallback, fallbackFailure := checkedAddI64(97, sequenceRemainder)
				if fallbackFailure != nil {
					return "", fallbackFailure
				}
				fallback, fallbackFailure = checkedAddI64(fallback, source)
				if fallbackFailure != nil {
					return "", fallbackFailure
				}
				total, failure = checkedAddI64(total, fallback)
				if failure != nil {
					return "", failure
				}
				checksum, failure = updateRejectedChecksum(
					checksum,
					fallback,
					int64(kindByte),
					sequence,
				)
				if failure != nil {
					return "", failure
				}
			}
			sequence, failure = checkedAddI64(sequence, 1)
			if failure != nil {
				return "", failure
			}
			recordIndex, failure = checkedAddI32(recordIndex, 1)
			if failure != nil {
				return "", failure
			}
		}
		round, failure = checkedAddI32(round, 1)
		if failure != nil {
			return "", failure
		}
	}

	var distinct, sourceChecksum int64
	for source := int64(1); source <= 23; {
		count := mapCount(sourceCounts, source)
		if count > 0 {
			distinct, failure = checkedAddI64(distinct, 1)
			if failure != nil {
				return "", failure
			}
			sourceChecksum, failure = addProduct(sourceChecksum, source, count)
			if failure != nil {
				return "", failure
			}
		}
		source, failure = checkedAddI64(source, 1)
		if failure != nil {
			return "", failure
		}
	}
	bucket0, failure := buckets.readSlot(0)
	if failure != nil {
		return "", failure
	}
	bucket1, failure := buckets.readSlot(1)
	if failure != nil {
		return "", failure
	}
	bucket2, failure := buckets.readSlot(2)
	if failure != nil {
		return "", failure
	}
	bucket3, failure := buckets.readSlot(3)
	if failure != nil {
		return "", failure
	}
	return fmt.Sprintf(
		"%d:%d:%d:%d:%d,%d,%d,%d:%d:%d:%d",
		sequence,
		accepted,
		rejected,
		distinct,
		bucket0,
		bucket1,
		bucket2,
		bucket3,
		sourceChecksum,
		total,
		checksum,
	), nil
}

func main() {
	path := "events.bin"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	rounds := defaultRounds
	if len(os.Args) > 2 && os.Args[2] == "--profile" {
		rounds = profileRounds
	}
	stopProfile, profileFailure := startSemanticProfileFromEnv()
	if profileFailure != nil {
		fmt.Fprintln(os.Stderr, profileFailure)
		os.Exit(1)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		_ = stopProfile()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	output, failure := calculate(data, rounds)
	if profileFailure = stopProfile(); profileFailure != nil {
		fmt.Fprintln(os.Stderr, profileFailure)
		os.Exit(1)
	}
	if failure != nil {
		fmt.Fprintln(os.Stderr, failure.message)
		os.Exit(1)
	}
	fmt.Println(output)
}
