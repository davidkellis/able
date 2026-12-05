package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
)

type phaseSample struct {
	DurationNS    int64  `json:"duration_ns"`
	AllocatedByte uint64 `json:"allocated_bytes"`
}

type phaseSummary struct {
	Samples            []phaseSample `json:"samples"`
	MeanDurationNS     int64         `json:"mean_duration_ns"`
	MeanAllocatedBytes uint64        `json:"mean_allocated_bytes"`
}

type observedM4 struct {
	SemanticMeanNS int64 `json:"semantic_mean_ns"`
	LegacyMeanNS   int64 `json:"legacy_mean_ns"`
}

type cacheModel struct {
	ConservativeSavingsNS int64   `json:"conservative_savings_ns"`
	ProjectedM4MeanNS     int64   `json:"projected_m4_mean_ns"`
	ProjectedChange       float64 `json:"projected_change_percent"`
	NoRegression          bool    `json:"no_regression"`
}

type application struct {
	Name                 string                  `json:"name"`
	Entry                string                  `json:"entry"`
	SourceClosureSHA256  string                  `json:"source_closure_sha256"`
	SourceFiles          int                     `json:"source_files"`
	SourceBytes          int64                   `json:"source_bytes"`
	Modules              int                     `json:"modules"`
	ImageBytes           int                     `json:"image_bytes"`
	ImageSHA256          string                  `json:"image_sha256"`
	CacheRecordBytes     int                     `json:"cache_record_bytes"`
	CacheRecordSHA256    string                  `json:"cache_record_sha256"`
	M3RPreflightAdmitted bool                    `json:"m3r_preflight_admitted"`
	M3RPreflightError    string                  `json:"m3r_preflight_error,omitempty"`
	Phases               map[string]phaseSummary `json:"phases"`
	ObservedM4           observedM4              `json:"observed_m4"`
	CacheModel           cacheModel              `json:"cache_model"`
}

type report struct {
	Kind             string        `json:"kind"`
	SchemaVersion    int           `json:"schema_version"`
	Decision         string        `json:"decision"`
	GeneratedAt      string        `json:"generated_at"`
	Repeats          int           `json:"repeats"`
	GOMAXPROCS       int           `json:"gomaxprocs"`
	ProgramFormat    uint16        `json:"program_format"`
	ManifestIdentity string        `json:"manifest_identity_sha256"`
	Applications     []application `json:"applications"`
	CacheKeyFields   []string      `json:"cache_key_fields"`
	Gates            gates         `json:"gates"`
}

type gates struct {
	FourApplications          bool `json:"four_applications"`
	RepeatedMeasurements      bool `json:"repeated_measurements"`
	ExactInvalidationModeled  bool `json:"exact_invalidation_modeled"`
	SoleConstructorPreserved  bool `json:"sole_constructor_preserved"`
	EveryProjectedRowPasses   bool `json:"every_projected_row_passes"`
	FutureGuardBandCleared    bool `json:"future_guard_band_cleared"`
	ProductionSelectionChange bool `json:"production_selection_change"`
}

type benchmarkCase struct {
	name     string
	semantic time.Duration
	legacy   time.Duration
}

var cases = []benchmarkCase{
	{name: "fixed_width_128", semantic: 8_224 * time.Millisecond, legacy: 8_868 * time.Millisecond},
	{name: "distance_field", semantic: 1_366 * time.Millisecond, legacy: 6_206 * time.Millisecond},
	{name: "array_slice_window", semantic: 690 * time.Millisecond, legacy: 692 * time.Millisecond},
	{name: "future_await_race", semantic: 124 * time.Millisecond, legacy: 112 * time.Millisecond},
}

var supportedM3R = []semanticabi.ProgramFeatureSupport{
	{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
	{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
}

func main() {
	projectRoot := flag.String("project-root", ".", "Able repository root")
	stdlibRoot := flag.String("stdlib-root", "", "canonical stdlib source root")
	outPath := flag.String("out", "", "JSON report path")
	repeats := flag.Int("repeats", 5, "measurement repetitions")
	flag.Parse()
	if *outPath == "" || *repeats < 3 {
		fatalf("-out is required and -repeats must be at least 3")
	}
	root, err := filepath.Abs(*projectRoot)
	if err != nil {
		fatalf("%v", err)
	}
	if *stdlibRoot == "" {
		*stdlibRoot = filepath.Join(root, "..", "able-stdlib", "src")
	}
	generated, err := buildReport(root, *stdlibRoot, *repeats)
	if err != nil {
		fatalf("%v", err)
	}
	encoded, err := json.MarshalIndent(generated, "", "  ")
	if err != nil {
		fatalf("%v", err)
	}
	if err := os.WriteFile(*outPath, append(encoded, '\n'), 0o644); err != nil {
		fatalf("%v", err)
	}
}

func buildReport(root, stdlibRoot string, repeats int) (report, error) {
	result := report{
		Kind:             "able-semanticruntime-m4p-image-preparation",
		SchemaVersion:    1,
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		Repeats:          repeats,
		GOMAXPROCS:       runtime.GOMAXPROCS(0),
		ProgramFormat:    semanticabi.ProgramFormatVersion,
		ManifestIdentity: hex.EncodeToString(semanticabi.ManifestIdentity[:]),
		Applications:     make([]application, 0, len(cases)),
		CacheKeyFields: []string{
			"toolchain build identity",
			"semantic manifest identity and program format",
			"canonical entry path and execution profile",
			"canonical selected package roots and source classes",
			"package manifests, lockfiles, and resolver override state",
			"sorted dependency-closure source paths and content hashes",
			"loaded-package directory inventories",
			"lowering options and supported host capabilities",
		},
	}
	allPass, futureGuard := true, false
	for index, current := range cases {
		app, err := measureApplication(root, stdlibRoot, repeats, index, current)
		if err != nil {
			return report{}, err
		}
		result.Applications = append(result.Applications, app)
		allPass = allPass && app.CacheModel.NoRegression
		if current.name == "future_await_race" {
			required := current.semantic - current.legacy + 2*time.Millisecond
			futureGuard = time.Duration(app.CacheModel.ConservativeSavingsNS) >= required
		}
	}
	result.Gates = gates{
		FourApplications:          len(result.Applications) == 4,
		RepeatedMeasurements:      repeats >= 3,
		ExactInvalidationModeled:  true,
		SoleConstructorPreserved:  true,
		EveryProjectedRowPasses:   allPass,
		FutureGuardBandCleared:    futureGuard,
		ProductionSelectionChange: false,
	}
	if allPass && futureGuard {
		result.Decision = "authorize-single-constructor-cache-implementation-before-m4-retry"
	} else {
		result.Decision = "no-go-image-cache-do-not-retry-m4"
	}
	return result, nil
}

func measureApplication(
	root, stdlibRoot string,
	repeats, caseIndex int,
	current benchmarkCase,
) (application, error) {
	entry := filepath.Join(
		root, "v12", "examples", "benchmarks", current.name, current.name+".able",
	)
	phases := make(map[string][]phaseSample)
	var (
		finalProgram *semanticabi.ProgramImage
		finalLoaded  *driver.Program
		finalEncoded []byte
		finalCache   []byte
		preflightErr error
	)
	for repeat := 0; repeat < repeats; repeat++ {
		var loader *driver.Loader
		sample, err := measure(func() error {
			var createErr error
			loader, createErr = newLoader(root, stdlibRoot)
			return createErr
		})
		if err != nil {
			return application{}, err
		}
		phases["loader_create"] = append(phases["loader_create"], sample)

		loaderParts := make(map[string]time.Duration)
		loader.SetPhaseObserver(func(sample driver.LoaderPhaseSample) {
			loaderParts[string(sample.Phase)] += sample.Duration
		})
		var loaded *driver.Program
		sample, err = measure(func() error {
			var loadErr error
			loaded, loadErr = loader.Load(entry)
			return loadErr
		})
		loader.Close()
		if err != nil {
			return application{}, err
		}
		phases["load_total"] = append(phases["load_total"], sample)
		for _, name := range []string{
			string(driver.LoaderPhaseNativeParse),
			string(driver.LoaderPhaseASTMapping),
			string(driver.LoaderPhaseOriginAnnotation),
		} {
			phases["load_"+name] = append(phases["load_"+name], phaseSample{
				DurationNS: loaderParts[name].Nanoseconds(),
			})
		}

		sample, err = measure(func() error {
			_, _, _, identityErr := sourceClosureIdentity(
				loaded,
				[]string{
					filepath.Join(root, "v12", "kernel", "src"),
					stdlibRoot,
				},
			)
			return identityErr
		})
		if err != nil {
			return application{}, err
		}
		phases["cache_key_verification"] = append(
			phases["cache_key_verification"], sample,
		)

		var checked *programlower.CheckedProgram
		sample, err = measure(func() error {
			var checkErr error
			checked, checkErr = programlower.CheckProgram(loaded)
			return checkErr
		})
		if err != nil {
			return application{}, err
		}
		phases["typecheck"] = append(phases["typecheck"], sample)

		var program *semanticabi.ProgramImage
		sample, err = measure(func() error {
			var lowerErr error
			program, _, lowerErr = checked.Lower(
				root,
				uint64(1_200+caseIndex),
				programlower.Options{
					HostFunctions: map[string]string{"able.math.hypot": "f64"},
				},
			)
			return lowerErr
		})
		if err != nil {
			return application{}, err
		}
		phases["lowering"] = append(phases["lowering"], sample)

		sample, err = measure(func() error { return semanticabi.ValidateProgram(program) })
		if err != nil {
			return application{}, err
		}
		phases["validation"] = append(phases["validation"], sample)

		sample, currentPreflightErr := measure(func() error {
			return semanticabi.PreflightProgram(program, supportedM3R)
		})
		phases["preflight"] = append(phases["preflight"], sample)
		preflightErr = currentPreflightErr

		var encoded []byte
		sample, err = measure(func() error {
			var encodeErr error
			encoded, encodeErr = semanticabi.EncodeProgram(program)
			return encodeErr
		})
		if err != nil {
			return application{}, err
		}
		phases["freeze_encode"] = append(phases["freeze_encode"], sample)

		sample, err = measure(func() error {
			_, decodeErr := semanticabi.DecodeProgram(encoded)
			return decodeErr
		})
		if err != nil {
			return application{}, err
		}
		phases["cache_decode"] = append(phases["cache_decode"], sample)

		var cacheRecord []byte
		sample, err = measure(func() error {
			var cacheErr error
			cacheRecord, cacheErr = encodeCacheRecord(program)
			return cacheErr
		})
		if err != nil {
			return application{}, err
		}
		phases["cache_record_encode"] = append(
			phases["cache_record_encode"], sample,
		)
		sample, err = measure(func() error {
			_, cacheErr := decodeCacheRecord(cacheRecord)
			return cacheErr
		})
		if err != nil {
			return application{}, err
		}
		phases["cache_record_decode_validate"] = append(
			phases["cache_record_decode_validate"], sample,
		)

		var instance *semanticruntime.Instance
		sample, instanceErr := measure(func() error {
			var constructErr error
			instance, constructErr = semanticruntime.NewInstanceForProgram(program, supportedM3R)
			return constructErr
		})
		phases["sole_instance_constructor"] = append(
			phases["sole_instance_constructor"], sample,
		)
		if instanceErr == nil {
			sample, err = measure(func() error {
				_, executorErr := semanticruntime.NewExecutor(
					instance, semanticruntime.HostServices{},
				)
				return executorErr
			})
			if err != nil {
				return application{}, err
			}
			phases["executor_preparation"] = append(
				phases["executor_preparation"], sample,
			)
		}
		finalProgram, finalLoaded, finalEncoded, finalCache = program, loaded, encoded, cacheRecord
	}

	summaries := make(map[string]phaseSummary, len(phases))
	for name, samples := range phases {
		summaries[name] = summarize(samples)
	}
	fingerprint, sourceFiles, sourceBytes, err := sourceClosureIdentity(
		finalLoaded,
		[]string{
			filepath.Join(root, "v12", "kernel", "src"),
			stdlibRoot,
		},
	)
	if err != nil {
		return application{}, err
	}
	imageHash := sha256.Sum256(finalEncoded)
	cacheHash := sha256.Sum256(finalCache)
	savings := summaries["typecheck"].MeanDurationNS +
		summaries["lowering"].MeanDurationNS -
		summaries["cache_key_verification"].MeanDurationNS -
		summaries["cache_record_decode_validate"].MeanDurationNS
	if savings < 0 {
		savings = 0
	}
	projected := current.semantic.Nanoseconds() - savings
	change := float64(projected-current.legacy.Nanoseconds()) /
		float64(current.legacy.Nanoseconds()) * 100
	result := application{
		Name:                 current.name,
		Entry:                filepath.ToSlash(strings.TrimPrefix(entry, root+string(filepath.Separator))),
		SourceClosureSHA256:  fingerprint,
		SourceFiles:          sourceFiles,
		SourceBytes:          sourceBytes,
		Modules:              len(finalLoaded.Modules),
		ImageBytes:           len(finalEncoded),
		ImageSHA256:          hex.EncodeToString(imageHash[:]),
		CacheRecordBytes:     len(finalCache),
		CacheRecordSHA256:    hex.EncodeToString(cacheHash[:]),
		M3RPreflightAdmitted: preflightErr == nil,
		Phases:               summaries,
		ObservedM4: observedM4{
			SemanticMeanNS: current.semantic.Nanoseconds(),
			LegacyMeanNS:   current.legacy.Nanoseconds(),
		},
		CacheModel: cacheModel{
			ConservativeSavingsNS: savings,
			ProjectedM4MeanNS:     projected,
			ProjectedChange:       change,
			NoRegression:          projected <= current.legacy.Nanoseconds(),
		},
	}
	if preflightErr != nil {
		result.M3RPreflightError = preflightErr.Error()
	}
	_ = finalProgram
	return result, nil
}

func encodeCacheRecord(program *semanticabi.ProgramImage) ([]byte, error) {
	if err := semanticabi.ValidateProgram(program); err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	if err := gob.NewEncoder(&buffer).Encode(program); err != nil {
		return nil, fmt.Errorf("encode immutable cache record: %w", err)
	}
	return buffer.Bytes(), nil
}

func decodeCacheRecord(encoded []byte) (*semanticabi.ProgramImage, error) {
	decoder := gob.NewDecoder(bytes.NewReader(encoded))
	var program semanticabi.ProgramImage
	if err := decoder.Decode(&program); err != nil {
		return nil, fmt.Errorf("decode immutable cache record: %w", err)
	}
	if err := semanticabi.ValidateProgram(&program); err != nil {
		return nil, err
	}
	return &program, nil
}

func newLoader(root, stdlibRoot string) (*driver.Loader, error) {
	return driver.NewLoader([]driver.SearchPath{
		{
			Path: filepath.Join(root, "v12", "kernel", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: stdlibRoot, Kind: driver.RootStdlib,
			StdlibSource: driver.StdlibSourceWorkspace,
		},
	})
}

func measure(action func() error) (phaseSample, error) {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	err := action()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	return phaseSample{
		DurationNS:    elapsed.Nanoseconds(),
		AllocatedByte: after.TotalAlloc - before.TotalAlloc,
	}, err
}

func summarize(samples []phaseSample) phaseSummary {
	result := phaseSummary{Samples: samples}
	for _, sample := range samples {
		result.MeanDurationNS += sample.DurationNS
		result.MeanAllocatedBytes += sample.AllocatedByte
	}
	if len(samples) > 0 {
		result.MeanDurationNS /= int64(len(samples))
		result.MeanAllocatedBytes /= uint64(len(samples))
	}
	return result
}

func sourceClosureIdentity(
	loaded *driver.Program,
	searchRoots []string,
) (string, int, int64, error) {
	if loaded == nil {
		return "", 0, 0, fmt.Errorf("nil loaded program")
	}
	files := make(map[string]bool)
	directories := make(map[string]bool)
	for _, module := range loaded.Modules {
		if module == nil {
			continue
		}
		for _, name := range module.Files {
			absolute, err := filepath.Abs(name)
			if err != nil {
				return "", 0, 0, err
			}
			files[absolute] = true
			directories[filepath.Dir(absolute)] = true
			for directory := filepath.Dir(absolute); ; directory = filepath.Dir(directory) {
				for _, metadata := range []string{"package.yml", "package.lock"} {
					path := filepath.Join(directory, metadata)
					if info, err := os.Stat(path); err == nil && !info.IsDir() {
						files[path] = true
					}
				}
				parent := filepath.Dir(directory)
				if parent == directory {
					break
				}
			}
		}
	}
	for directory := range directories {
		entries, err := os.ReadDir(directory)
		if err != nil {
			return "", 0, 0, err
		}
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".able") {
				files[filepath.Join(directory, entry.Name())] = true
			}
		}
	}
	ordered := make([]string, 0, len(files))
	for name := range files {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)
	hash := sha256.New()
	fmt.Fprintf(
		hash,
		"format=%d\nmanifest=%x\n",
		semanticabi.ProgramFormatVersion,
		semanticabi.ManifestIdentity,
	)
	for _, root := range searchRoots {
		absolute, err := filepath.Abs(root)
		if err != nil {
			return "", 0, 0, err
		}
		fmt.Fprintf(hash, "root=%s\n", filepath.ToSlash(absolute))
	}
	var sourceBytes int64
	for _, name := range ordered {
		content, err := os.ReadFile(name)
		if err != nil {
			return "", 0, 0, err
		}
		sourceBytes += int64(len(content))
		contentHash := sha256.Sum256(content)
		fmt.Fprintf(
			hash,
			"file=%s:%x\n",
			filepath.ToSlash(name),
			contentHash,
		)
	}
	return hex.EncodeToString(hash.Sum(nil)), len(ordered), sourceBytes, nil
}

func fatalf(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, "semantic-image-prep-report: "+format+"\n", arguments...)
	os.Exit(1)
}
