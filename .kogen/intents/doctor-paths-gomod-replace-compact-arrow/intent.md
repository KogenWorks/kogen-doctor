# Flag old paths beside compact replace arrows

Slug: doctor-paths-gomod-replace-compact-arrow
Model: not applicable — this is a read-only inspection and report with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-paths-gomod-replace-compact-arrow/acceptance.feature
- features/steps/doctor-paths-gomod-replace-compact-arrow__cli.js

The Go module path inspection of `kogen-doctor` (`inspectPaths` in `paths.go:167-177`) splits `go.mod` `replace` directives on whitespace and looks for a standalone `"=>"` token, so valid lines without spaces around the arrow are missed. Reproduced on main: a `go.mod` containing `replace example.com/a v0.1.0=>github.com/KogenAI/kogen-canon v0.1.0` gives `ok=true findings=[]` instead of flagging `github.com/KogenAI/kogen-canon`.

After the change, `inspectPaths` recognizes `=>` in `replace` directives even when it is not surrounded by spaces (`old=>new`, `old v0.1.0=>new v0.1.0`, `old=>github.com/KogenAI/kogen-canon v0.1.0`), both in single-line directives and inside `replace (...)` blocks, and flags old Kogen component paths on either side of the arrow with the existing old-component-path rule. Local relative or absolute replacement targets (`=>./local`, `=>/abs/path`) are still not flagged. Go unit tests cover compact arrows on both sides of `replace` directives, single-line and block, and local targets staying clean. Nothing else changes: no comments, no fallbacks, no options.

## Decisions
- `=>` in a `replace` directive of every scanned `go.mod` is recognized whether or not spaces surround it, in single-line directives and in `replace` blocks; old component paths on the left and on the right side are flagged by the existing `oldImport` rule. (decision: D1, round 1) (evidence: paths.go; paths_directives_test.go) (source: request)
- Local replacement targets beginning with `.` or `/` after a compact arrow are never flagged, exactly as after a spaced arrow. (decision: D2, round 1) (evidence: paths.go; paths_directives_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes; doctor stays standalone and part of kogen, makes no model call here, adds no library, no AGENTS.md or GEMINI.md, and introduces no hard limit. (decision: D3, round 1) (evidence: README.md) (source: request)

## Source comparison
- Addressed: wanted 1 (compact `=>` tokenized and old paths flagged on either side, single-line and block) by scenarios "Single-line replace directives flag old paths on either side of a compact arrow" and "Replace blocks flag old paths on either side of a compact arrow".
- Addressed: wanted 2 (local targets stay clean) by scenario "Local replacement targets after a compact arrow stay clean".
- Addressed: wanted 3 (Go unit tests) by new rows in `TestInspectPathsDirectives` in paths_directives_test.go.
- Not changed: `module`, `require`, `exclude`, `tool` and `.go` import inspection, spaced `replace` arrows and the report format.

## Tests
- Compact arrows without spaces on the left and right side of single-line and block `replace` directives, with old paths flagged and current paths clean: new rows in the table test `TestInspectPathsDirectives` in paths_directives_test.go (unit)
- Local targets after a compact arrow stay unflagged: new row in `TestInspectPathsDirectives` in paths_directives_test.go (unit)
- Doctor on repositories whose go.mod `replace` directives use compact arrows lists each old path in its Go module paths report, and lists none for local targets: fixture repositories through the CLI (scenario)
- Spaced `replace` arrows, module, require, exclude, tool and import inspection stay unchanged: the existing tests in paths_test.go and paths_directives_test.go and the configured checks `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
