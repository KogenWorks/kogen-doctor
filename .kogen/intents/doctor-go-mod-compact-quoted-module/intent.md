# Parse compact quoted Go module declarations

Slug: doctor-go-mod-compact-quoted-module
Model: not applicable — parsing a string into a module path has no persistent state or transitions to model.
Acceptance:
- .kogen/intents/doctor-go-mod-compact-quoted-module/acceptance.feature
- features/steps/doctor-go-mod-compact-quoted-module__parser.js
- features/steps/doctor-go-mod-compact-quoted-module__driver/main.go.txt
- features/steps/doctor-go-mod-compact-quoted-module__driver/observe.cjs

`modulePath(data string) string` accepts go.mod text and returns the module path. Recognize `module` immediately followed by either an opening double quote or an opening raw backtick, with no intervening whitespace. Return the path without its quotes. This replaces the current rejection of those two forms at the keyword boundary (evidence: module_path.go). An identifier that merely starts with `module` is not a declaration; when the input contains only such an identifier and no module declaration, return an empty string. Preserve the results for spaced, factored, BOM-prefixed, and commented declarations. Do not change the surrounding module-path scan, classification, or report contract (evidence: paths.go; README.md).

## Decisions
- [kogen-doctor] Doctor runs standalone and as part of kogen: Doctor runs standalone, without the `kogen` command, and also as part of it. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files: No AGENTS.md or GEMINI.md files. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: wanted 1 and the input in the reported `go test -v -run ^TestReproCompactModulePath$ .` failure are carried by “Read a compact double-quoted module path” and “Read a compact backtick-quoted module path.” The double-quoted scenario uses the exact reproduced input, including its terminating newline. The scenarios invoke the actual `modulePath` parser and assert its exact result.
- Superseded: the baseline's empty result for a compact quoted declaration is replaced by the unquoted path, not by accepting arbitrary suffixes on the keyword (request problem statement; parser contract above).
- Addressed: wanted 2's supplied longer identifier is tested in “Ignore a longer identifier starting with module,” which requires an empty result. Wanted 3 is carried by the four preservation scenarios for spaced, factored, BOM-prefixed, and commented inputs.
- Addressed: all four owner decisions and all not-wanted exclusions remain in Decisions. The parser fix requires no protected configuration or entry-point changes. No requested behavior is omitted or conflicts with the contract.

## Tests
- Compact double-quoted and raw-backtick module declarations return the unquoted path: add both cases to focused `modulePath` regression coverage in `module_path_test.go` (evidence: module_path_test.go) (regression)
- Identifiers that merely start with `module` remain ignored: include the counterexample in the `modulePath` table and retain the exact-empty-result parser scenario (evidence: module_path.go; module_path_test.go) (unit)
- Spaced declarations parse unchanged: use the spaced declaration parser scenario (scenario)
- Factored declarations parse unchanged: retain `TestInspectFactoredModules` alongside the factored parser scenario (evidence: module_path_test.go) (existing)
- BOM-prefixed declarations parse unchanged: retain `TestModulePathBOM` alongside the BOM-prefixed parser scenario (evidence: module_path_test.go) (existing)
- Comments do not change the module path: use the commented declaration parser scenario (scenario)

Run `make check` and the configured acceptance without changing the existing checks (evidence: README.md; Makefile; scripts/check-commands.txt; .kogen/project.yaml).

## Feasibility
- Go 1.27.2 and Node 24.21.0 are available, with the configured Cucumber runner (probe: exit 0, 0.3 s). The scenarios send UTF-8 go.mod text with a final newline through the driver's sole argument. The observation is exact UTF-8 stdout from `go run module_path.go main.go <text>` in an isolated temp directory; build or process failure is not a parser result.
- `TestModulePathBOM` and `TestInspectFactoredModules` passed on the unchanged tree (probe: exit 0, 267.1 s). The selected double-quoted scenario ran and reached its assertion on the unchanged parser: `modulePath got "", want "example.com/app"` (probe: exit 1, 81.6 s).
- Generated proof-only parser overlays in a scratch copy (probe: exit 0, 0.9 s).
- evidence: {"id":"parser-observer","kind":"observer","inputs":["module_path.go","features/steps/doctor-go-mod-compact-quoted-module__driver/main.go.txt","features/steps/doctor-go-mod-compact-quoted-module__driver/observe.cjs"],"observers":["features/steps/doctor-go-mod-compact-quoted-module__driver/observe.cjs"],"checks":[{"name":"good","command":"node -e 'const {parseModulePath,assertModulePath}=require(\"./features/steps/doctor-go-mod-compact-quoted-module__driver/observe.cjs\"); assertModulePath(parseModulePath(\"module example.com/app\\n\"),\"example.com/app\"); console.log(\"accepted exact module path\");'","exit":0,"output":"accepted exact module path\n"},{"name":"bad","command":"node -e 'const {parseModulePath,assertModulePath}=require(\"./features/steps/doctor-go-mod-compact-quoted-module__driver/observe.cjs\"); const got=parseModulePath(\"module example.com/other\\n\"); try { assertModulePath(got,\"example.com/app\"); } catch (error) { if (error.code !== \"ERR_ASSERTION\" || got !== \"example.com/other\") throw error; console.log(error.message); process.exitCode=1; }'","exit":1,"output":"modulePath got \"example.com/other\", want \"example.com/app\"\n+ actual - expected\n\n+ 'example.com/other'\n- 'example.com/app'\n               ^\n\n"}]}
