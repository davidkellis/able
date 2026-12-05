package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programcache"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

const semanticSelectionTraceEnv = "ABLE_SEMANTIC_SELECTION_TRACE"

const (
	semanticImageCacheDirEnv     = "ABLE_SEMANTIC_IMAGE_CACHE_DIR"
	semanticImageCacheDisableEnv = "ABLE_SEMANTIC_IMAGE_CACHE_DISABLE"
)

func traceSemanticSelection(format string, arguments ...any) {
	if os.Getenv(semanticSelectionTraceEnv) != "" {
		fmt.Fprintf(os.Stderr, "semantic-bytecode: "+format+"\n", arguments...)
	}
}

type semanticSelection struct {
	selected  bool
	rejection error
	executor  *semanticruntime.Executor
	check     typechecker.CheckResult
}

type semanticPreparation struct {
	entryPath         string
	profile           string
	includeTests      bool
	searchRoots       []driver.SearchPath
	resolverOverrides map[string]string
}

// trySemanticBytecode performs every fallible selection step before Execute.
// A rejection leaves the loaded AST program untouched so the caller can
// construct a fresh legacy bytecode interpreter. Once selected, an execution
// error is a program failure and never causes a mid-instance fallback.
func trySemanticBytecode(
	loaded *driver.Program,
	sourceRoot string,
	preparation semanticPreparation,
	programArgs []string,
	print func(string),
) semanticSelection {
	// Freeze launch inputs before image preparation. Arguments are instance
	// state and deliberately do not participate in the reusable image key.
	arguments := semanticruntime.NewProgramArguments(programArgs)
	options := programlower.Options{
		HostFunctions: map[string]string{"able.math.hypot": "f64"},
		HostEffects: map[string]programlower.HostEffectSpec{
			"fs_read_lines_prefix_text_fast": {
				ReturnType: "IOError|String",
				EffectKind: semanticabi.ProgramEffectFile,
			},
			"fs_split_lines_fast": {
				ReturnType: "Array<String>",
				EffectKind: semanticabi.ProgramEffectFile,
			},
		},
	}
	supported := semanticruntime.FeatureSupport()
	cache, toolchainIdentity, cacheErr := openSemanticImageCache()
	if cacheErr != nil {
		traceSemanticSelection("image cache unavailable (%v); lowering directly", cacheErr)
	}
	preparationStart := time.Time{}
	if os.Getenv(semanticSelectionTraceEnv) != "" {
		preparationStart = time.Now()
	}
	prepared, err := programcache.Prepare(cache, programcache.KeyInputs{
		ToolchainIdentity: toolchainIdentity,
		EntryPath:         preparation.entryPath,
		Profile:           preparation.profile,
		SourceRoot:        sourceRoot,
		ProgramID:         1,
		IncludeTests:      preparation.includeTests,
		SearchRoots:       preparation.searchRoots,
		ResolverOverrides: preparation.resolverOverrides,
		Loaded:            loaded,
		LoweringOptions:   options,
		Supported:         supported,
	})
	if preparationStart.IsZero() {
		traceSemanticSelection("image cache %s", prepared.Status)
	} else {
		traceSemanticSelection(
			"image cache %s preparation_ns=%d",
			prepared.Status,
			time.Since(preparationStart).Nanoseconds(),
		)
	}
	if prepared.CacheError != nil {
		traceSemanticSelection("image cache detail: %v", prepared.CacheError)
	}
	program, check := prepared.Program, prepared.Check
	if err != nil {
		return semanticSelection{rejection: err, check: check}
	}
	if typechecker.HasErrors(check.Diagnostics) {
		return semanticSelection{check: check}
	}
	instance, err := semanticruntime.NewInstanceForProgram(
		program,
		supported,
		arguments,
	)
	if err != nil {
		return semanticSelection{rejection: err, check: check}
	}
	executor, err := semanticruntime.NewExecutor(
		instance,
		semanticruntime.HostServices{Print: print},
	)
	if err != nil {
		return semanticSelection{rejection: err, check: check}
	}
	return semanticSelection{selected: true, executor: executor, check: check}
}

func openSemanticImageCache() (*programcache.Cache, string, error) {
	if environmentEnabled(semanticImageCacheDisableEnv) {
		return nil, "", nil
	}
	root := strings.TrimSpace(os.Getenv(semanticImageCacheDirEnv))
	if root == "" {
		home, err := resolveAbleHome()
		if err != nil {
			return nil, "", err
		}
		root = filepath.Join(home, "cache", "semantic-images")
	}
	toolchainIdentity, err := programcache.CurrentToolchainIdentity(cliToolVersion)
	if err != nil {
		return nil, "", err
	}
	cache, err := programcache.Open(root)
	if err != nil {
		return nil, "", err
	}
	return cache, toolchainIdentity, nil
}

func environmentEnabled(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
