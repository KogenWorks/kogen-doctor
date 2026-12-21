# Flag low CPU utilisation in doctor check reports

Slug: doctor-flags-low-cpu-utilisation
Model: not applicable — each check is a one-shot process run whose CPU time and utilisation are computed and rendered once with no persistent or interacting state
Acceptance:
- .kogen/intents/doctor-flags-low-cpu-utilisation/acceptance.feature
- features/steps/doctor-flags-low-cpu-utilisation__cli.js

Record each check command's CPU time and the host machine's core count in `runCheck` (`checks.go`), and report CPU utilisation and a low-utilisation waiting flag in `renderReport` (`checks.go`).

In `runCheck`, store the command's CPU time (user plus system time of the command and the descendants it waited for, taken from `cmd.ProcessState` after it exits) and `runtime.NumCPU()` in new fields of `checkResult`. Utilisation is CPU time divided by `(wall time * cores)`.

In `renderReport`, whenever a check has CPU time above zero (with positive wall time and cores), print a utilisation line right after the `Duration` line in that check's section, whether the check passed or failed, in this fixed shape:

`Utilisation: <percent>% (<cpu> CPU seconds in <wall> seconds on <cores> cores)`

Round `<percent>` to a whole number, and format `<cpu>` and `<wall>` with one decimal place. When utilisation is under 25% and wall time is at least 10 seconds, print this exact line right after the utilisation line:

`Waiting: low utilisation, so the command mostly waited instead of computing. Look for: a process-global resource that forces a serial chain; a small fixed pool of helpers or connections in front of many concurrent cases; a pool smaller than the concurrency limit; fixed sleeps or polled locks (measure wait against hold before replacing them).`

Both thresholds (25% and 10 seconds) are fixed constants in code with no setting, flag, or environment variable. Low utilisation never fails a run and never changes exit codes or the closing `passed N of M` line. A check whose CPU time is zero (not measurable) gets neither line. Neither line shape matches `Word: digits` alone, keeping existing report parsers unaffected. Add one sentence to `README.md` stating that the report shows utilisation per check and flags low utilisation. Keep report order, exit codes, the `Duration` line, the closing `passed N of M` line, and every other section unchanged.

## Decisions
- runCheck records process CPU time (UserTime plus SystemTime from cmd.ProcessState) and machine core count (runtime.NumCPU()) on checkResult (decision: D1, round 1) (constraint: no setting, flag or environment variable for utilisation thresholds) (evidence: checks.go; checks_test.go) (source: request)
- renderReport prints the Utilisation line right after the Duration line whenever CPU time is above zero for both passing and failing checks, and prints the exact Waiting line right after it when utilisation is under 25% and wall time is at least 10 seconds (decision: D2, round 1) (constraint: percent is rounded to a whole number and CPU and wall seconds have one decimal place) (constraint: zero CPU time prints neither line) (constraint: low utilisation never fails a run or changes exit codes or the passed N of M line) (constraint: line shapes do not match Word: digits alone) (evidence: checks.go; canon.go; .kogen/intents/doctor-checks-report/acceptance.feature; features/steps/doctor-checks-report__cli.js) (source: request)
- README.md gets one sentence stating that the report shows utilisation per check and flags low utilisation (decision: D3, round 1) (evidence: README.md) (source: request)
- Acceptance exercises the built kogen-doctor binary on scratch repositories without model calls, while unit and integration boundary cases live in TestReportUtilisation and TestRunCheckCPU in checks_test.go (decision: D4, round 1) (evidence: checks.go; checks_test.go; canon.go; review.go; model_review.go; .kogen/project.yaml) (source: request)

## Source comparison
- Recording CPU time (user plus system from process state) and `runtime.NumCPU()` in `runCheck` on `checkResult`: addressed in `intent.md`, `TestRunCheckCPU`, and scenarios "Short sleeping check shows utilisation without a waiting flag" and "CPU-bound shell loop reports measurable utilisation"; source: request.
- Printing the `Utilisation:` line right after `Duration:` for passing and failing checks with CPU time above zero, and printing the exact `Waiting:` line when utilisation is under 25% and wall time is at least 10 s (with fixed thresholds, zero CPU omitted, and no impact on exit codes or `passed N of M`): addressed in `intent.md`, `TestReportUtilisation`, and the four scenarios in `acceptance.feature`; source: request.
- Adding one sentence to `README.md` describing per-check utilisation and low-utilisation flagging: addressed in `intent.md`; source: request.
- Preserving report order, exit codes, the `Duration` line, the closing `passed N of M` line, other sections, and `Word: digits` parser compatibility, with no earlier scenarios broken (including `doctor-checks-report`): preserved and verified by existing Go tests and the new scenarios; source: request.
- Owner decisions (standalone and in kogen, modules before library, no AGENTS.md/GEMINI.md, review model in lineup): unaffected; source: request.

## Tests
- `renderReport` formats the utilisation line right after `Duration` and prints the exact waiting line when utilisation is under 25% and wall time is at least 10 seconds, covering below/above 25% utilisation, below/at/above 10 seconds wall time, zero CPU time, and a failing check with exit code 3: `TestReportUtilisation` in `checks_test.go` via `go test -run TestReportUtilisation .` (unit)
- `runCheck` captures CPU time under 0.5 seconds and host core count equal to `runtime.NumCPU()` for `sleep 1`, and positive CPU time for a shell loop counting to 200000: `TestRunCheckCPU` in `checks_test.go` via `go test -run TestRunCheckCPU .` (integration)
- Built `kogen-doctor` prints the utilisation line without a waiting line for a short sleeping check (`sleep 1`), prints the utilisation line for a failing check (exit code 3), prints both the utilisation and exact waiting lines without failing the run for a 10-second sleeping check (`sleep 10`), and reports positive CPU seconds for a CPU-bound shell loop: the four scenarios in `.kogen/intents/doctor-flags-low-cpu-utilisation/acceptance.feature` (scenario)
- Existing report formatting, exit codes, check runner behavior, and configured checks remain unchanged: existing tests in `checks_test.go` and `make check` (existing)
- none: each check runs once and its utilisation is a single arithmetic calculation per check with no per-record queries or external calls, so work cannot grow with a record count

## Feasibility
- none
