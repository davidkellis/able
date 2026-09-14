package semanticruntime

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"able/interpreter-go/internal/semanticabi"
)

func readLinesPrefixText(path string, count int32) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if count <= 0 {
		return []byte{}, nil
	}
	var result bytes.Buffer
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), int(^uint(0)>>1))
	scanner.Split(scanNormalizedLine)
	for lines := int32(0); lines < count && scanner.Scan(); lines++ {
		_, _ = result.Write(scanner.Bytes())
		_ = result.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result.Bytes(), nil
}

func scanNormalizedLine(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for index, value := range data {
		switch value {
		case '\n':
			return index + 1, data[:index], nil
		case '\r':
			if index+1 == len(data) && !atEOF {
				return 0, nil, nil
			}
			advance := index + 1
			if index+1 < len(data) && data[index+1] == '\n' {
				advance++
			}
			return advance, data[:index], nil
		}
	}
	if atEOF && len(data) != 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func (executor *Executor) readLinesPrefixText(
	arguments []executionValue,
) (executionValue, error) {
	if len(arguments) != 2 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: fs_read_lines_prefix_text_fast expects two arguments",
		)
	}
	path, err := executor.stringValue(arguments[0])
	if err != nil {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: filesystem path: %w",
			err,
		)
	}
	countValue := arguments[1]
	if countValue.tag() != semanticabi.TagKindInteger || countValue.isWide() ||
		countValue.cell.IsIndirectImmediate() {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: filesystem prefix count is not i32",
		)
	}
	countKind := integerKind(countValue.aux())
	if !countKind.signed || countKind.bits != 32 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: filesystem prefix count is not i32",
		)
	}
	count := int32(signedValue(countValue.payload(), countKind.bits))
	contents, hostErr := executor.hosts.ReadLinesPrefixText(path, count)
	if hostErr != nil {
		return executor.newFilesystemError(path, hostErr)
	}
	cell, err := executor.newString(string(contents))
	return executionCell(cell), err
}

func (executor *Executor) splitLines(
	arguments []executionValue,
) (executionValue, error) {
	if len(arguments) != 1 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: fs_split_lines_fast expects one argument",
		)
	}
	text, err := executor.stringValue(arguments[0])
	if err != nil {
		return executionValue{}, err
	}
	if text == "" {
		return executor.newArrayFrom(nil, 0)
	}
	parts := strings.Split(text, "\n")
	if len(parts) != 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()
	values := make([]executionValue, len(parts))
	for index, part := range parts {
		cell, err := executor.newString(part)
		if err != nil {
			return executionValue{}, err
		}
		values[index] = executionCell(cell)
	}
	return executor.newArrayFrom(values, len(values))
}

func (executor *Executor) newFilesystemError(
	path string,
	hostErr error,
) (executionValue, error) {
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()
	kindDefinition, err := executor.findStructDefinitionInPackage(
		"able.io",
		filesystemErrorKind(hostErr),
	)
	if err != nil {
		return executionValue{}, err
	}
	kind, err := executor.newStruct(kindDefinition, nil)
	if err != nil {
		return executionValue{}, err
	}
	messageCell, err := executor.newString(hostErr.Error())
	if err != nil {
		return executionValue{}, err
	}
	pathCell, err := executor.newString(path)
	if err != nil {
		return executionValue{}, err
	}
	errorDefinition, err := executor.findStructDefinitionInPackage(
		"able.io",
		"IOError",
	)
	if err != nil {
		return executionValue{}, err
	}
	return executor.newStruct(
		errorDefinition,
		map[string]executionValue{
			"kind":    kind,
			"message": executionCell(messageCell),
			"path":    executionCell(pathCell),
		},
	)
}

func (executor *Executor) findStructDefinitionInPackage(
	packageName string,
	typeName string,
) (uint32, error) {
	candidates := make([]uint32, 0, 1)
	for _, definition := range executor.definitions[baseTypeName(typeName)] {
		record := executor.program.Definitions[definition]
		if record.Kind == semanticabi.ProgramDefinitionStruct &&
			executor.symbol(record.Package) == packageName {
			candidates = append(candidates, definition)
		}
	}
	if len(candidates) != 1 {
		return 0, fmt.Errorf(
			"semanticruntime: %s.%s has %d struct definitions",
			packageName,
			typeName,
			len(candidates),
		)
	}
	return candidates[0], nil
}

func filesystemErrorKind(err error) string {
	if err == nil {
		return "Other"
	}
	switch {
	case os.IsPermission(err) || errors.Is(err, os.ErrPermission) ||
		errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) ||
		strings.Contains(strings.ToLower(err.Error()), "permission denied"):
		return "PermissionDenied"
	case errors.Is(err, os.ErrNotExist):
		return "NotFound"
	case errors.Is(err, os.ErrExist):
		return "AlreadyExists"
	case errors.Is(err, os.ErrInvalid):
		return "InvalidInput"
	case errors.Is(err, os.ErrClosed):
		return "Closed"
	case errors.Is(err, syscall.EPIPE):
		return "BrokenPipe"
	case os.IsTimeout(err):
		return "TimedOut"
	default:
		return "Other"
	}
}
