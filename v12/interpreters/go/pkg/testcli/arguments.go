package testcli

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func ParseArguments(args []string) (Config, error) {
	filters := Filters{
		IncludePaths: []string{},
		ExcludePaths: []string{},
		IncludeNames: []string{},
		ExcludeNames: []string{},
		IncludeTags:  []string{},
		ExcludeTags:  []string{},
	}
	run := RunOptions{
		FailFast:    false,
		Repeat:      1,
		Parallelism: 1,
	}
	format := ReporterDoc
	listOnly := false
	dryRun := false
	compiled := false
	allowEmpty := false
	var shuffleSeed *int64
	var targets, options []string

	for i := 0; i < len(args); i++ {
		arg, start := args[i], i
		target := false
		switch arg {
		case "--list":
			listOnly = true
		case "--dry-run":
			dryRun = true
			listOnly = true
		case "--compiled":
			compiled = true
		case "--allow-empty":
			allowEmpty = true
		case "--path":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			filters.IncludePaths = append(filters.IncludePaths, val)
		case "--exclude-path":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			filters.ExcludePaths = append(filters.ExcludePaths, val)
		case "--name":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			filters.IncludeNames = append(filters.IncludeNames, val)
		case "--exclude-name":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			filters.ExcludeNames = append(filters.ExcludeNames, val)
		case "--tag":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			filters.IncludeTags = append(filters.IncludeTags, val)
		case "--exclude-tag":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			filters.ExcludeTags = append(filters.ExcludeTags, val)
		case "--format":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			parsed, err := parseReporterFormat(val)
			if err != nil {
				return Config{}, err
			}
			format = parsed
		case "--fail-fast":
			run.FailFast = true
		case "--repeat":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			count, err := parsePositiveInt(val, arg, 1)
			if err != nil {
				return Config{}, err
			}
			run.Repeat = count
		case "--parallel":
			val, err := expectFlagValue(arg, nextArg(args, &i))
			if err != nil {
				return Config{}, err
			}
			count, err := parsePositiveInt(val, arg, 1)
			if err != nil {
				return Config{}, err
			}
			run.Parallelism = count
		case "--shuffle":
			next := peekArg(args, i+1)
			if next != "" && !strings.HasPrefix(next, "-") {
				seed, err := parsePositiveInt(next, arg, 0)
				if err != nil {
					return Config{}, err
				}
				seedVal := int64(seed)
				shuffleSeed = &seedVal
				i++
			} else {
				seed := generateShuffleSeed()
				shuffleSeed = &seed
			}
		default:
			if strings.HasPrefix(arg, "-") {
				return Config{}, fmt.Errorf("unknown able test flag '%s'", arg)
			}
			targets, target = append(targets, arg), true
		}
		if !target {
			options = append(options, args[start:i+1]...)
		}
	}

	run.ShuffleSeed = shuffleSeed

	return Config{
		Targets:        targets,
		Options:        options,
		Filters:        filters,
		Run:            run,
		ReporterFormat: format,
		ListOnly:       listOnly,
		DryRun:         dryRun,
		Compiled:       compiled,
		AllowEmpty:     allowEmpty,
	}, nil
}

func nextArg(args []string, index *int) string {
	*index = *index + 1
	if *index >= len(args) {
		return ""
	}
	return args[*index]
}

func peekArg(args []string, index int) string {
	if index < 0 || index >= len(args) {
		return ""
	}
	return args[index]
}

func expectFlagValue(flag string, value string) (string, error) {
	if value == "" || strings.HasPrefix(value, "-") {
		return "", fmt.Errorf("%s expects a value", flag)
	}
	return value, nil
}

func parseReporterFormat(value string) (ReporterFormat, error) {
	switch value {
	case "doc":
		return ReporterDoc, nil
	case "progress":
		return ReporterProgress, nil
	case "tap":
		return ReporterTap, nil
	case "json":
		return ReporterJSON, nil
	default:
		return "", fmt.Errorf("unknown --format value '%s' (expected doc, progress, tap, or json)", value)
	}
}

func parsePositiveInt(value string, flag string, min int) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < min {
		return 0, fmt.Errorf("%s expects an integer >= %d", flag, min)
	}
	return parsed, nil
}

func generateShuffleSeed() int64 {
	now := time.Now().UnixMilli()
	str := fmt.Sprintf("%d", now)
	if len(str) > 9 {
		str = str[len(str)-9:]
	}
	parsed, _ := strconv.ParseInt(str, 10, 64)
	return parsed
}
