# Report invalid executor when canon has no rules

Slug: doctor-report-invalid-executor-without-rules
Model: not applicable — the change only chooses which existing diagnostics Doctor reports in one run
Acceptance:
- .kogen/intents/doctor-report-invalid-executor-without-rules/acceptance.feature
- features/steps/doctor-report-invalid-executor-without-rules__cli.js

When no feature is selected and kogen-canon succeeds with no rules, Doctor currently discards the review role diagnostic. A review role not served by Claude Code then exits 0 without mentioning the executor requirement. Doctor now exits 1 and its Canon review section reports both the executor requirement ("review role requires executor: claude-code") and the missing rules, and the principles section keeps its no-features notice. A missing review role still exits 1 and a valid Claude Code review role with empty rules still exits 0 with the visible no-judgment warning. Checks, scope, report destinations and exit behavior for unrelated failures are unchanged. No new executor or request is added.

## Decisions
- When the principles review is not run and canon returns a problem, Doctor appends the review role's own diagnostic (missing role or 'review role requires executor: claude-code') to the canon problem, so both diagnostics are reported (evidence: checks.go; model_review.go; canon.go) (assumption: other reviewRole errors, such as an unreadable lineup, are now also appended to the report text; their exit behavior is unchanged) (source: request)
- Exit code 1 for the executor requirement follows from the existing exit rule that matches 'review role requires'; no new exit logic (evidence: checks.go) (source: request)
- Acceptance runs the built CLI against local fixtures with a fake kogen-canon returning empty rules; no Claude Code is installed because no model call must happen (evidence: canon_test.go; review.go) (assumption: the real kogen-canon binary is not used in acceptance; the fake reproduces its empty successful rules output) (source: request)
- When the principles review is not run and canon returns a problem, Doctor appends the review role's own diagnostic (missing role or 'review role requires executor: claude-code') to the canon problem, so both diagnostics are reported (decision: D1, round 1) (constraint: only the discarded reviewRole error is surfaced; no new executor, request or option) (evidence: checks.go; model_review.go; canon.go) (assumption: Other reviewRole errors (unreadable or malformed lineup) are now also appended to the report text; their exit behavior is unchanged.) (source: request)
- Exit code 1 for the executor requirement follows from the existing exit rule that matches 'review role requires'; no new exit logic (decision: D2, round 1) (evidence: checks.go) (assumption: none) (source: request)
- Acceptance runs the built CLI against local fixtures with a fake kogen-canon returning empty rules; no Claude Code is installed because no model call must happen (decision: D3, round 1) (evidence: canon_test.go; review.go) (assumption: The real kogen-canon binary is not used in acceptance; the fake reproduces its empty successful rules output.) (source: request)

## Source comparison
- Addressed: executor diagnostic discarded when no feature is selected and rules are empty; required exit 1 with both diagnostics and the no-features notice (request; acceptance.feature scenario 1).
- Preserved: missing review role exits 1 and reports both diagnostics (scenario 2); valid Claude Code lineup with empty rules exits 0 with the no-judgment warning (scenario 3).
- Preserved: the Claude Code route required by doctor-review-through-executor-v3; checks, scope and report destinations are untouched.

## Tests
- A review role not served by Claude Code with empty canon rules and no features exits 1 and reports both problems: CLI scenario in acceptance.feature (scenario)
- A missing review role with empty canon rules still exits 1 and reports both problems: CLI scenario in acceptance.feature (scenario)
- A Claude Code review role with empty rules exits 0 with the no-judgment warning: CLI scenario in acceptance.feature (scenario)
- Canon review failure rendering for empty rules is unchanged: TestCanonReviewFailures (existing)

## Feasibility
- none
