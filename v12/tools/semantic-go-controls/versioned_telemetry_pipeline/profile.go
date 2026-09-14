package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
)

const (
	semanticCPUProfileEnv   = "ABLE_SEMANTIC_CPU_PROFILE"
	semanticAllocProfileEnv = "ABLE_SEMANTIC_ALLOC_PROFILE"
	semanticStatsEnv        = "ABLE_SEMANTIC_STATS"
)

type semanticAllocationStats struct {
	AllocatedBytes uint64 `json:"allocated_bytes"`
	Allocations    uint64 `json:"allocations"`
	Frees          uint64 `json:"frees"`
	GCCount        uint32 `json:"gc_count"`
}

type semanticAllocationSnapshot struct {
	totalAlloc uint64
	mallocs    uint64
	frees      uint64
	numGC      uint32
}

func startSemanticProfileFromEnv() (func() error, error) {
	cpuPath := strings.TrimSpace(os.Getenv(semanticCPUProfileEnv))
	allocPath := strings.TrimSpace(os.Getenv(semanticAllocProfileEnv))
	statsPath := strings.TrimSpace(os.Getenv(semanticStatsEnv))
	if cpuPath == "" && allocPath == "" && statsPath == "" {
		return func() error { return nil }, nil
	}
	if cpuPath != "" {
		if err := prepareProfileParent(cpuPath); err != nil {
			return nil, fmt.Errorf("prepare CPU profile: %w", err)
		}
	}
	if allocPath != "" {
		if err := prepareProfileParent(allocPath); err != nil {
			return nil, fmt.Errorf("prepare allocation profile: %w", err)
		}
	}
	if statsPath != "" {
		if err := prepareProfileParent(statsPath); err != nil {
			return nil, fmt.Errorf("prepare allocation stats: %w", err)
		}
	}

	var cpuFile *os.File
	if cpuPath != "" {
		file, err := os.Create(cpuPath)
		if err != nil {
			return nil, fmt.Errorf("create CPU profile: %w", err)
		}
		if err := pprof.StartCPUProfile(file); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("start CPU profile: %w", err)
		}
		cpuFile = file
	}
	previousRate := runtime.MemProfileRate
	if allocPath != "" {
		runtime.MemProfileRate = 1
	}
	start := readSemanticAllocationSnapshot()

	var stopOnce sync.Once
	var stopErr error
	return func() error {
		stopOnce.Do(func() {
			if allocPath != "" {
				defer func() {
					runtime.MemProfileRate = previousRate
				}()
			}
			if cpuFile != nil {
				pprof.StopCPUProfile()
				if err := cpuFile.Close(); err != nil {
					stopErr = fmt.Errorf("close CPU profile: %w", err)
					return
				}
			}
			end := readSemanticAllocationSnapshot()
			if statsPath != "" {
				if err := writeSemanticStats(statsPath, start, end); err != nil {
					stopErr = err
					return
				}
			}
			if allocPath != "" {
				runtime.GC()
				runtime.GC()
				if err := writeSemanticAllocationProfile(allocPath); err != nil {
					stopErr = err
				}
			}
		})
		return stopErr
	}, nil
}

func readSemanticAllocationSnapshot() semanticAllocationSnapshot {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return semanticAllocationSnapshot{
		totalAlloc: stats.TotalAlloc,
		mallocs:    stats.Mallocs,
		frees:      stats.Frees,
		numGC:      stats.NumGC,
	}
}

func writeSemanticStats(
	path string,
	start semanticAllocationSnapshot,
	end semanticAllocationSnapshot,
) error {
	stats := semanticAllocationStats{
		AllocatedBytes: end.totalAlloc - start.totalAlloc,
		Allocations:    end.mallocs - start.mallocs,
		Frees:          end.frees - start.frees,
		GCCount:        end.numGC - start.numGC,
	}
	payload, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return fmt.Errorf("encode allocation stats: %w", err)
	}
	if err := os.WriteFile(path, append(payload, '\n'), 0o644); err != nil {
		return fmt.Errorf("write allocation stats: %w", err)
	}
	return nil
}

func writeSemanticAllocationProfile(path string) error {
	profile := pprof.Lookup("allocs")
	if profile == nil {
		return fmt.Errorf("lookup allocation profile")
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create allocation profile: %w", err)
	}
	if err := profile.WriteTo(file, 0); err != nil {
		_ = file.Close()
		return fmt.Errorf("write allocation profile: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close allocation profile: %w", err)
	}
	return nil
}

func prepareProfileParent(path string) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	return os.MkdirAll(filepath.Dir(absolute), 0o755)
}
