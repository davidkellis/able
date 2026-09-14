package main

import (
	"fmt"
	"os"
)

const (
	defaultLevels int32 = 11
	profileLevels int32 = 8
	laneCount     int64 = 4
)

func calculate(levels int32) (string, *control) {
	algebras := [4]foldAlgebra{
		&additiveFold{scale: 3, salt: 11},
		&multiplicativeFold{scale: 5, salt: 17},
		&additiveFold{scale: 7, salt: 23},
		&multiplicativeFold{scale: 11, salt: 29},
	}
	weights := [4]weightFunc{
		makeWeight(11, 3, 5),
		makeWeight(17, 5, 7),
		makeWeight(23, 7, 11),
		makeWeight(29, 11, 13),
	}
	pruners := [4]pruneFunc{
		makePruner(7, 3),
		makePruner(11, 5),
		makePruner(13, 7),
		makePruner(17, 11),
	}
	var handles [4]*future[*foldReport]
	for lane := int64(0); lane < laneCount; lane++ {
		laneIndex := lane
		handles[lane] = spawn(func() (*foldReport, *control) {
			return foldTree(
				laneIndex,
				levels,
				algebras[laneIndex],
				weights[laneIndex],
				pruners[laneIndex],
			)
		})
	}
	futureFlush()

	var reports [4]*foldReport
	for lane := int64(0); lane < laneCount; lane++ {
		report, failure := handles[lane].value()
		if failure != nil {
			return "", failure
		}
		reports[lane] = report
	}

	nodes, failure := sumReportField(reports, func(report *foldReport) int64 {
		return report.nodes
	})
	if failure != nil {
		return "", failure
	}
	kept, failure := sumReportField(reports, func(report *foldReport) int64 {
		return report.kept
	})
	if failure != nil {
		return "", failure
	}
	pruned, failure := sumReportField(reports, func(report *foldReport) int64 {
		return report.pruned
	})
	if failure != nil {
		return "", failure
	}
	total, failure := sumReportField(reports, func(report *foldReport) int64 {
		return report.total
	})
	if failure != nil {
		return "", failure
	}
	total, failure = checkedRemI64(total, modulus)
	if failure != nil {
		return "", failure
	}

	var checksum int64
	checksumScales := [4]int64{3, 5, 7, 11}
	for index, report := range reports {
		term, termFailure := checkedMulI64(report.checksum, checksumScales[index])
		if termFailure != nil {
			return "", termFailure
		}
		checksum, failure = checkedAddI64(checksum, term)
		if failure != nil {
			return "", failure
		}
	}
	checksum, failure = checkedRemI64(checksum, modulus)
	if failure != nil {
		return "", failure
	}
	expectedI32, failure := nodeCount(levels)
	if failure != nil {
		return "", failure
	}
	expected, failure := checkedMulI64(int64(expectedI32), laneCount)
	if failure != nil {
		return "", failure
	}

	return fmt.Sprintf(
		"%d:%d:%d:%d:%d,%d,%d,%d:%d,%d,%d,%d:%d,%d,%d,%d:%d,%d,%d,%d:%d:%d",
		expected, nodes, kept, pruned,
		reports[0].root, reports[1].root, reports[2].root, reports[3].root,
		reports[0].total, reports[1].total, reports[2].total, reports[3].total,
		reports[0].checksum, reports[1].checksum,
		reports[2].checksum, reports[3].checksum,
		reports[0].maxDepth, reports[1].maxDepth,
		reports[2].maxDepth, reports[3].maxDepth,
		total, checksum,
	), nil
}

func sumReportField(
	reports [4]*foldReport,
	field func(*foldReport) int64,
) (int64, *control) {
	var result int64
	for _, report := range reports {
		var failure *control
		result, failure = checkedAddI64(result, field(report))
		if failure != nil {
			return 0, failure
		}
	}
	return result, nil
}

func main() {
	stopProfile, err := startSemanticProfileFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	levels := defaultLevels
	if len(os.Args) > 1 && os.Args[1] == "--profile" {
		levels = profileLevels
	}
	output, failure := calculate(levels)
	if failure != nil {
		fmt.Fprintln(os.Stderr, failure.message)
		os.Exit(1)
	}
	fmt.Println(output)
	if err := stopProfile(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
