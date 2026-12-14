# Flag old paths in compact go.mod directives

Slug: doctor-paths-gomod-compact-parens
Model: not applicable — this is a read-only inspection and report with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-paths-gomod-compact-parens/acceptance.feature
- features/steps/doctor-paths-gomod-compact-parens__cli.js

The Go module path inspection of `kogen-doctor` (`inspectPaths` in `paths.go:131-141`) splits `go.mod` lines on whitespace and only opens a directive block when `fields[0] == "("`. Valid `go.mod` blocks written as `require(`, `replace(` or `exclude(` without a space before `(`, and single-line `require ( ... )`, `replace ( ... )` and `exclude ( ... )` directives, are therefore skipped. Evidence at `77fa1a70`: running `go run . <tmp-doctor>` against a `go.mod` containing `require(\n\tgithub.com/old/kogen-build v0.1.0\n)` printed `## Go module paths ... Clean: no old component paths.` with zero findings.

After the change, `inspectPaths` flags old Kogen component paths inside `require(`, `replace(` and `exclude(` blocks written without whitespace before `(`, and inside single-line parenthesized `require ( ... )`, `replace ( ... )` and `exclude ( ... )` directives without leaving block state stuck open for subsequent lines. Current canonical paths and local relative or absolute `replace` targets inside such directives are not flagged. Go tests cover `require(`, `replace(`, `exclude(` and single-line parenthesized directives. Nothing else changes: no comments, no fallbacks, no options.

## Decisions
- Tokenize go.mod lines with parentheses as separate tokens; a parenthesized directive that closes on its own line does not open a block (decision: D1, round 1) (constraint: no comments, options or fallbacks) (constraint: existing oldImport, unquote, comment and local-replace rules unchanged) (evidence: paths.go; paths_directives_test.go; README.md) (assumption: A scratch clone run of the correct overlay passed TestInspectPaths* and the doctor binary reported the expected findings on the three fixtures; the cucumber acceptance command itself was not run.) (source: request)
- Current canonical paths and local relative or absolute `replace` targets inside such directives are not flagged. (evidence: paths.go; paths_directives_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes; doctor stays standalone and part of kogen with no model call, no new library and no AGENTS.md or GEMINI.md. (evidence: README.md) (source: request)
- Current canonical paths and local relative or absolute replace targets inside such directives are not flagged (decision: D2, round 1) (evidence: paths.go; paths_directives_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes; doctor stays standalone and part of kogen with no model call, no new library and no AGENTS.md or GEMINI.md (decision: D3, round 1) (evidence: README.md) (source: request)

## Source comparison
- Addressed: wanted 1 (old paths in `require(`, `replace(`, `exclude(` blocks) by scenario "Blocks opened without a space before the parenthesis flag old component paths".
- Addressed: wanted 2 (single-line `require ( ... )`, `replace ( ... )`, `exclude ( ... )` flagged without leaving block state stuck open) by scenario "Single-line parenthesized directives flag old paths and leave later lines judged normally", whose later top-level `replace`, `require` and `exclude` lines are judged normally.
- Addressed: wanted 3 (current paths and local replace targets not flagged) by scenario "Current component paths and local replace targets in such directives are clean".
- Addressed: wanted 4 (Go tests) by new rows in `TestInspectPathsDirectives` in paths_directives_test.go.
- Not changed: `module` line inspection, `.go` import inspection, spaced block and single-line unparenthesized directives, and the report format.
- The four settled Decisions of the request are kept as the last Decision above and constrain the change to existing files.

## Tests
- Old paths in `require(`, `replace(` and `exclude(` blocks, single-line parenthesized directives followed by ordinary lines, and clean current or local-target entries: new rows in the table test `TestInspectPathsDirectives` in paths_directives_test.go (unit)
- Doctor on repositories whose go.mod uses compact or single-line parenthesized directives reports each old path under `## Go module paths`; current paths and local replace targets report none: fixture repositories through the CLI (scenario)
- Existing module-line, spaced block, single-line, exclude and import inspection stays unchanged: the existing tests in paths_test.go and paths_directives_test.go and the configured checks `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
