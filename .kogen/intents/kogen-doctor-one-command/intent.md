# Run everything in one kogen-doctor command

Slug: kogen-doctor-one-command
Model: not applicable — the command is a one-shot run over a repository with no state that persists or interacts between runs
Acceptance:
- .kogen/intents/kogen-doctor-one-command/acceptance.feature
- features/steps/kogen-doctor-one-command__cli.js

One run of the doctor does everything, with no subcommands; "weekly" is the Factory's schedule, not the tool's. Today the binary has a `checks` subcommand (`kogen-doctor checks <repo-dir> [--out <file>]`) and the README calls the tool a weekly check-up.

After this change `kogen-doctor <repo-dir> [--out <file>]` runs exactly what `kogen-doctor checks <repo-dir>` ran before and writes the same report (to standard output, or to the file given with `--out`). Acceptance outcomes: `kogen-doctor <fixture-repo>` prints the report that `kogen-doctor checks <fixture-repo>` printed before; `kogen-doctor checks <fixture-repo>` exits 2 with the usage line, since `checks` is not a directory. The `checks` subcommand is removed completely: no alias or fallback keeps the old form. The README describes the tool as a check-up of a repository, without the word "weekly", and shows the new usage. Usage errors print exactly `usage: kogen-doctor <repo-dir> [--out <file>]` on standard error and exit 2.

The retired route is the `checks` argument handled in `run` in `checks.go`; the existing Go tests in `checks_test.go` that call `run` with `"checks"` (`TestConfigErrors`, `TestUsage`, `TestOutputWrittenAfterAllChecks`, `TestOutputWriteFailure`) are updated to the new argument form, and `TestUsage` covers the removed subcommand as a usage error. The step files of earlier Intents under `features/steps/` are historical records of the old command and are not changed by this Intent.

## Decisions
- The accepted argument forms are exactly `<repo-dir>` and `<repo-dir> --out <file>`; every other argument list (none, `checks <repo-dir>`, a missing `--out` value, an unknown flag, extra arguments) prints the usage line and exits 2; the checks subcommand is removed with no alias. (constraint: usage line exactly `usage: kogen-doctor <repo-dir> [--out <file>]` on stderr) (constraint: no stdout on usage error) (evidence: checks.go; checks_test.go) (source: request)
- Behavior after argument parsing is unchanged: config errors exit 2 with one stderr line naming project.yaml, every check runs, the report format is unchanged, and `--out` write failure exits 1. (evidence: checks.go; checks_test.go) (source: request)
- The usage line is exactly `usage: kogen-doctor <repo-dir> [--out <file>]`, printed to standard error followed by a newline, with nothing on standard output. (evidence: checks.go) (source: request)
- The README names the tool a check-up of a repository, contains no occurrence of "weekly" (any letter case) and none of "kogen-doctor checks", and shows the usage `kogen-doctor <repo-dir> [--out <file>]`. (evidence: README.md) (source: request)
- Acceptance compares the report structurally (title naming the repository and a UTC time, one section per check with exit code and output, last line `passed N of M`), not byte for byte, because the report contains a start time and durations. (evidence: checks.go; features/steps/doctor-checks-report__cli.js) (assumption: the request says "the same report"; timestamps and durations necessarily differ between runs.) (source: request)
- The "Existing checks" scenario runs the built `kogen-doctor` on this repository itself, which runs the four checks of `.kogen/project.yaml` (format, compile, vet, go-test) and expects `passed 4 of 4`. (evidence: .kogen/project.yaml) (source: request)
- Accepted argument forms are exactly <repo-dir> and <repo-dir> --out <file>; any other argument list (including `checks <repo-dir>`) prints the usage line and exits 2; the checks subcommand is removed with no alias. (decision: D1, round 1) (constraint: usage line exactly `usage: kogen-doctor <repo-dir> [--out <file>]` on stderr) (constraint: no stdout on usage error) (evidence: checks.go; checks_test.go) (assumption: A scratch copy with the correct patches passed go test; the cucumber acceptance was not run by this session.) (source: request)
- Acceptance compares the report structurally, not byte for byte. (decision: D2, round 1) (evidence: checks.go; features/steps/doctor-checks-report__cli.js) (assumption: Assumes 'same report' means same structure and content, not identical bytes.) (source: request)

## Source comparison
- 1. One command (`kogen-doctor <fixture-repo>` prints the report that `kogen-doctor checks <fixture-repo>` printed before; `kogen-doctor <repo-dir> [--out <file>]` writes the same report): addressed by scenario "One command" (all checks run despite a failing one, report structure) and by the updated Go tests for `--out`; source: request.
- 2. No subcommand (`kogen-doctor checks <fixture-repo>` exits 2 with the usage line, since `checks` is not a directory): addressed by scenario "No subcommand"; source: request.
- 2. README without "weekly" and without "kogen-doctor checks", shows new usage: addressed by scenario "README"; source: request.
- 3. Usage errors print `usage: kogen-doctor <repo-dir> [--out <file>]` and exit 2: addressed by scenario "No subcommand" and `TestUsage`; source: request.
- 4. Checks in `.kogen/project.yaml` pass: addressed by scenario "Existing checks"; source: request.
- Step files of earlier Intents that still run `checks`: left untouched as historical records; not part of this request.

## Tests
- `kogen-doctor <repo-dir>` prints the report of every declared check, continuing after a failure: scenario "One command" (scenario)
- `kogen-doctor checks <repo-dir>` exits 2 with the usage line, prints nothing on stdout and runs no check: scenario "No subcommand" (scenario)
- Argument forms and usage errors, `--out` and config errors under the new form: update `TestUsage`, `TestConfigErrors`, `TestOutputWrittenAfterAllChecks`, `TestOutputWriteFailure` in checks_test.go (unit)
- README describes a check-up, no "weekly", no "kogen-doctor checks", shows the new usage: scenario "README" (scenario)
- The checks of .kogen/project.yaml pass: scenario "Existing checks" (existing)

## Feasibility
- none
