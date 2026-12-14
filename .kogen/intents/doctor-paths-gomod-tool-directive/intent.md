# Flag old paths in go.mod tool directives

Slug: doctor-paths-gomod-tool-directive
Model: not applicable — this is a read-only inspection and report with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-paths-gomod-tool-directive/acceptance.feature
- features/steps/doctor-paths-gomod-tool-directive__cli.js

The Go module path inspection of `kogen-doctor` (`inspectPaths` in `paths.go`) only inspects the `require`, `replace` and `exclude` directives of every scanned `go.mod`, so old Kogen component paths in Go 1.24+ `tool` directives are missed. Evidence at `1e66e09e`: running `go run . <tmpdir>` against a `go.mod` containing `tool (\n\tgithub.com/KogenAI/kogen-canon\n)` printed `Clean: no old component paths.` instead of `- go.mod: github.com/KogenAI/kogen-canon`.

After the change, `inspectPaths` also judges every module path in `tool` directives, in single-line form (`tool github.com/KogenAI/kogen-canon`), in parenthesized blocks (`tool (` ... `)`), and in compact forms (`tool(` ... `)`, `tool(github.com/KogenAI/...)`, `tool ( ... )`), with the existing old-component-path rule (`oldImport`), and reports each old path as `<relative go.mod path>: <module path>` under `## Go module paths`, making `kogen-doctor` exit 1 like any other old-path finding. Current component paths in `tool` directives produce no finding. Comments (`// ...`) and quoted paths are handled exactly as in `require`, `replace` and `exclude`. Go tests cover old and current component paths in single-line, multi-line and compact `tool` directives. Nothing else changes: no comments, no fallbacks, no options.

## Decisions
- Every path in a `tool` directive of every scanned `go.mod`, single-line, block or compact, is judged by the existing `oldImport` rule and reported as `<relative go.mod path>: <module path>` under `## Go module paths`; findings make the command exit 1 through the existing findings rule. (decision: D1, round 1) (evidence: paths.go; paths_directives_test.go) (source: request)
- Current component paths in `tool` directives are not flagged; comments and quoted paths behave as in `require`, `replace` and `exclude`; findings keep the existing order and form. (decision: D2, round 1) (evidence: paths.go; paths_directives_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes; doctor stays standalone and part of kogen, makes no model call here, adds no new library and no AGENTS.md or GEMINI.md, and introduces no hard limit. (decision: D3, round 1) (evidence: README.md) (source: request)

## Source comparison
- Addressed: wanted 1 (single-line, parenthesized and compact `tool` directives flagged) by scenarios "A parenthesized tool block flags an old component path" (the reported evidence), "Single-line tool directives flag only old component paths" and "Compact tool directives flag old component paths".
- Addressed: wanted 2 (current paths clean) by scenario "Current component paths and comments in tool directives are clean".
- Addressed: wanted 3 (Go tests) by new rows in `TestInspectPathsDirectives` in paths_directives_test.go.
- Addressed: wanted 4 (every check in `.kogen/project.yaml`) is covered by the configured checks `format`, `compile`, `vet` and `go-test` that Kogen runs on the delivered tree; acceptance does not re-run `go test ./...` because that exceeds the 120 s step limit.
- Not changed: `module`, `require`, `replace`, `exclude` and `.go` import inspection, the report format and the exit rule.

## Tests
- Old and current component paths in single-line, block and compact `tool` directives, with comments and quoted paths: new rows in the table test `TestInspectPathsDirectives` in paths_directives_test.go (unit)
- Doctor on repositories whose go.mod `tool` directives name old paths reports each old path under `## Go module paths` and exits nonzero; current paths and comments report none and exit zero: fixture repositories through the CLI (scenario)
- Existing module-line, require, replace, exclude and import inspection stays unchanged: the existing tests in paths_test.go and paths_directives_test.go and the configured checks `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
