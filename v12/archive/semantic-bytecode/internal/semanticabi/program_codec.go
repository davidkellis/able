package semanticabi

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
)

func EncodeProgram(program *ProgramImage) ([]byte, error) {
	if err := ValidateProgram(program); err != nil {
		return nil, err
	}
	return encodeValidatedProgram(program)
}

// EncodeProgramForExecution validates both the image and its required feature
// support before producing the canonical frozen representation.
func EncodeProgramForExecution(program *ProgramImage, supported []ProgramFeatureSupport) ([]byte, error) {
	if err := ValidateProgram(program); err != nil {
		return nil, err
	}
	if err := preflightValidatedProgram(program, supported); err != nil {
		return nil, err
	}
	return encodeValidatedProgram(program)
}

func encodeValidatedProgram(program *ProgramImage) ([]byte, error) {
	encoded, err := json.Marshal(program)
	if err != nil {
		return nil, fmt.Errorf("semanticabi: encode program image: %w", err)
	}
	return encoded, nil
}

func DecodeProgram(encoded []byte) (*ProgramImage, error) {
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	var program ProgramImage
	if err := decoder.Decode(&program); err != nil {
		return nil, fmt.Errorf("semanticabi: decode program image: %w", err)
	}
	if err := requireProgramEOF(decoder); err != nil {
		return nil, err
	}
	if err := ValidateProgram(&program); err != nil {
		return nil, err
	}
	return &program, nil
}

func ProgramIdentity(program *ProgramImage) ([32]byte, error) {
	encoded, err := EncodeProgram(program)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(encoded), nil
}

func CloneProgram(program *ProgramImage) (*ProgramImage, error) {
	encoded, err := EncodeProgram(program)
	if err != nil {
		return nil, err
	}
	return DecodeProgram(encoded)
}

func requireProgramEOF(decoder *json.Decoder) error {
	var trailing any
	err := decoder.Decode(&trailing)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return fmt.Errorf("semanticabi: decode program image trailing data: %w", err)
	}
	return fmt.Errorf("semanticabi: decode program image has trailing value")
}
