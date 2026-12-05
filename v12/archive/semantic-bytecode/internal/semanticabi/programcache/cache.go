package programcache

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/pkg/typechecker"
)

type Status string

const (
	StatusDisabled      Status = "disabled"
	StatusHit           Status = "hit"
	StatusMiss          Status = "miss"
	StatusMissCorrupt   Status = "miss-corrupt"
	StatusBypassChanged Status = "bypass-inputs-changed"
	StatusBypassError   Status = "bypass-cache-error"
	StatusNotPublished  Status = "miss-not-published"
)

type Result struct {
	Program    *semanticabi.ProgramImage
	Coverage   programlower.ProgramCoverage
	Check      typechecker.CheckResult
	Status     Status
	Key        Key
	Published  bool
	CacheError error
}

type Cache struct {
	root  string
	mu    sync.Mutex
	locks map[string]*keyLock
}

type keyLock struct {
	mutex sync.Mutex
	refs  int
}

func Open(root string) (*Cache, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("semantic image cache: empty root")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("semantic image cache: resolve root: %w", err)
	}
	return &Cache{
		root:  filepath.Clean(absolute),
		locks: make(map[string]*keyLock),
	}, nil
}

func (cache *Cache) Root() string {
	if cache == nil {
		return ""
	}
	return cache.root
}

func Prepare(cache *Cache, inputs KeyInputs) (Result, error) {
	if cache == nil {
		return lowerWithoutCache(inputs, StatusDisabled, nil)
	}
	key, err := BuildKey(inputs)
	if err != nil {
		status := StatusBypassError
		if errors.Is(err, ErrInputsChanged) {
			status = StatusBypassChanged
		}
		return lowerWithoutCache(inputs, status, err)
	}

	lockName := key.Hex()
	lock := cache.acquire(lockName)
	defer cache.release(lockName, lock)

	path := cache.entryPath(key)
	program, coverage, readStatus, readErr := cache.read(path, key)
	if readErr == nil && program != nil {
		return Result{
			Program:  program,
			Coverage: coverage,
			Status:   StatusHit,
			Key:      key,
		}, nil
	}

	status := StatusMiss
	var cacheErr error
	if errors.Is(readErr, errCorrupt) {
		status = StatusMissCorrupt
		cacheErr = readErr
	} else if readErr != nil {
		status = StatusBypassError
		cacheErr = readErr
	} else if readStatus != "" {
		status = readStatus
	}

	result, lowerErr := lowerWithoutCache(inputs, status, cacheErr)
	result.Key = key
	if lowerErr != nil || len(result.Check.Diagnostics) > 0 {
		return result, lowerErr
	}

	verifiedKey, verifyErr := BuildKey(inputs)
	if verifyErr != nil || verifiedKey.Digest != key.Digest {
		result.Status = StatusBypassChanged
		if verifyErr == nil {
			verifyErr = ErrInputsChanged
		}
		result.CacheError = verifyErr
		return result, nil
	}

	encoded, encodeErr := encodeRecord(key, result.Program, result.Coverage)
	if encodeErr != nil {
		result.Status = StatusNotPublished
		result.CacheError = encodeErr
		return result, nil
	}
	if publishErr := cache.publish(path, encoded); publishErr != nil {
		result.Status = StatusNotPublished
		result.CacheError = publishErr
		return result, nil
	}
	result.Published = true
	cache.pruneBestEffort(path)
	return result, nil
}

func lowerWithoutCache(inputs KeyInputs, status Status, cacheErr error) (Result, error) {
	program, coverage, check, err := programlower.LowerProgramWithCheck(
		inputs.Loaded,
		inputs.SourceRoot,
		inputs.ProgramID,
		inputs.LoweringOptions,
	)
	return Result{
		Program:    program,
		Coverage:   coverage,
		Check:      check,
		Status:     status,
		CacheError: cacheErr,
	}, err
}

func (cache *Cache) entryPath(key Key) string {
	return filepath.Join(cache.root, key.Hex()+".image")
}

func (cache *Cache) read(path string, key Key) (*semanticabi.ProgramImage, programlower.ProgramCoverage, Status, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, programlower.ProgramCoverage{}, StatusMiss, nil
	}
	if err != nil {
		return nil, programlower.ProgramCoverage{}, "", fmt.Errorf("semantic image cache: stat %s: %w", path, err)
	}
	if !info.Mode().IsRegular() || info.Size() < recordHeaderBytes || info.Size() > maxRecordBytes {
		return nil, programlower.ProgramCoverage{}, "", fmt.Errorf("%w: invalid cache entry size or type", errCorrupt)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return nil, programlower.ProgramCoverage{}, "", fmt.Errorf("semantic image cache: read %s: %w", path, err)
	}
	program, coverage, err := decodeRecord(encoded, key)
	return program, coverage, "", err
}

func (cache *Cache) publish(path string, encoded []byte) error {
	if err := os.MkdirAll(cache.root, 0o700); err != nil {
		return fmt.Errorf("semantic image cache: create root: %w", err)
	}
	staging, err := os.CreateTemp(cache.root, ".image-staging-*")
	if err != nil {
		return fmt.Errorf("semantic image cache: create staging file: %w", err)
	}
	stagingPath := staging.Name()
	defer os.Remove(stagingPath)
	if err := staging.Chmod(0o600); err != nil {
		staging.Close()
		return fmt.Errorf("semantic image cache: chmod staging file: %w", err)
	}
	if _, err := staging.Write(encoded); err != nil {
		staging.Close()
		return fmt.Errorf("semantic image cache: write staging file: %w", err)
	}
	if err := staging.Sync(); err != nil {
		staging.Close()
		return fmt.Errorf("semantic image cache: sync staging file: %w", err)
	}
	if err := staging.Close(); err != nil {
		return fmt.Errorf("semantic image cache: close staging file: %w", err)
	}
	if err := os.Rename(stagingPath, path); err != nil {
		return fmt.Errorf("semantic image cache: publish entry: %w", err)
	}
	if directory, err := os.Open(cache.root); err == nil {
		_ = directory.Sync()
		_ = directory.Close()
	}
	return nil
}

func (cache *Cache) acquire(name string) *keyLock {
	cache.mu.Lock()
	lock := cache.locks[name]
	if lock == nil {
		lock = &keyLock{}
		cache.locks[name] = lock
	}
	lock.refs++
	cache.mu.Unlock()
	lock.mutex.Lock()
	return lock
}

func (cache *Cache) release(name string, lock *keyLock) {
	lock.mutex.Unlock()
	cache.mu.Lock()
	defer cache.mu.Unlock()
	lock.refs--
	if lock.refs == 0 {
		delete(cache.locks, name)
	}
}
