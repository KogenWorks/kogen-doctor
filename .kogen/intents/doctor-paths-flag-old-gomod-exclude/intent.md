# Flag old paths in go.mod exclude

Slug: doctor-paths-flag-old-gomod-exclude
Model: not applicable — this is a read-only inspection and report with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-paths-flag-old-gomod-exclude/acceptance.feature
- features/steps/doctor-paths-flag-old-gomod-exclude__cli.js

The Go module path inspection of `kogen-doctor` (`inspectPaths`) also checks the `exclude` directives of every scanned `go.mod` file, in single-line form and in parenthesized blocks, and flags each module path that the existing old-component-path rule (`oldImport`) treats as old. A finding names the relative `go.mod` path and the old module path, appears under `## Go module paths`, and makes `kogen-doctor` exit 1 exactly like an old `module`, `require` or `replace` finding. Current canonical component paths in `exclude` directives (for example `github.com/KogenWorks/kogen-canon`) produce no finding. Comments (`// ...`) and quoted module paths in `exclude` directives are handled exactly as in `require` and `replace`. Nothing else changes: no new option, no fallback, no code comments.

The reported defect: on a repository whose `go.mod` contains `module example.com/app` and `exclude github.com/KogenAI/kogen-canon v0.0.1`, `inspectPaths` returned `ok=true findings=[]`; after the change that repository is reported with a finding for `github.com/KogenAI/kogen-canon` in `go.mod` and the command exits 1.

## Decisions
- Every module path in an `exclude` directive, single-line or inside a parenthesized block, of every scanned `go.mod` is judged by the existing `oldImport` rule and reported as `<relative go.mod path>: <module path>` under `## Go module paths`; findings make the command exit 1 through the existing findings rule. (evidence: paths.go; paths_directives_test.go) (source: request)
- Current component module paths in `exclude` directives are not flagged. (evidence: paths.go) (source: request)
- Comments (`// ...`, whole-line and trailing) in `exclude` directives are never inspected and quoted module paths are unquoted before judging, exactly as `require` and `replace` already do. (evidence: paths.go) (source: request)
- Findings keep the existing order and form: file order within a `go.mod`, after the `module` finding and before `.go` import findings. (evidence: paths.go) (source: request)
- The Go implementation adds no code comments, no option and no fallback; the Go unit tests cover single-line and block `exclude` with old and current component paths. (source: request)
- Doctor keeps running standalone and as part of kogen, keeps reusable code inside the repository rather than a new library, has no hard limit introduced, and adds no AGENTS.md or GEMINI.md file. (evidence: README.md) (source: request)

## Source comparison
- Addressed: wanted 1 (single-line and block `exclude` of old paths flagged) by scenarios "A single-line exclude of an old component path is flagged" (the reported `exclude github.com/KogenAI/kogen-canon v0.0.1` evidence) and "An exclude block flags only old component paths".
- Addressed: wanted 2 and 3 (current paths clean; comments (`// ...`) and quoted paths consistent with `require`/`replace`) by the block scenario (quoted old paths, comments, current path inside a block) and "Current component paths and comments in exclude directives are clean".
- Addressed: wanted 4 by the unit table test rows in paths_directives_test.go.
- Addressed: wanted 5 (`format`, `compile`, `vet`, `go-test` in `.kogen/project.yaml`) is covered by the configured checks Kogen runs on the delivered tree; acceptance does not re-run `go test ./...` because that exceeds the 120 s step limit.
- Not changed: `module`, `require`, `replace` and `.go` import inspection, the report format and the exit rule.
- The four settled Decisions of the request are kept as the last Decision above and constrain the change to existing files.

## Tests
- Old and current component paths in single-line and block `exclude` directives, with comments and quoted paths: new rows in the table test `TestInspectPathsDirectives` in paths_directives_test.go (unit)
- Doctor on repositories whose go.mod `exclude` directives name old paths reports each old path under `## Go module paths` and exits nonzero; current paths and comments report none and exit zero: fixture repositories through the CLI (scenario)
- Existing module-line, require, replace and import inspection stays unchanged: the existing tests in paths_test.go and paths_directives_test.go and the configured checks `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
