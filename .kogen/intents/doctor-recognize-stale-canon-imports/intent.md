# Report stale Canon module paths

Slug: doctor-recognize-stale-canon-imports
Model: not applicable — this is a read-only inspection and report, with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-recognize-stale-canon-imports/acceptance.feature
- features/steps/doctor-recognize-stale-canon-imports__cli.js

kogen-doctor's Go module path report treats kogen-canon as a Kogen component: a kogen-canon module declaration or an import of a kogen-canon module that is not under the current Canon module path `github.com/KogenWorks/kogen-canon` is reported with the same file and path diagnostic, and the same nonzero exit result, as for every other stale Kogen component. The current Canon path, its subpackages and unrelated modules whose names merely resemble kogen-canon stay clean. Nothing else changes.

## Decisions
- Canon's current module path is `github.com/KogenWorks/kogen-canon`; a kogen-canon module declaration or sibling import under any other root is a stale path, reported by the existing report and exit status like the other components. (decision: D1, round 1) (evidence: paths.go; paths_test.go; checks.go) (source: request)
- Only a path element exactly equal to `kogen-canon` identifies the Canon component, so modules such as `github.com/example/kogen-canon-tools` stay clean. (decision: D2, round 1) (evidence: paths.go) (source: request)
- Acceptance runs the built binary offline with a stub `kogen-canon` on PATH that prints no rules and a fixture review role, so no model call happens and a clean repository exits zero. (decision: D3, round 1) (evidence: canon.go; model_review.go; checks.go) (source: request)

## Source comparison
- Addressed: stale Canon module declaration and sibling import findings, with the existing diagnostics and nonzero result (acceptance scenarios 1 and 2).
- Addressed: current Canon path, subpackages and similarly named unrelated modules stay clean (scenario 3).
- Addressed: isolated module drift, isolated import drift and clean controls run offline, each in its own repository.
- Omitted by request: comments, fallbacks and options.

## Tests
- Canon module declarations and imports are classified against the current Canon path, including subpackages and similarly named modules: add Canon cases to TestOldImport and a Canon module case to TestInspectPaths in paths_test.go (unit)
- Stale module and stale import findings are reported with a nonzero exit, and clean controls exit zero: the scenarios in acceptance.feature through the built binary (scenario)

## Feasibility
- none
