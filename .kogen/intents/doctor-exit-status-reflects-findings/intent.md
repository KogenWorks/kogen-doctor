# Make Doctor's exit status reflect findings

Slug: doctor-exit-status-reflects-findings
Model: not applicable — the status is computed once per run from the finished results
Acceptance:
- .kogen/intents/doctor-exit-status-reflects-findings/acceptance.feature
- features/steps/doctor-exit-status-reflects-findings__cli.js

Doctor can find a broken repository and still end with exit status 0. After this change a script or a CI job can use the status:

- 0: every check passed, kogen-canon reported nothing, and nothing that was supposed to run failed to run.
- 1: at least one check failed, or `kogen-canon check` reported at least one finding, or old module paths were found, or a review was attempted and failed, or kogen-canon could not be run or ended with a failure.
- 2: Doctor could not start (wrong arguments, unreadable configuration), as today.

What a model reports does not change the status. A repository for which kogen-canon has no rules is not a failure: the Canon review section reads `Code review not run: there are no rules for this repository.` and no longer says that the review failed.

All checks still run and the full report is still written, to standard output or to the `--out` file, before Doctor ends with 1. When the status is 1, the line directly above the `passed N of M` line has this form, with only the causes that apply, in this order:

`Exit status 1: failed checks (2), kogen-canon findings (3), failed kogen-canon commands (1), failed reviews (2), review role problems (1), old module paths (1)`

With status 0 there is no such line. The `passed N of M` line keeps its form (for example `passed 0 of 1`), and the Go module paths section stays where it is, after that line. README.md gets a list with one line per status.

The separate conditions that lead to 1 today (a failed model request, a wrong review role, old module paths) are replaced by this one list of causes, and the fields that only served them are removed. An interrupted run and a report that cannot be written end as they do today. No option, flag or setting is added.

Earlier Intents hold expectations that this change makes false. Their replaced feature and step files are part of this package; Build does not edit them.

## Decisions
- Exit 0 means every check passed, kogen-canon reported nothing, and nothing that was supposed to run failed to run (evidence: checks.go) (source: request)
- Exit 1 means at least one check failed, or kogen-canon reported at least one finding, or old module paths were found, or a review was attempted and failed, or kogen-canon could not be run or ended with a failure (evidence: checks.go; canon.go; review.go) (source: request)
- Exit 2 stays as it is: Doctor could not start (evidence: checks.go; checks_test.go) (source: request)
- What a model reports does not change the status by itself (assumption: the owner confirms that a CI job must not turn red on an unconfirmed judgment) (source: request)
- A stack for which kogen-canon has no rules is not a failure, the section says the code review was not run because there are no rules for this repository, and the status is unaffected (evidence: canon.go) (source: request)
- A missing or unusable review role still gives status 1 when there was nothing to review, as today; it is shown on its own line `Review role problem: <reason>` in the Canon review section and counted as a review role problem, and a role error that already failed a review is not reported or counted twice (evidence: checks.go; model_review.go) (source: request)
- Findings are read from the standard output of `kogen-canon check` only; what it writes to standard error is never a finding (evidence: canon.go) (source: request)
- `kogen-canon check` ends with 1 when it has findings, so status 1 without a finding on standard output, and every other nonzero status, is a failed command whose message shows what the command printed on both streams (evidence: canon.go; canon_test.go) (source: request)
- Each kogen-canon command that fails counts once, so a missing kogen-canon counts 2, and failed rules are counted there and not also as a failed review (assumption: the owner accepts counting commands) (source: request)
- The passed N of M line keeps its form, and the line directly above it names each cause with its number (assumption: the owner accepts the wording of the cause line shown above) (source: request)
- The README lists the three statuses, one line each (evidence: README.md) (source: request)
- In the replaced step files of earlier Intents the stub kogen-canon that ended with 2 now ends with 0, so their clean cases still expect 0 and their old-path cases reach 1 through the old paths alone (evidence: features/steps/doctor-go-mod-factored-module__cli.js; features/steps/module-path-audit-only-for-components__cli.js) (source: request)

## Source comparison
- Needs 1 to 8 and all ten acceptance items: addressed in the Decisions and in acceptance.feature, with the literals `kogen-canon check`, `passed 0 of 1` and `--out` unchanged.
- Superseded: `canon rules returned no rules` under `Review failed`, replaced by the not-run sentence.
- Earlier expectations the request lists: replaced for doctor-go-mod-factored-module, doctor-gomod-compact-quoted-directives, doctor-paths-flag-old-gomod-exclude, doctor-paths-flag-old-gomod-require, doctor-paths-gomod-module-inline-comment, doctor-paths-gomod-replace-compact-arrow, doctor-paths-gomod-tool-directive, doctor-paths-subpackage-named-kogen-canon and doctor-quoted-local-replace-space (stub only), doctor-flags-low-cpu-utilisation (one status), and doctor-report-invalid-executor-without-rules and report-review-role-error-once (the no-rules wording; the role problem stays).
- Not listed by the request but false for the same reason: module-path-audit-only-for-components, whose stub kogen-canon also ends with 2 (stub only).
- doctor-checks-report, doctor-checks-credo and kogen-doctor-one-command: the failing-check scenarios, and the run on this repository, now expect 1; the doctor-checks-credo fixture gets a clean stub kogen-canon so its passing runs still expect 0. Most of these scenarios keep failing for the older reasons the request names.
- Left unchanged: doctor-ignore-private-and-ignored-go-copies and doctor-reports-old-module-paths run without kogen-canon and expect 0, but those scenarios already fail because their fixtures have no usable review role.

## Tests
- Each cause and its number, model findings and skipped reviews giving no cause, and two causes in order: a new table-driven test of the cause list in checks_test.go (unit)
- A failing check gives 1 after all checks ran, and the written report ends with the cause line and the passed line: update TestOutputWrittenAfterAllChecks in checks_test.go, with a clean stub kogen-canon (integration)
- No rules gives the not-run sentence and no failure, and a sentence on standard error is not a finding: replace the empty rules case of TestCanonReviewFailures in canon_test.go (integration)
- A check that ends with 1 without a finding is a failed command: a new case in TestCanonReviewFailures in canon_test.go (integration)
- Wrong arguments and unreadable configuration give 2: TestUsage and TestConfigErrors in checks_test.go (existing)
- The status, the report and the cause line of the built program, and the README: acceptance.feature (scenario)
- none: the status is computed from results already in memory and adds no process, query or request, so that work cannot grow with the number of checks or findings

## Proof size
The request names ten acceptance cases and five separate causes of status 1, each of which needs its own fixture outcome, so the feature has one short scenario per case and three more for the causes the ten cases leave out (a failed kogen-canon check, failed reviews, old module paths). They share one step file. That file carries its own stub kogen-canon and recording review program, because an Intent may not use the step files of another Intent.

## Feasibility
- none
