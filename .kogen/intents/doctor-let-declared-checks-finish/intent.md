# Let declared checks finish

Slug: doctor-let-declared-checks-finish
Model: not applicable — a check is a one-shot process run to its exit; the change removes a time limit and adds no state
Acceptance:
- .kogen/intents/doctor-let-declared-checks-finish/acceptance.feature
- features/steps/doctor-let-declared-checks-finish__runner.js

Each check declared in a repository's `.kogen/project.yaml` runs to its own exit. Elapsed time alone never terminates a local check and never fabricates a failed result. The fifteen-minute limit (`checkLimit` and the timeout handling in `runCheck` in `checks.go`) is removed completely, with no replacement limit, setting, flag or environment variable. Output, duration, the real exit status, later checks, the `passed N of M` count and the current failure reporting stay as they are. A caller that cancels the context it passes to `runCheck` still stops the check and kills its whole process group. The change concerns local repository checks only; model review and provider behavior are unchanged. Old Intent and acceptance artifacts stay intact.

Interface: `runCheck(ctx context.Context, repo string, c check) checkResult` replaces `runCheck(repo, c, limit)`; `run` passes `context.Background()`. In `checks_test.go`, `TestRunCheck` keeps its real-command-failure assertions (exit 3 with combined output), the `true` assertion and the report assertions; only its timeout expectation (the `sleep 30` run with a 100 ms limit expecting `timed out`) is replaced by regression coverage of a slow finite success, a slow finite nonzero command (exit 7) whose final output reaches the runner result and the report, and an interruption through a cancelled context that stops the check and its process group (a `sleep 30` check cancelled after a short delay returns within seconds without its final output).

## Decisions
- Cancelling the context passed to `runCheck` is the only way to stop a check short and it kills the whole process group; `run` passes `context.Background()`, so elapsed time alone never ends a check. (constraint: no limit parameter, setting, flag or environment variable replaces checkLimit) (evidence: checks.go; checks_test.go) (assumption: the context parameter is the Shaper's interface choice for "unless the caller interrupts it") (source: request)
- Acceptance shows the absent cutoff with 2-second finite commands (success and exit 7) through the built binary plus a source check that checks.go holds no deadline construct, rather than a fifteen-minute sleep; interruption cleanup is observed through the existing `TestRunCheck`. (evidence: checks.go; checks_test.go; features/steps/doctor-retain-duplicate-code-findings__cli.js) (assumption: the source check lists known cutoff constructs and cannot name every possible one) (source: request)
- Every new Cucumber step and hook its own {timeout: -1}, no subprocess deadlines and no shared default changes; the acceptance step file defines no hook. (evidence: features/steps/doctor-retain-duplicate-code-findings__cli.js) (source: request)
- runCheck takes the caller's context.Context as its first parameter, runCheck(ctx context.Context, repo string, c check) checkResult, and no time limit; run passes context.Background(). Cancelling the context is the only way to stop a check short and still kills the check's whole process group. (decision: D1, round 1) (constraint: checkLimit and the timeout block are removed completely) (constraint: no replacement setting, flag or environment variable) (evidence: checks.go; checks_test.go) (assumption: The new first parameter is a Shaper choice for the interface; the request only requires interruption cleanup to be preserved.) (source: request)
- Acceptance proves the missing cutoff through slow finite commands run through the built binary (2 seconds, success and exit 7) plus a source check that checks.go has no deadline machinery, instead of a fifteen-minute sleep. (decision: D2, round 1) (evidence: checks.go; features/steps/doctor-retain-duplicate-code-findings__cli.js) (assumption: The source check lists known cutoff constructs and cannot name every possible one.) (source: request)
- Acceptance proves the missing cutoff through slow finite commands run through the built binary (2 seconds, success and exit 7) plus a source check that checks.go has no deadline machinery, instead of a fifteen-minute sleep. Interruption cleanup is observed through the existing TestRunCheck, which the Build extends with a cancelled-context assertion. (decision: D3, round 1) (evidence: checks.go; checks_test.go; features/steps/doctor-retain-duplicate-code-findings__cli.js) (assumption: The source check lists known cutoff constructs and cannot name every possible one.) (source: request)
- Every new Cucumber step and hook gets its own {timeout: -1}, no subprocess has a deadline and the shared default timeout is not changed. The acceptance step file defines no hook. (decision: D4, round 1) (evidence: features/steps/doctor-retain-duplicate-code-findings__cli.js) (assumption: none) (source: request)

## Source comparison
- Let each declared check run to its own exit unless the caller interrupts it; preserve output, duration, exit status, later checks, report counts and failure reporting: scenario "A slow finite success and a slow finite nonzero command both finish", scenario "The production check runner has no elapsed-time cutoff"; source: request.
- Preserve process cleanup on explicit interruption: the cancelled-context assertion in `TestRunCheck`, run by scenario "The runner regression covers completion, genuine exit results and interruption instead of a timeout"; source: request.
- Room dec-kogen-no-hard-limits-20261211 r1 supersedes the old fifteen-minute rule for local checks; replace only the timeout expectation in `TestRunCheck`, keep command-failure and report assertions, leave old Intent artifacts intact: the same regression scenario; source: request.
- Slow finite success and nonzero command that both finish with final output available, deterministic, offline, no fifteen-minute sleep, every new step and hook with its own `{timeout: -1}`, no subprocess deadlines: first scenario and the step file; source: request.
- Doctor standalone and in kogen, modules before library, no AGENTS.md or GEMINI.md: not affected by this change; source: request.
- Model review and provider behavior: omitted by request.

## Tests
- Slow finite success and slow finite nonzero command both finish with real exit status, duration, output, later checks and report counts: scenario "A slow finite success and a slow finite nonzero command both finish" through the built binary (scenario)
- No elapsed cutoff exists in the production check runner: scenario "The production check runner has no elapsed-time cutoff" (scenario)
- The timeout expectation is replaced by completion, genuine exit and report assertions: `TestRunCheck` in `checks_test.go`, run by the regression scenario (regression)
- Explicit interruption by the caller kills the check's process group: the cancelled-context assertion in `TestRunCheck` (regression)
- Real command failure and report assertions remain: the unchanged assertions of `TestRunCheck` and `TestReportTail` (existing)
- none: the operation runs each declared check once and makes no per-record queries or external calls, so its work cannot grow with a record count

## Feasibility
- none
