package testcli

// Usage is the text of `able test --help`.
const Usage = `Usage: able test [options] [file or directory ...]

Runs the tests of the .test.able and .spec.able files in the given places
(default: the current directory).

Selection (a repeated --path or --name selects tests that match any of them;
a repeated --tag, tests with all of them):
  --path PATH, --exclude-path PATH   by test file or directory
  --name TEXT, --exclude-name TEXT   by a part of the full test name
  --tag TAG, --exclude-tag TAG       by tag
  --list                             list the selected tests instead of running them

Run:
  --fail-fast        stop after the first failure
  --repeat N         run everything N times
  --parallel N       run up to N tests at once
  --shuffle [SEED]   run in random order
  --format FORMAT    doc (default), progress, tap or json
  --locked           fail when package.lock does not fit package.yml, instead of
                     resolving the dependencies again
  --allow-empty      succeed when there is no test to run

Exit status: 0 all passed, 1 a test failed, 2 the tests could not be loaded or
run, 3 there was no test to run.
`
