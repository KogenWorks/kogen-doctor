# Close Go module blocks on their final entry

Slug: doctor-paths-closing-paren-entry-line
Model: not applicable — block membership is transient within a single local scan, and the scenarios exercise the transition through the report.
Acceptance:
- .kogen/intents/doctor-paths-closing-paren-entry-line/acceptance.feature
- features/steps/doctor-paths-closing-paren-entry-line__cli.js
- features/steps/doctor-paths-closing-paren-entry-line__observer/report.cjs

`inspectPaths` in `paths.go` can leave a directive block open if the last entry ends with `)`, so a later `replace` can be read as a block entry and its old replacement path missed. (evidence: paths.go) Treat the final entry as part of the block, then treat following lines as outside it. Report old component paths on that entry and in subsequent directives. Preserve existing behavior for single-line directives, blocks that close on their own line, and local relative replacement targets.

## Decisions
- This applies to multiline `require`, `replace`, `exclude`, and `tool` blocks and to each of those directive kinds that follows them. Both sides of a `replace` keep their existing old-path checks, and local relative targets stay exempt. (evidence: paths.go; paths_directives_test.go) (source: request)
- Keep the callable contract `inspectPaths(repo string) (bool, []pathFinding)`: the boolean indicates a module scan is present, and findings carry the repository-relative file and old path. Standalone `kogen-doctor <repo-dir>` continues to expose those findings in order on stdout under `## Go module paths for <repo-dir>`. (evidence: paths.go; checks.go; README.md) (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. This fix adds no model calls. (source: request)
- Reusable modules inside a codebase come before extracting a library. No library extraction is needed for this fix. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Doctor runs standalone, without the `kogen` command, and also as part of it. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: the Request's escaped reproduction `require (\n\texample.com/a v1.0.0)\n\nreplace example.com/b => github.com/KogenAI/kogen-canon v0.1.0` is the input of “Reproduce the missed replacement target after a require block”; its expected report shows the finding formerly missed by `inspectPaths` (Wanted 1–2).
- Addressed: the four entry-line closure scenarios cover each named block kind, the old paths on the closing entry, and findings from each named directive after the block (Wanted 1–2).
- Addressed: the same scenarios check single-line directive detection; the standalone-close and relative-target scenarios preserve the two other behaviors in Wanted 3. The scanner's file selection, path classification and report format are outside the change.
- Addressed: the four owner decisions and the Request's exclusions are carried into Decisions. No scope is intentionally omitted, contradicted or superseded. The README's standalone command and configured checks remain in place; no edit to protected configuration or accepted artifacts is needed to implement the fix.

## Tests
- The reported miss and the closing-entry and subsequent-directive findings across all four kinds: add table cases to `TestInspectPathsDirectives` in `paths_directives_test.go` (regression)
- The complete ordered findings and the preservation cases reach the existing report through `kogen-doctor <repo-dir>`: the seven acceptance scenarios (scenario)
- Single-line directives, standalone closing parentheses and local relative replacements retain their existing handling: keep the current `TestInspectPathsDirectives` cases (existing)

## Feasibility
- Go 1.27.2 and configured Node v24.21.0 were available; Cucumber resolved and the existing `TestInspectPathsDirectives` passed. The focused real CLI runs reached the report assertion for both fixtures: the preserved own-line case passed and substituting a current replacement path caused an exact report mismatch. The fixture has no feature files and uses a local `kogen-canon` stub that exits 2, so neither model review calls an executor. (evidence: go.mod; .kogen/project.yaml; canon.go; checks.go)
- The initial scratch control generator rejected a no-op mutation; the corrected generator produced the control diff set. The focused observer checks below returned exit 0 and 1 respectively with the listed outputs.
- evidence: {"id":"paths-report-observer","kind":"observer","inputs":[".kogen/intents/doctor-paths-closing-paren-entry-line/acceptance.feature"],"observers":["features/steps/doctor-paths-closing-paren-entry-line__cli.js","features/steps/doctor-paths-closing-paren-entry-line__observer/report.cjs"],"checks":[{"name":"good","command":"out=$(mktemp -d) || exit 3; trap 'rm -rf \"$out\"' EXIT; feature=.kogen/intents/doctor-paths-closing-paren-entry-line/acceptance.feature; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^A closing parenthesis on its own line still ends the block$' \"$feature\" > \"$out/log\" 2>&1; rc=$?; if [ \"$rc\" -ne 0 ]; then cat \"$out/log\"; exit 3; fi; grep -Fx '1 scenario (1 passed)' \"$out/log\"","exit":0,"output":"1 scenario (1 passed)\n"},{"name":"bad","command":"out=$(mktemp -d) || exit 3; trap 'rm -rf \"$out\"' EXIT; feature=.kogen/intents/doctor-paths-closing-paren-entry-line/acceptance.feature; sed 's@replace example.com/b => github.com/KogenAI/kogen-canon v0.1.0@replace example.com/b => github.com/KogenWorks/kogen-canon v0.1.0@' \"$feature\" > \"$out/bad.feature\" || exit 3; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^A closing parenthesis on its own line still ends the block$' \"$out/bad.feature\" > \"$out/log\" 2>&1; rc=$?; if [ \"$rc\" -ne 1 ] || ! grep -Fq 'AssertionError [ERR_ASSERTION]: Go module paths section: got ' \"$out/log\"; then cat \"$out/log\"; exit 3; fi; grep -Fx '1 scenario (1 failed)' \"$out/log\" || exit 3; exit \"$rc\"","exit":1,"output":"1 scenario (1 failed)\n"}]}
