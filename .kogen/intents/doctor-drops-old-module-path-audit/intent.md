# Drop the old module path audit from Doctor

Slug: doctor-drops-old-module-path-audit
Model: not applicable — the change removes a stateless search and adds no state
Acceptance:
- .kogen/intents/doctor-drops-old-module-path-audit/acceptance.feature
- features/steps/doctor-drops-old-module-path-audit__cli.js

Doctor no longer looks for old module paths of Kogen components in go.mod files and Go imports. The report has no section on Go module paths in any repository, and an old path does not change the exit status. With such a path and one passing check the last line of the report is `passed 1 of 1`; with one failing check the line above the last one is `Exit status 1: failed checks (1)`.

Build deletes paths.go, module_path.go, paths_test.go, paths_bom_test.go, paths_directives_test.go and module_path_test.go. In checks.go it removes the call of the search, the rendering of its section, the parameter of `exitCauses` for old paths and the cause "old module paths". In checks_test.go, TestExitCauses loses its two cases with old paths and the field that only they use, and TestScopedRunKeepsWholeRepositoryChecks loses its go.mod and the assertion on the old path; its other assertions stay. In README.md the sentence on the module-path report and the words on an old module path under status 1 go.

Everything else stays as it is: declared checks, kogen-canon, both model reviews, the other causes of status 1 and the last line of the report. Nothing replaces the search, and no option or setting is added.

The reference implementation in controls.json contains only the three edited files; Build also makes the deletions named here.

The earlier Intent doctor-exit-status-reflects-findings stays. Its feature file is replaced in this package: it loses the scenario "Old module paths are named with their number" and, in the README scenario, the words "module path".

The following 22 Intents test only the removed search. Build deletes their files.

This change retires .kogen/intents/doctor-go-mod-compact-quoted-module/acceptance.feature.
This change retires .kogen/intents/doctor-go-mod-compact-quoted-module/controls.json.
This change retires .kogen/intents/doctor-go-mod-compact-quoted-module/intent.md.
This change retires features/steps/doctor-go-mod-compact-quoted-module__driver/main.go.txt.
This change retires features/steps/doctor-go-mod-compact-quoted-module__driver/observe.cjs.
This change retires features/steps/doctor-go-mod-compact-quoted-module__parser.js.
This change retires .kogen/intents/doctor-go-mod-factored-module/acceptance.feature.
This change retires .kogen/intents/doctor-go-mod-factored-module/controls.json.
This change retires .kogen/intents/doctor-go-mod-factored-module/intent.md.
This change retires features/steps/doctor-go-mod-factored-module__cli.js.
This change retires .kogen/intents/doctor-go-mod-utf8-bom/acceptance.feature.
This change retires .kogen/intents/doctor-go-mod-utf8-bom/controls.json.
This change retires .kogen/intents/doctor-go-mod-utf8-bom/intent.md.
This change retires features/steps/doctor-go-mod-utf8-bom__cli.js.
This change retires features/steps/doctor-go-mod-utf8-bom__observer/report.cjs.
This change retires features/steps/doctor-go-mod-utf8-bom__parser/main.go.txt.
This change retires .kogen/intents/doctor-gomod-compact-quoted-directives/acceptance.feature.
This change retires .kogen/intents/doctor-gomod-compact-quoted-directives/controls.json.
This change retires .kogen/intents/doctor-gomod-compact-quoted-directives/intent.md.
This change retires features/steps/doctor-gomod-compact-quoted-directives__cli.js.
This change retires .kogen/intents/doctor-gomod-quoted-path-adjacent-version/acceptance.feature.
This change retires .kogen/intents/doctor-gomod-quoted-path-adjacent-version/controls.json.
This change retires .kogen/intents/doctor-gomod-quoted-path-adjacent-version/intent.md.
This change retires features/steps/doctor-gomod-quoted-path-adjacent-version__cli.js.
This change retires .kogen/intents/doctor-ignore-private-and-ignored-go-copies/acceptance.feature.
This change retires .kogen/intents/doctor-ignore-private-and-ignored-go-copies/controls.json.
This change retires .kogen/intents/doctor-ignore-private-and-ignored-go-copies/intent.md.
This change retires features/steps/doctor-ignore-private-and-ignored-go-copies__cli.js.
This change retires .kogen/intents/doctor-paths-closing-paren-entry-line/acceptance.feature.
This change retires .kogen/intents/doctor-paths-closing-paren-entry-line/controls.json.
This change retires .kogen/intents/doctor-paths-closing-paren-entry-line/intent.md.
This change retires features/steps/doctor-paths-closing-paren-entry-line__cli.js.
This change retires features/steps/doctor-paths-closing-paren-entry-line__observer/report.cjs.
This change retires .kogen/intents/doctor-paths-flag-old-gomod-exclude/acceptance.feature.
This change retires .kogen/intents/doctor-paths-flag-old-gomod-exclude/controls.json.
This change retires .kogen/intents/doctor-paths-flag-old-gomod-exclude/intent.md.
This change retires features/steps/doctor-paths-flag-old-gomod-exclude__cli.js.
This change retires .kogen/intents/doctor-paths-flag-old-gomod-require/acceptance.feature.
This change retires .kogen/intents/doctor-paths-flag-old-gomod-require/controls.json.
This change retires .kogen/intents/doctor-paths-flag-old-gomod-require/intent.md.
This change retires features/steps/doctor-paths-flag-old-gomod-require__cli.js.
This change retires .kogen/intents/doctor-paths-gomod-compact-parens/acceptance.feature.
This change retires .kogen/intents/doctor-paths-gomod-compact-parens/controls.json.
This change retires .kogen/intents/doctor-paths-gomod-compact-parens/intent.md.
This change retires features/steps/doctor-paths-gomod-compact-parens__cli.js.
This change retires .kogen/intents/doctor-paths-gomod-module-inline-comment/acceptance.feature.
This change retires .kogen/intents/doctor-paths-gomod-module-inline-comment/controls.json.
This change retires .kogen/intents/doctor-paths-gomod-module-inline-comment/intent.md.
This change retires features/steps/doctor-paths-gomod-module-inline-comment__cli.js.
This change retires .kogen/intents/doctor-paths-gomod-replace-compact-arrow/acceptance.feature.
This change retires .kogen/intents/doctor-paths-gomod-replace-compact-arrow/controls.json.
This change retires .kogen/intents/doctor-paths-gomod-replace-compact-arrow/intent.md.
This change retires features/steps/doctor-paths-gomod-replace-compact-arrow__cli.js.
This change retires .kogen/intents/doctor-paths-gomod-tool-directive/acceptance.feature.
This change retires .kogen/intents/doctor-paths-gomod-tool-directive/controls.json.
This change retires .kogen/intents/doctor-paths-gomod-tool-directive/intent.md.
This change retires features/steps/doctor-paths-gomod-tool-directive__cli.js.
This change retires .kogen/intents/doctor-paths-quoted-gomod-slashes/acceptance.feature.
This change retires .kogen/intents/doctor-paths-quoted-gomod-slashes/controls.json.
This change retires .kogen/intents/doctor-paths-quoted-gomod-slashes/intent.md.
This change retires features/steps/doctor-paths-quoted-gomod-slashes__cli.js.
This change retires .kogen/intents/doctor-paths-resolve-dot-root/acceptance.feature.
This change retires .kogen/intents/doctor-paths-resolve-dot-root/controls.json.
This change retires .kogen/intents/doctor-paths-resolve-dot-root/intent.md.
This change retires features/steps/doctor-paths-resolve-dot-root__cli.js.
This change retires .kogen/intents/doctor-paths-subpackage-named-kogen-canon/acceptance.feature.
This change retires .kogen/intents/doctor-paths-subpackage-named-kogen-canon/controls.json.
This change retires .kogen/intents/doctor-paths-subpackage-named-kogen-canon/intent.md.
This change retires features/steps/doctor-paths-subpackage-named-kogen-canon__cli.js.
This change retires .kogen/intents/doctor-quoted-local-replace-space/acceptance.feature.
This change retires .kogen/intents/doctor-quoted-local-replace-space/controls.json.
This change retires .kogen/intents/doctor-quoted-local-replace-space/intent.md.
This change retires features/steps/doctor-quoted-local-replace-space__cli.js.
This change retires .kogen/intents/doctor-recognize-stale-canon-imports/acceptance.feature.
This change retires .kogen/intents/doctor-recognize-stale-canon-imports/controls.json.
This change retires .kogen/intents/doctor-recognize-stale-canon-imports/intent.md.
This change retires features/steps/doctor-recognize-stale-canon-imports__cli.js.
This change retires .kogen/intents/doctor-reports-old-module-paths/acceptance.feature.
This change retires .kogen/intents/doctor-reports-old-module-paths/controls.json.
This change retires .kogen/intents/doctor-reports-old-module-paths/intent.md.
This change retires features/steps/doctor-reports-old-module-paths__cli.js.
This change retires .kogen/intents/doctor-scan-module-paths-through-root-link/acceptance.feature.
This change retires .kogen/intents/doctor-scan-module-paths-through-root-link/controls.json.
This change retires .kogen/intents/doctor-scan-module-paths-through-root-link/intent.md.
This change retires features/steps/doctor-scan-module-paths-through-root-link__cli.js.
This change retires .kogen/intents/module-path-audit-only-for-components/acceptance.feature.
This change retires .kogen/intents/module-path-audit-only-for-components/controls.json.
This change retires .kogen/intents/module-path-audit-only-for-components/intent.md.
This change retires .kogen/intents/module-path-audit-only-for-components/protected-changes.json.
This change retires features/steps/module-path-audit-only-for-components__cli.js.
This change retires .kogen/intents/recognize-component-root-before-module-suffix/acceptance.feature.
This change retires .kogen/intents/recognize-component-root-before-module-suffix/controls.json.
This change retires .kogen/intents/recognize-component-root-before-module-suffix/intent.md.
This change retires features/steps/recognize-component-root-before-module-suffix__cli.js.

## Decisions
- Doctor no longer looks for old module paths: the report has no section on Go module paths in any repository, and an old path does not change the exit status (evidence: checks.go; paths.go) (source: request)
- The search is deleted with its files and tests, and nothing else in the program uses it (evidence: paths.go; module_path.go; checks.go) (source: request)
- The other causes of status 1 keep their names, numbers and order, and the `passed N of M` line is the last line of every report (evidence: checks.go) (source: request)
- The shared file walker stays unchanged, because both model reviews use it (evidence: scope.go; review.go; canon.go) (source: request)
- In doctor-exit-status-reflects-findings only the feature file changes, as the request says; the step definition that writes a go.mod stays there unused (evidence: features/steps/doctor-exit-status-reflects-findings__cli.js) (source: request)

## Source comparison
- Needs 1 to 4: addressed in the prose and the Decisions.
- Acceptance items 1 and 2: addressed by the two scenarios, with the literals `passed 1 of 1` and `Exit status 1: failed checks (1)` unchanged.
- Acceptance item 3: only the absence of removed text, so it is a one-time proof.
- Acceptance item 4: the configured checks of the project decide it.
- Superseded: the old module path cause and the Go module paths section that doctor-exit-status-reflects-findings describes in its prose. That prose stays as the record of the earlier change.

## Tests
- An old module path changes neither the exit status nor the report, and a failing check beside it is the only named cause: acceptance.feature (scenario)
- The other causes of status 1 keep their names and numbers: TestExitCauses in checks_test.go without its two old-path cases (unit)
- A run on selected paths still runs the checks and kogen-canon on the whole repository: TestScopedRunKeepsWholeRepositoryChecks in checks_test.go without its go.mod and the old-path assertion (integration)
- The README lists the three statuses: the changed README scenario of doctor-exit-status-reflects-findings (scenario)
- Declared checks, kogen-canon and both model reviews are unchanged: the remaining Go tests (existing)

## One-time proofs
- README.md does not mention module paths: `! grep -qiE 'module[- ]path' README.md`
- The six files of the search are deleted: `for f in paths.go module_path.go paths_test.go paths_bom_test.go paths_directives_test.go module_path_test.go; do test ! -e "$f" || exit 1; done`
- The Go code does not name the search or its cause: `! grep -nE 'oldPaths|old module paths|inspectPaths|renderPaths|modulePath' *.go`
- The files of the 22 retired Intents are deleted: `! find .kogen/intents features/steps -type f | grep -E '/(doctor-go-mod-compact-quoted-module|doctor-go-mod-factored-module|doctor-go-mod-utf8-bom|doctor-gomod-compact-quoted-directives|doctor-gomod-quoted-path-adjacent-version|doctor-ignore-private-and-ignored-go-copies|doctor-paths-closing-paren-entry-line|doctor-paths-flag-old-gomod-exclude|doctor-paths-flag-old-gomod-require|doctor-paths-gomod-compact-parens|doctor-paths-gomod-module-inline-comment|doctor-paths-gomod-replace-compact-arrow|doctor-paths-gomod-tool-directive|doctor-paths-quoted-gomod-slashes|doctor-paths-resolve-dot-root|doctor-paths-subpackage-named-kogen-canon|doctor-quoted-local-replace-space|doctor-recognize-stale-canon-imports|doctor-reports-old-module-paths|doctor-scan-module-paths-through-root-link|module-path-audit-only-for-components|recognize-component-root-before-module-suffix)(/|__)'`

## Feasibility
- none
