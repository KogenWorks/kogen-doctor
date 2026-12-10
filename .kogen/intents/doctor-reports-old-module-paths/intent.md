# Report old Go module paths

Slug: doctor-reports-old-module-paths
Model: not applicable — this is a read-only inspection and report, with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-reports-old-module-paths/acceptance.feature
- features/steps/doctor-reports-old-module-paths__cli.js

Extend `kogen-doctor <repo-dir> [--out <file>]` to inspect the requested component repository's Go module declarations and Go source imports and report old component paths. The report names the repository and, for each offending path, its file and actual path; a repository with no old path is reported clean. Inspect source imports, not mere comments or other strings. Keep the existing checks and model review and keep the command read-only. Report all findings rather than just the first. A path finding makes the command exit nonzero; an otherwise successful clean fixture exits zero. Preserve existing behavior for repositories without Go modules and existing handling of unrelated checks and output destinations.

## Decisions
- Report whether the Go module path and every import of a sibling component use that component's current module path, and name each repo, file and path that does not. (decision: D1, round 1) (evidence: go.mod) (source: request)
- The current path for kogen-loop is github.com/KogenAI/kogen-loop, as explicitly given in the request; this repository's own current module identity is github.com/KogenWorks/kogen-doctor. Preserve the package suffix when comparing an import to its component module root, and distinguish imports from comments. (decision: D2, round 1) (evidence: go.mod) (source: request)
- Use the existing single-repository CLI and its report, examining the repository supplied in each invocation; do not require a separate fleet command. A new path finding changes the command exit status to nonzero without turning unrelated pre-existing check failures into a new exit-status rule. (decision: D3, round 1) (evidence: README.md; checks.go; checks_test.go) (source: request)

## Source comparison
- Addressed: the Request's example bare `kogen-loop` versus `github.com/KogenAI/kogen-loop`, module and sibling import findings, repo/file/path identification, clean result and exit statuses are represented in Decisions, Tests and the first two acceptance scenarios. The real repository's module identity is evidenced by `go.mod` and is also exercised.
- Superseded: `checks.go` currently returns zero after successfully writing a report even when its configured checks fail. The contract changes exit status for the newly requested old-path findings only; existing check execution and report behavior remain in scope. `Existing checks` exercises all checks in `.kogen/project.yaml`.
- No requested outcome or settled non-secret literal is intentionally omitted. Component paths beyond the request's example and this repository's `go.mod` are not established by this checkout; the implementation must cover the current identities of the components, not assume all share the same owner or call an old declaration authoritative merely because it appears in the inspected repository.

## Tests
- Classify module paths and sibling imports against current component identities, including package suffixes and excluding non-import text: focused result tests (unit)
- Inspect repository files and report every offending repo, file and path, with nonzero status: fixture repositories through the CLI including the reported bare-path regression (scenario)
- Report clean and exit zero for current paths: fixture repositories through the CLI (scenario)
- Preserve the existing configured checks: run the checks from .kogen/project.yaml (existing)

## Feasibility
- none
