# Add kogen-doctor checks command with report

Slug: doctor-checks-report
Model: not applicable — the command is a one-shot batch run (read config, run checks, write report) with no state that persists or interacts between runs
Acceptance:
- .kogen/intents/doctor-checks-report/acceptance.feature
- features/steps/doctor-checks-report__cli.js

This is step 1 of the kogen-doctor design: deterministic checks only. The model review is a later item and is out of scope. Add the command `kogen-doctor checks <dir>`, in full `kogen-doctor checks <repo-dir> [--out <file>]`. It reads `<repo-dir>/.kogen/project.yaml`, runs every entry of `commands.checks` (each a `name` and a `run` shell command) in order, and writes one Markdown report. Nothing existing is replaced or removed: `main.go` stays the entry point (today it only prints a usage line and exits 2) and gains dispatch to the new command.

Behavior:
- Each check runs as `sh -c <run>` with `<repo-dir>` as working directory, limited to 15 minutes. Every check runs even after one fails.
- The report goes to the file named by `--out`, or to standard output when `--out` is absent. It has a title naming the repository directory and the UTC start time; one section per check giving its name, its command, its exit code and its duration in seconds; for a failing check (nonzero exit, including a timeout) also the last 40 lines of its combined standard output and standard error; and ends with the single line `passed N of M`, where N is the number of checks that exited 0 and M the number of checks.
- The command only reports: it never edits, formats, commits or deletes anything in `<repo-dir>`.
- Exit code 0 when the report was written, whatever the checks returned. Exit code 2 with a one-line message on standard error when `<repo-dir>/.kogen/project.yaml` is missing or has no `commands.checks`.
- `gopkg.in/yaml.v3` may be added to parse the file. The command's code goes in new Go files next to `main.go`, with Go tests; `make check` must keep passing.
- A check passes exactly when it exits 0; a check killed by the 15-minute limit counts as failed and its output tail says it timed out.

## Decisions
- Report layout beyond the request is the builder's choice; acceptance requires only: a # title with the repo dir and a UTC timestamp, a ## heading per check with name, command, exit code, duration in seconds, failing output lines, and a last non-empty line exactly `passed N of M`. (decision: D1, round 1) (constraint: Acceptance steps find sections by `##` heading containing the check name) (assumption: Exact wording and markup of section lines is not specified by the request.) (source: request)
- Usage errors and unparseable project.yaml exit 2 with one stderr line; failure to write --out exits 1; the --out file is written once after all checks ran. (decision: D2, round 1) (assumption: The request defines only the missing-file and no-checks exit-2 cases.) (source: request)
- gopkg.in/yaml.v3 v3.0.1 is the YAML parser; acceptance runs the real binary built with go build. (decision: D3, round 1) (evidence: go.mod; main.go; Makefile; .kogen/project.yaml) (assumption: A scratch go get of yaml.v3 succeeded in this session (network available); the controls run needs the same module download.) (source: request)

## Source comparison
- Command `kogen-doctor checks <dir>` (full form `kogen-doctor checks <repo-dir> [--out <file>]`), ordered `sh -c` execution in `<repo-dir>`, 15-minute limit, run all checks after failures: addressed by the acceptance scenarios (order and continuation) and by the Go tests (limit); source: request; contract references: acceptance.feature scenarios "Every check runs and is reported", "A failure does not stop later checks".
- Report contents (title, per-check name/command/exit code/duration, last 40 lines for failing checks, `passed N of M`): addressed by scenario "Every check runs and is reported" except the 40-line tail limit, which the Go tests cover; source: request.
- Report only: addressed by scenario "Report only"; source: request.
- Exit codes 0 and 2: addressed by scenarios "Every check runs and is reported" and "Missing config"; the no-`commands.checks` case is covered by a Go test; source: request.
- Model review (design step 2) and the not-yet-existing kogen-canon: omitted by request.

## Tests
- Every check is run, reported with name, command, exit code, duration, failing output and `passed N of M`; exit 0 whatever the checks returned: scenario "Every check runs and is reported" through the built binary (scenario)
- A failing check does not stop later checks: scenario "A failure does not stop later checks" (scenario)
- The command leaves the repository untouched: scenario "Report only" (scenario)
- Missing project.yaml gives exit 2 and a one-line stderr message: scenario "Missing config" (scenario)
- A failing check's report shows only the last 40 lines of its combined output: Go test of the report renderer with more than 40 output lines (unit)
- A project.yaml without `commands.checks` gives exit 2 with a one-line message: Go test of the command's run function (integration)
- none: the operation runs each declared check once and issues no queries or external calls per record, so work does not scale in a data-store sense; the number of checks is the configured list length
- The repository's existing configured checks (format, compile, vet, go-test) continue to pass: `make check` (existing)

## Feasibility
- none
