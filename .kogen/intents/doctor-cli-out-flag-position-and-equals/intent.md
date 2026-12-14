# Accept both forms of the doctor output flag

Slug: doctor-cli-out-flag-position-and-equals
Model: not applicable — one CLI invocation parses arguments and writes a report without a stateful protocol
Acceptance:
- .kogen/intents/doctor-cli-out-flag-position-and-equals/acceptance.feature
- features/steps/doctor-cli-out-flag-position-and-equals__cli.js

Allow one `--out <file>` or `--out=<file>` anywhere after the required `<repo-dir>`. All remaining positional arguments still select paths for both model reviews; with none, both reviews use the whole repository. Checks, canon commands and the module-path report remain repository-wide (evidence: README.md; checks.go). A valid output option sends the report to the named file instead of stdout. Keep stdout reporting when the option is absent and preserve existing report, path validation and write-error behavior (evidence: checks.go; checks_test.go). Clarify the two spellings and placement in README.md; keep the existing stderr usage line. No comments, no fallbacks, no options, nothing beyond the outcomes above.

Run the affected Go tests, the configured acceptance, and `make check` (evidence: .kogen/project.yaml; Makefile; scripts/check-commands.txt).

## Decisions
- Replace the terminal-only placement restriction in `run`. The repository directory remains first, and the separated value belongs to the output option, not the review scope. An option token cannot stand in for a missing separated value (evidence: checks.go) (source: request)
- Missing values in either spelling, duplicates in any combination of spellings, and unknown dash-prefixed flags are usage errors before review or report writing. Print exactly `usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]` followed by a newline to stderr, nothing to stdout, and exit 2 (evidence: checks.go; checks_test.go) (source: request)
- [all components] Every model call goes through kogen-executor: Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key (source: request)
- [all repositories] Reusable modules come before extracting a library (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files (source: request)
- [kogen-doctor] Doctor runs standalone and as part of kogen: Doctor runs standalone, without the `kogen` command, and also as part of it (source: request)

## Source comparison
- Addressed: the two reported failures on main `94c8084` (`go test . -run TestReproDoctorOut -v` in the request) map to “Put the separated output option before the selected file” and “Use equals without selected files” at the built CLI. “Use equals with a selected file” covers the other requested equals form. Each proves the destination and checks scope through the report.
- Addressed: the request's missing values, duplicates and unknown flags map to the rejection scenarios with the supplied exit code and exact usage line. The Go regression coverage requested in item 4 is listed in Tests.
- Superseded: the terminal-only parser and the `TestUsage` case that rejects a positional path after a valid separated option; the terminal spelling itself remains supported (evidence: checks.go; checks_test.go).
- Addressed: the four supplied owner decisions and the request's scope exclusions are carried above. External model calls, the integration with `kogen`, scan behavior and configured checks are outside the change; the acceptance fixture exercises the standalone entry point without model credentials or network calls (evidence: main.go; model_review.go; .kogen/project.yaml).

## Tests
- Separated `--out` can precede a positional path and still write a scoped report: add a `TestOutputFlagForms` case through `run(args []string, stdout, stderr io.Writer) int` in `checks_test.go` and exercise “Put the separated output option before the selected file” at the CLI (regression)
- Equals `--out` writes a report with or without positional paths: cover both scopes in `TestOutputFlagForms` and the two equals CLI scenarios (regression)
- Missing values return 2 with the literal stderr usage line: extend `TestUsage` in `checks_test.go` and exercise the two missing-value CLI scenarios (regression)
- Duplicate options return the same usage error: replace the obsolete post-option-path expectation in `TestUsage` with duplicate coverage and exercise the CLI duplicate cases (regression)
- Unknown flags still return the usage error: keep the unknown-flag coverage in `TestUsage` and exercise “Reject an unknown flag” at the CLI (existing)
- Terminal separated output, output write errors, and whole-repository checks despite model review scope remain as before: keep `TestOutputWrittenAfterAllChecks`, `TestOutputWriteFailure` and `TestScopedRunKeepsWholeRepositoryChecks` (existing)

## Feasibility
- Acceptance uses the configured Node/Cucumber runner, Go 1.27.2 and `/bin/sh`. The fixture has a passing local check, a README, `a.go` and an out-of-scope feature. Its local canon stub exits 0 without output for rules and checks, and its deliberately malformed fixture lineup makes any attempted feature review fail before an executor starts. This lets the Room principles section distinguish the selected source file from whole-repository review without involving a model (evidence: go.mod; .kogen/project.yaml; checks.go; review.go; model_review.go; canon.go).
- Tool probe confirmed Go 1.27.2 and Node 24.21.0 with the configured Cucumber path (exit 0). The observer controls below use existing terminal flag placement to reach the final report assertions on the unchanged tree: selected source passes; the unscoped report reaches the scope assertion and is rejected (exit 1). The implementation-control generation probes emitted the patch maps without changing the checkout (both exit 0).
- evidence: {"id":"written-report-scope","kind":"observer","inputs":["checks.go","review.go","model_review.go","canon.go"],"observers":["features/steps/doctor-cli-out-flag-position-and-equals__cli.js"],"checks":[{"name":"good","command":"node features/steps/doctor-cli-out-flag-position-and-equals__cli.js selected","exit":0,"output":""},{"name":"bad","command":"node features/steps/doctor-cli-out-flag-position-and-equals__cli.js unscoped","exit":1,"output":"Room principles review did not contain: Not run: no Gherkin feature files.\n"}]}
