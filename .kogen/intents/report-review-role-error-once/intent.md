# Report review role errors once

Slug: report-review-role-error-once
Model: not applicable — the change only decides whether one existing diagnostic is repeated in a report
Acceptance:
- .kogen/intents/report-review-role-error-once/acceptance.feature
- features/steps/report-review-role-error-once__cli.js

When no Gherkin features are selected and kogen-canon supplies rules, Doctor reports the review role problem ("missing review role" or "review role requires executor: claude-code") twice in the Canon review section, because the canon review already failed with that same problem and Doctor appends it again. Doctor now reports that problem once. When the Canon review failed for a different reason, such as empty rules, Doctor still reports that reason followed by the role problem. Role requirements, separate independent reviews, the no-Gherkin skip notice, the Review failed text and the exit code 1 are unchanged. No provider call is made.

## Decisions
- Doctor appends the review role error to the Canon problem only when the Canon problem is not already exactly that error text; a distinct existing Canon problem (for example "canon rules returned no rules") stays and is followed by the role error (evidence: checks.go; canon.go; model_review.go) (source: request)
- Acceptance runs the built CLI in a temporary offline repository with a README, a Go file, a passing check and no feature files, with a fake kogen-canon, for a missing review role and a chatgpt review role, each with rules and with empty rules, so four reports are checked; the fake never calls a provider (evidence: features/steps/doctor-report-invalid-executor-without-rules__cli.js; checks_test.go) (source: request)
- Acceptance steps and hooks that run asynchronous or slow work declare `{timeout: -1}` and no child process has a deadline, following the existing convention (evidence: features/steps/doctor-let-model-reviews-finish__cli.js) (source: request)
- TestScopedRunKeepsWholeRepositoryChecks stays unchanged and is the existing coverage that the run with rules and no features still exits 1 with the no-Gherkin notice (evidence: checks_test.go) (source: request)

## Source comparison
- Addressed: duplicated "missing review role" and "review role requires executor: claude-code" in the Canon review section when rules are present (request items 1 and 2; acceptance.feature scenarios 1 and 3).
- Preserved: empty rules keep "canon rules returned no rules" beside the role reason (scenarios 2 and 4); all four reports keep the no-Gherkin skip, Review failed and exit 1.
- Preserved: the earlier Intent doctor-report-invalid-executor-without-rules and TestScopedRunKeepsWholeRepositoryChecks.
- Not added: comments, fallbacks, options, changes to role requirements or to independent reviews.

## Tests
- A missing or non-claude-code review role with canon rules and no features is reported once: CLI scenarios 1 and 3 in acceptance.feature (scenario)
- A review role problem with empty canon rules is reported once beside the no-rules reason: CLI scenarios 2 and 4 in acceptance.feature (scenario)
- A scoped run keeps whole-repository checks and exits 1 with the no-Gherkin notice: TestScopedRunKeepsWholeRepositoryChecks (existing)

## Feasibility
- none
