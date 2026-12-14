# Parse Go module paths after a UTF-8 BOM

Slug: doctor-go-mod-utf8-bom
Model: not applicable — parsing and reporting are read-only and have no meaningful state transitions.
Acceptance:
- .kogen/intents/doctor-go-mod-utf8-bom/acceptance.feature
- features/steps/doctor-go-mod-utf8-bom__cli.js
- features/steps/doctor-go-mod-utf8-bom__parser/main.go.txt
- features/steps/doctor-go-mod-utf8-bom__observer/report.cjs

`modulePath(data string) string` strips a leading UTF-8 BOM (`\uFEFF`, bytes `\xef\xbb\xbf`) before scanning lines. It returns the module directive's path, without the BOM. Today the BOM can hide the first-line directive; `inspectPaths` then receives an empty path and can miss the old module path (evidence: module_path.go; paths.go).

`inspectPaths(repo string) (bool, []pathFinding)` reports old module paths in a `go.mod` beginning with a UTF-8 BOM identically to the same `go.mod` without a BOM. For both inputs the boolean is true and the findings have the same repository-relative filenames and paths in the same order. Parity covers paths from the module declaration and other existing path-bearing directives. Classification, other inputs, report format and exit rules stay as they are (evidence: paths.go; checks.go). No comments, no fallbacks, no options, nothing beyond the requested outcomes.

## Decisions
- `modulePath` strips a leading UTF-8 BOM before scanning lines (source: request)
- `inspectPaths` reports old module paths in a `go.mod` beginning with a UTF-8 BOM identically to the same `go.mod` without a BOM (source: request)
- Reusable modules come before extracting a library: keep the correction in the existing codebase, without extracting a library (source: request)
- No AGENTS.md or GEMINI.md files (source: request)
- Doctor runs standalone, without the `kogen` command, and also as part of it; neither entry point changes (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)

## Source comparison
- Addressed: wanted 1 and the parser reproduction on `main` (`fae0470`, `go test -v -run TestReproDoctor .`): `modulePath("\xef\xbb\xbfmodule github.com/KogenWorks/kogen-canon\n")` is exercised by “A leading BOM does not hide a module directive.” The empty result from the reported reproduction is replaced with the path in that directive.
- Addressed: wanted 2 and the `findings=[]` reproduction on `\xef\xbb\xbfmodule github.com/KogenAI/kogen-old` are carried by “An old module path is reported with and without a BOM.” The fixture uses a `kogen-doctor` checkout, where the repository's existing component classification recognizes the mismatched module path. “An old dependency path is reported with and without a BOM” checks parity when the first line enters the separate path-bearing directive scanner instead (evidence: paths.go; paths_directives_test.go).
- Addressed: wanted 3 is carried by both new Go unit regressions under Tests, separate from the protected parser and CLI scenarios. The Decisions retain the three settled owner constraints and the requested exclusions. No scope is added or omitted.

## Tests
- `modulePath` parses a first-line module directive with a leading BOM: add a direct Go regression for the parser reproduction in `module_path_test.go` (evidence: module_path_test.go) (unit)
- `inspectPaths` returns the same old-path findings with and without a leading BOM: add a Go regression in `paths_test.go` with both versions of the module declaration fixture and the first-line dependency fixture, checking the true flag and the exact findings (evidence: paths_test.go; paths.go) (unit)
- The standalone Doctor reports old module paths regardless of the BOM: run `kogen-doctor <repo-dir>` on both forms of the module and dependency fixtures and check the exact module paths section (evidence: README.md; checks.go; paths.go) (scenario)
- Existing module path behavior stays intact: preserve existing Go tests and run `make check` and the configured acceptance, with no change to the checks (evidence: module_path_test.go; paths_test.go; README.md; Makefile; .kogen/project.yaml) (existing)

## Feasibility
- Go 1.27.2 and Node 24.21.0 are available, and the existing factored-module test passed (probe: exit 0, 41.4 s).
- The standalone report fixture builds and runs without model calls: the plain old module directive produced its finding and exit 1; the BOM-prefixed old module directive produced `Clean: no old component paths.` and exit 0 on the baseline. The fixture has no feature files and its local `kogen-canon` stub exits 2 (probe: exit 0, 13.7 s).
- The parser harness compiled and printed an empty string on the unchanged parser for the BOM reproduction (probe: exit 0, 9.7 s).
- evidence: {"id":"report-observer","kind":"observer","inputs":["features/steps/doctor-go-mod-utf8-bom__observer/report.cjs"],"observers":["features/steps/doctor-go-mod-utf8-bom__observer/report.cjs"],"checks":[{"name":"good","command":"node -e 'const {assertReports}=require(\"./features/steps/doctor-go-mod-utf8-bom__observer/report.cjs\"); const finding=\"- go.mod: github.com/KogenAI/kogen-old\"; const report=(repo,body)=>({repo,stdout:`# Doctor\\n\\n## Go module paths for ${repo}\\n\\n${body}\\n\\n`}); assertReports({plain:report(\"plain\",finding),bom:report(\"bom\",finding)},finding); console.log(\"accepted both reports\");'","exit":0,"output":"accepted both reports\n"},{"name":"bad","command":"node -e 'const {assertReports}=require(\"./features/steps/doctor-go-mod-utf8-bom__observer/report.cjs\"); const finding=\"- go.mod: github.com/KogenAI/kogen-old\"; const report=(repo,body)=>({repo,stdout:`# Doctor\\n\\n## Go module paths for ${repo}\\n\\n${body}\\n\\n`}); try { assertReports({plain:report(\"plain\",finding),bom:report(\"bom\",\"Clean: no old component paths.\")},finding); } catch (error) { if (error.code !== \"ERR_ASSERTION\") throw error; console.log(\"rejected the missing BOM finding\"); process.exitCode=1; }'","exit":1,"output":"rejected the missing BOM finding\n"}]}
