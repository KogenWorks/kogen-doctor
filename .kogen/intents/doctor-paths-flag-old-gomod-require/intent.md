# Flag old paths in go.mod require and replace

Slug: doctor-paths-flag-old-gomod-require
Model: not applicable — this is a read-only inspection and report with no meaningful persistent state.
Acceptance:
- .kogen/intents/doctor-paths-flag-old-gomod-require/acceptance.feature
- features/steps/doctor-paths-flag-old-gomod-require__cli.js

The Go module path inspection of `kogen-doctor` also checks the `require` and `replace` directives of every scanned `go.mod` file, in single-line form and in parenthesized blocks, and flags each module path that the existing old-component-path rule (`oldImport`) treats as old. A finding names the relative `go.mod` path and the old module path, appears under `## Go module paths`, and makes `kogen-doctor` exit 1 exactly like an old `module` line or `.go` import. Current canonical component paths in these directives (for example `github.com/KogenWorks/kogen-canon`) and comments in `go.mod` produce no finding. Nothing else changes: no new option, no fallback, no code comments.

The reported defect: on a repository whose `go.mod` contains `module example.com/app` and `require github.com/KogenAI/kogen-canon v0.1.0`, `go run . "$TMP"` printed `## Go module paths for ... Clean: no old component paths.`; after the change that repository is reported with a finding for `github.com/KogenAI/kogen-canon` in `go.mod` and the command exits 1.

## Decisions
- Every module path in a `require` or `replace` directive, single-line or inside a parenthesized block, of every scanned `go.mod` is judged by the existing `oldImport` rule and reported as `<relative go.mod path>: <module path>` under `## Go module paths`; findings make the command exit 1 through the existing findings rule. (evidence: paths.go; checks.go; paths_test.go) (source: request)
- Comments in `go.mod` (whole-line and trailing `//` text) are never inspected, so a path that only appears in a comment is not a finding. (decision: D2, round 1) (evidence: paths.go) (source: request)
- In a `replace` directive both the replaced module path and the replacement module path are checked; a replacement target that is a filesystem path (starting with `.` or `/`, such as `../kogen-canon`) is not a module path and is not checked. (decision: D3, round 1) (assumption: the request names "any module path" in a replace directive; replacement targets that are local directories are not module paths and must stay clean) (source: request)
- Findings keep the existing order and form: the `module` finding of a `go.mod` first, then that file's `require`/`replace` findings in file order, then `.go` import findings. A `go.mod` with an old `module` line is still reported once for that line and its directives are also checked. (decision: D4, round 1) (evidence: paths.go; paths_test.go) (assumption: no deduplication of the same path appearing in two directives is requested) (source: request)
- The Go implementation adds no code comments, no option and no fallback; the Go tests cover single-line and block `require` and `replace` with old and current component paths. (decision: D5, round 1) (source: request)
- Doctor keeps running standalone and as part of kogen, keeps reusable code inside the repository rather than a new library, and adds no AGENTS.md or GEMINI.md file. (decision: D6, round 1) (evidence: README.md) (source: request)
- Check every module path in require and replace directives (single-line and block) of each scanned go.mod with the existing oldImport rule; ignore comments; skip filesystem replacement targets; keep existing finding order and exit rule. (decision: D1, round 1) (constraint: no code comments, no options, no fallbacks) (constraint: reuse oldImport and existing findings/exit rule) (evidence: paths.go; checks.go; paths_test.go; README.md) (assumption: Local replacement targets are treated as not module paths (assumption); a scratch copy of this implementation passed the four acceptance scenarios and go test -run InspectPaths, and the six wrong controls each failed their named scenario.) (source: request)

## Source comparison
- Addressed: wanted 1 (require/replace single-line and block checked with `oldImport`), 2 (report under `## Go module paths` with relative `go.mod` path and old path, exit 1), 3 (current paths and comments clean) are exercised through the CLI in the four acceptance scenarios, including the reported evidence `module example.com/app` with `require github.com/KogenAI/kogen-canon v0.1.0`, which formerly printed `## Go module paths for ... Clean: no old component paths.` and must now be flagged.
- Addressed: wanted 4 (Go tests) is the Tests line for a unit table test of `inspectPaths`.
- Addressed: wanted 5 (every check in `.kogen/project.yaml`: `format`, `compile`, `vet`, `go-test`, with commands `test -z "$(gofmt -l .)"`, `go build ./...`, `go vet ./...`, `GOFLAGS=-trimpath go test ./...`) is covered by the configured checks Kogen runs on the delivered tree; acceptance does not re-run `go test ./...` because that exceeds the 120 s step limit.
- Not changed: the existing `module` line and `.go` import inspection, the report format (including `Clean: no old component paths.` for a repository with no finding) and the exit rule.
- The three settled Decisions of the request (standalone and part of kogen, reusable modules before a library, no AGENTS.md or GEMINI.md) are kept as D6 and constrain the change to existing files.

## Tests
- Old and current component paths in single-line and block `require` and `replace` directives, local replacement targets and comments: a table test of `inspectPaths` in paths_test.go (unit)
- Doctor on repositories whose go.mod directives name old paths reports each old path under `## Go module paths` and exits nonzero; current paths and comments report none and exit zero: fixture repositories through the CLI (scenario)
- Existing module-line and import inspection stays unchanged: the existing tests in paths_test.go and the configured checks `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- none
