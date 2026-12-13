# Retain duplicate code findings in Doctor

Slug: doctor-retain-duplicate-code-findings
Model: not applicable — this is a stateless filter of kogen-canon check output in a read-only report.
Acceptance:
- .kogen/intents/doctor-retain-duplicate-code-findings/acceptance.feature
- features/steps/doctor-retain-duplicate-code-findings__cli.js

Doctor's Canon review keeps every genuine `kogen-canon check` finding line, including one whose explanation ends with a file and line number such as `duplicate-code-block a.go:3 same block as b.go:3`. It leaves out only the per-rule count summaries such as `duplicate-code-block: 1` and `go-test-fixed-sleep: 0`. The findings are listed in the order Canon printed them, alone or alongside ordinary findings, even when a missing review role separately prevents model judgment, and clean Canon output yields no listed finding. Nothing else changes: no provider calls, review roles, scheduling or phase behavior, and no comments, fallbacks or options.

## Decisions
- A Canon check output line is a count summary only when it is a rule identifier with no whitespace, then a colon, then a number, and nothing else; every other nonblank line is a finding and is kept in Canon's order. (evidence: canon.go; canon_test.go) (source: request)
- Acceptance runs the built doctor binary offline against a stub `kogen-canon` on PATH that replays the real output format (finding lines first, then count summaries) and a repository with no model lineup, so no provider is called and the review reports it made no judgment. (evidence: canon.go; canon_test.go; features/steps/doctor-recognize-stale-canon-imports__cli.js) (source: request)
- The change is confined to the Canon check line filter; the README and review roles are unchanged. (evidence: canon.go; README.md) (source: request)
- A Canon check output line is a count summary only when it is a whitespace-free rule identifier, a colon, a number and nothing else; every other nonblank line is a finding kept in Canon's order. (decision: D1, round 1) (evidence: canon.go; canon_test.go) (assumption: Real kogen-canon output observed by running it in this session on a duplicate fixture; its rule identifiers contain no whitespace.) (source: request)
- Acceptance runs the built doctor binary offline against a stub kogen-canon replaying the real output format and a repository with no model lineup. (decision: D2, round 1) (evidence: canon.go; canon_test.go; features/steps/doctor-recognize-stale-canon-imports__cli.js) (assumption: Scratch run in a repository copy showed red on the unchanged tree and green with the correct patch.) (source: request)
- The change is confined to the Canon check line filter; README and review roles are unchanged. (decision: D3, round 1) (evidence: canon.go; README.md) (assumption: none) (source: request)

## Source comparison
- Addressed: the exact duplicate-code-block line with both source locations is retained, and count summaries are excluded (scenarios 1 and 2).
- Addressed: the duplicate is shown alone and alongside an ordinary finding in both original orders while the missing review role still reports no judgment (scenarios 1 to 3).
- Addressed: clean output has no invented findings (scenario 4).
- Addressed: offline fixtures use the actual Canon output format observed from `kogen-canon check`.
- Omitted by request: provider calls, changes to review roles, scheduling or phase behavior, comments, fallbacks and options.

## Tests
- A finding line ending in a file and line number is kept and count summaries are dropped, in Canon's order: add a case to the canon tests in canon_test.go with the real Canon output format (unit)
- Doctor's report lists the duplicate finding alone and with an ordinary finding in original order, and clean output lists none: the scenarios in acceptance.feature through the built binary (scenario)

## Feasibility
- none
