# Strip inline comments from go.mod module lines

Slug: doctor-paths-gomod-module-inline-comment
Model: not applicable — this is a read-only inspection and report with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-paths-gomod-module-inline-comment/acceptance.feature
- features/steps/doctor-paths-gomod-module-inline-comment__cli.js

The Go module path inspection of `kogen-doctor` (`inspectPaths` in `paths.go`, `paths.go:89-97`) splits each `module` line of every scanned `go.mod` with `strings.Fields` without removing a `//` inline comment first. An old component path followed directly by `//comment` (for example `module "github.com/KogenAI/kogen-canon"//old`) therefore fails `strconv.Unquote` and is not judged as the module path. Evidence at `1e66e09e`: `go run . <tmpdir>` against a `go.mod` containing `module "github.com/KogenAI/kogen-canon"//old` printed `Clean: no old component paths.` instead of `- go.mod: github.com/KogenAI/kogen-canon`; the unquoted form `module github.com/KogenAI/kogen-canon//old` was reported with the comment still attached to the path.

After the change, `inspectPaths` removes a `//` inline comment that is outside quotes from a `module` line before unquoting and judging the module path. Both `module "github.com/KogenAI/kogen-canon"//old` and `module github.com/KogenAI/kogen-canon//old` are reported as `- go.mod: github.com/KogenAI/kogen-canon` under `## Go module paths`, making `kogen-doctor` exit 1 like any other old-path finding. Current paths with an attached comment, such as `module github.com/KogenWorks/kogen-canon//note`, stay clean. Go tests cover quoted and unquoted `module` lines with attached `//` comments for old and current component paths. Nothing else changes: no comments, no fallbacks, no options.

## Decisions
- A `//` comment outside quotes on a `module` line of any scanned `go.mod` is removed before the module path is unquoted and judged, whether the path is quoted or not and whether or not whitespace precedes the comment; a `//` inside a quoted path is not a comment. (decision: D1, round 1) (evidence: paths.go; paths_directives_test.go) (source: request)
- Old module paths with an attached comment are reported as `<relative go.mod path>: <module path>` without the comment and make the command exit 1 through the existing findings rule; current paths with an attached comment produce no finding. (decision: D2, round 1) (evidence: paths.go; paths_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes; doctor stays standalone and part of kogen, makes no model call here, adds no library and no AGENTS.md or GEMINI.md, and introduces no hard limit. (decision: D3, round 1) (evidence: README.md) (source: request)

## Source comparison
- Addressed: wanted 1 (comments outside quotes stripped from `module` lines before unquoting) by scenarios "A quoted old module path with an attached comment is flagged" (the reported evidence) and "An unquoted old module path with an attached comment is flagged".
- Addressed: wanted 2 (both old forms reported as `- go.mod: github.com/KogenAI/kogen-canon`, current paths with comments clean) by those two scenarios and by "Current module paths with attached comments are clean".
- Addressed: wanted 3 (Go tests) by new rows or cases for quoted and unquoted `module` lines with attached `//` comments in `paths_test.go` or `paths_directives_test.go`.
- Addressed: wanted 4 (every check in `.kogen/project.yaml`) is covered by the configured checks `format`, `compile`, `vet` and `go-test` that Kogen runs on the delivered tree; acceptance does not re-run `go test ./...` because that exceeds the 120 s step limit.
- Not changed: `require`, `replace`, `exclude`, `tool` and `.go` import inspection, the report format and the exit rule.

## Tests
- Quoted and unquoted `module` lines with an attached `//` comment, for old and current component paths: new cases in the existing table tests in paths_directives_test.go or paths_test.go (unit)
- Doctor on repositories whose go.mod `module` line has an attached comment reports the old path under `## Go module paths` and exits nonzero; current paths with comments report none and exit zero: fixture repositories through the CLI (scenario)
- Existing module-line, require, replace, exclude, tool and import inspection stays unchanged: the existing tests in paths_test.go and paths_directives_test.go and the configured checks `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
