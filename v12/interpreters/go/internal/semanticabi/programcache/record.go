package programcache

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"errors"
	"fmt"
	"io"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
)

var (
	recordMagic = [8]byte{'A', 'B', 'L', 'E', 'I', 'M', 'G', 0}
	errCorrupt  = errors.New("semantic image cache record is corrupt")
)

const (
	recordHeaderBytes = 84
	maxRecordBytes    = 64 << 20
)

type compactPayload struct {
	Program  semanticabi.ProgramImage
	Coverage programlower.ProgramCoverage
}

func encodeRecord(key Key, program *semanticabi.ProgramImage, coverage programlower.ProgramCoverage) ([]byte, error) {
	if err := semanticabi.ValidateProgram(program); err != nil {
		return nil, fmt.Errorf("semantic image cache: validate before encode: %w", err)
	}
	var payload bytes.Buffer
	if err := gob.NewEncoder(&payload).Encode(compactPayload{
		Program:  *program,
		Coverage: coverage,
	}); err != nil {
		return nil, fmt.Errorf("semantic image cache: encode compact payload: %w", err)
	}
	if payload.Len() > maxRecordBytes-recordHeaderBytes {
		return nil, fmt.Errorf("semantic image cache: compact payload is too large: %d bytes", payload.Len())
	}
	payloadDigest := sha256.Sum256(payload.Bytes())
	record := make([]byte, recordHeaderBytes+payload.Len())
	copy(record[:8], recordMagic[:])
	binary.BigEndian.PutUint16(record[8:10], SchemaVersion)
	copy(record[12:44], key.Digest[:])
	binary.BigEndian.PutUint64(record[44:52], uint64(payload.Len()))
	copy(record[52:84], payloadDigest[:])
	copy(record[recordHeaderBytes:], payload.Bytes())
	return record, nil
}

func decodeRecord(encoded []byte, key Key) (*semanticabi.ProgramImage, programlower.ProgramCoverage, error) {
	if len(encoded) < recordHeaderBytes || len(encoded) > maxRecordBytes {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: invalid size %d", errCorrupt, len(encoded))
	}
	if !bytes.Equal(encoded[:8], recordMagic[:]) {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: bad magic", errCorrupt)
	}
	if version := binary.BigEndian.Uint16(encoded[8:10]); version != SchemaVersion {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: unsupported schema %d", errCorrupt, version)
	}
	if encoded[10] != 0 || encoded[11] != 0 {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: reserved header bytes are nonzero", errCorrupt)
	}
	var storedKey [32]byte
	copy(storedKey[:], encoded[12:44])
	if !keyEqual(storedKey, key.Digest) {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: key mismatch", errCorrupt)
	}
	payloadBytes := binary.BigEndian.Uint64(encoded[44:52])
	if payloadBytes != uint64(len(encoded)-recordHeaderBytes) {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: payload length mismatch", errCorrupt)
	}
	payload := encoded[recordHeaderBytes:]
	storedDigest := encoded[52:84]
	actualDigest := sha256.Sum256(payload)
	if !bytes.Equal(storedDigest, actualDigest[:]) {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: payload checksum mismatch", errCorrupt)
	}

	decoder := gob.NewDecoder(bytes.NewReader(payload))
	var decoded compactPayload
	if err := decoder.Decode(&decoded); err != nil {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: decode compact payload: %v", errCorrupt, err)
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			err = errors.New("trailing value")
		}
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: %v", errCorrupt, err)
	}
	if err := semanticabi.ValidateProgram(&decoded.Program); err != nil {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: validate compact payload: %v", errCorrupt, err)
	}
	if !decoded.Coverage.Complete() {
		return nil, programlower.ProgramCoverage{}, fmt.Errorf("%w: incomplete program coverage", errCorrupt)
	}
	return &decoded.Program, decoded.Coverage, nil
}
