package testcli

const (
	ReporterDoc      ReporterFormat = "doc"
	ReporterProgress ReporterFormat = "progress"
)

type Filters struct {
	IncludePaths []string
	ExcludePaths []string
	IncludeNames []string
	ExcludeNames []string
	IncludeTags  []string
	ExcludeTags  []string
}

type RunOptions struct {
	FailFast    bool
	Repeat      int
	Parallelism int
	ShuffleSeed *int64
}

type Config struct {
	Targets        []string
	Options        []string // the arguments without the targets
	Filters        Filters
	Run            RunOptions
	ReporterFormat ReporterFormat
	ListOnly       bool
	DryRun         bool
	Compiled       bool
	AllowEmpty     bool // a run without tests succeeds
}
