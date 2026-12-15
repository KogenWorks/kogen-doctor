# Recognize Canon-named component subpackages

Slug: doctor-paths-subpackage-named-kogen-canon
Model: not applicable — path classification is read-only and has no persistent state.
Acceptance:
- .kogen/intents/doctor-paths-subpackage-named-kogen-canon/acceptance.feature
- features/steps/doctor-paths-subpackage-named-kogen-canon__cli.js

`inspectPaths` must report zero findings for Go imports of a subpackage named `kogen-canon` under a current Kogen component module. For imports, the first recognized component segment determines the root; a later Canon-named package does not replace that root. Old Canon roots and their subpackages are still reported. The fix does not relax `go.mod` declaration checks: an old Canon prefix or wrong component root is still reported, and the current Canon root and its subpackages remain valid in the appropriate checkout.

## Decisions
- Replace Canon-first precedence for Go source imports with classification by the first recognized component root. A `kogen-canon` subpackage under a current component produces zero findings; an import rooted at an old `kogen-canon` module still produces a finding for the full path. (evidence: paths.go; paths_test.go) (source: request)
- The current Canon root is `github.com/KogenWorks/kogen-canon`. Preserve the separate module declaration checks for old Canon prefixes and mismatched checkout roots, and leave other `go.mod` directives unchanged. (evidence: paths.go; paths_test.go) (source: request)
- Keep `inspectPaths(repo string) (bool, []pathFinding)` and its module-scan indicator and ordered repository-relative file/path findings. Standalone `kogen-doctor <repo-dir>` still writes `## Go module paths for <repo-dir>` on stdout with `Clean: no old component paths.` or the ordered `- <file>: <path>` lines. With other checks isolated, zero findings give exit 0 and any finding gives exit 1. (evidence: paths.go; checks.go; README.md) (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)
- Doctor's review model is a role in the repository's lineup. (source: request)
- Doctor runs standalone, without the `kogen` command, and also as part of it. (source: request)
- Doctor uses kogen-canon: it runs canon's coded checks and has a model review the code against canon's written rules. The Factory runs it weekly on every repository; "weekly" is a Factory schedule, not product wording. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: Wanted 1 and the reported `a.go` false positive on `2419256` are exercised by “A Canon-named subpackage under a current component is not stale.” It includes both supplied imports, `github.com/KogenAI/kogen-build/internal/kogen-canon` and `github.com/KogenWorks/kogen-doctor/internal/kogen-canon`, with an exact clean report.
- Addressed: Wanted 2 is exercised by “Old Canon import roots and their subpackages are still reported,” with exact `a.go` findings for `github.com/KogenAI/kogen-canon`, `github.com/KogenAI/kogen-canon/pkg`, and `github.com/old/kogen-canon`.
- Addressed: Wanted 3 is exercised by the declaration scenarios: an old Canon prefix, the reproducing import path used instead as a declaration, a wrong checkout root, and the accepted `github.com/KogenWorks/kogen-canon` root and subpackage. The clean scenario also accepts imports from current Canon itself.
- Superseded: `TestOldImport` in `paths_test.go` expects a Canon-named subpackage of current Doctor to be stale. Only that expectation conflicts with Wanted 1; the prior stale sibling import and module declaration behavior still applies.
- Omitted as requested: comments, fallbacks, options, and unrelated changes. The seven owner decisions are carried under Decisions; there is no change to model routing, scheduling, signing, CLI integration, or protected project configuration.

## Tests
- Current component imports with a Canon-named subpackage no longer produce findings: add a focused `inspectPaths` fixture regression in `paths_test.go` and update the conflicting `TestOldImport` expectation (regression)
- Stale Canon roots and their subpackages are reported, and current Canon imports stay clean: retain the applicable preserved cases in `TestOldImport` in `paths_test.go` (existing)
- Module declarations still enforce old Canon prefixes and the checkout's root: retain `TestCanonSubmoduleDeclarations` and `TestOtherComponentDeclaringCanonModule` in `paths_test.go` (existing)
- All named imports and declaration cases appear in the existing Go module paths section with their corresponding exit status: the six acceptance scenarios through the built `kogen-doctor <repo-dir>` (scenario)
- none: This change classifies paths already scanned from local files; it adds no data-store queries or external-service work as import counts grow.

## Feasibility
- Go 1.27.2 and Node v24.21.0 were available; the baseline `go test -run '^TestInspectPaths' .` passed. The correct and wrong control patches were generated from the checkout; they are proof overlays, not production edits.
- The CLI fixtures have no feature files, use a valid review-role configuration, and put a local `kogen-canon` stub returning exit 2 on PATH. This keeps both model reviews off the network without changing Doctor. The observer accepted all three expected stale findings and rejected the altered fixture when one finding was missing.
- evidence: {"id":"paths-report-observer","kind":"observer","inputs":[".kogen/intents/doctor-paths-subpackage-named-kogen-canon/acceptance.feature"],"observers":["features/steps/doctor-paths-subpackage-named-kogen-canon__cli.js"],"checks":[{"name":"good","command":"out=$(mktemp -d) || exit 3; trap 'rm -rf \"$out\"' EXIT; feature=.kogen/intents/doctor-paths-subpackage-named-kogen-canon/acceptance.feature; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Old Canon import roots and their subpackages are still reported$' \"$feature\" > \"$out/log\" 2>&1; rc=$?; if [ \"$rc\" -ne 0 ]; then cat \"$out/log\"; exit 3; fi; grep -Fx '1 scenario (1 passed)' \"$out/log\"","exit":0,"output":"1 scenario (1 passed)\n"},{"name":"bad","command":"out=$(mktemp -d) || exit 3; trap 'rm -rf \"$out\"' EXIT; feature=.kogen/intents/doctor-paths-subpackage-named-kogen-canon/acceptance.feature; sed 's@_ \"github.com/old/kogen-canon\"@_ \"github.com/KogenWorks/kogen-canon\"@' \"$feature\" > \"$out/bad.feature\" || exit 3; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Old Canon import roots and their subpackages are still reported$' \"$out/bad.feature\" > \"$out/log\" 2>&1; rc=$?; if [ \"$rc\" -ne 1 ] || ! grep -Fq 'AssertionError [ERR_ASSERTION]: Go module paths got ' \"$out/log\"; then cat \"$out/log\"; exit 3; fi; grep -Fx '1 scenario (1 failed)' \"$out/log\" || exit 3; exit \"$rc\"","exit":1,"output":"1 scenario (1 failed)\n"}]}
