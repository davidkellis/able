package graal

import (
	"able/interpreter-go/pkg/testcli"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed test_runner.able.txt
var testRunnerSource string

//go:embed test_reporters.able.txt
var testReportersSource string

func testCommandSource(config testcli.Config) string {
	array := func(values []string) string {
		items := make([]string, len(values))
		for i, v := range values {
			items[i] = testCommandString(v)
		}
		return "[" + strings.Join(items, ",") + "]"
	}
	f := config.Filters
	request := fmt.Sprintf("DiscoveryRequest{include_paths:%s,exclude_paths:%s,include_names:%s,exclude_names:%s,include_tags:%s,exclude_tags:%s,list_only:%t}", array(f.IncludePaths), array(f.ExcludePaths), array(f.IncludeNames), array(f.ExcludeNames), array(f.IncludeTags), array(f.ExcludeTags), config.ListOnly)
	seed := "nil"
	if config.Run.ShuffleSeed != nil {
		seed = strconv.FormatInt(*config.Run.ShuffleSeed, 10) + "_i64"
	}
	options := fmt.Sprintf("RunOptions{shuffle_seed:%s,fail_fast:%t,parallelism:%d,repeat:%d}", seed, config.Run.FailFast, config.Run.Parallelism, config.Run.Repeat)
	return strings.NewReplacer("__REQUEST__", request, "__OPTIONS__", options, "__FORMAT__", testCommandString(string(config.ReporterFormat)), "__SELECTIVE__", strconv.FormatBool(config.Filters.Selective()), "__EMPTY_SELECTION__", testCommandString(testcli.EmptySelectionMessage), "__EMPTY_STATUS__", strconv.Itoa(testcli.ExitEmptySelection), "__LIST_ONLY__", strconv.FormatBool(config.ListOnly)).Replace(testRunnerSource + testReportersSource)
}

func testCommandString(value string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, c := range value {
		switch c {
		case '\\':
			out.WriteString(`\\`)
		case '"':
			out.WriteString(`\"`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if c < 32 {
				fmt.Fprintf(&out, `\u{%x}`, c)
			} else {
				out.WriteRune(c)
			}
		}
	}
	out.WriteByte('"')
	return out.String()
}
