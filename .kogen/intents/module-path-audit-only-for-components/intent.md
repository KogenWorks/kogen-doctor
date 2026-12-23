# Audit module paths only for Kogen components

Slug: module-path-audit-only-for-components
Model: not applicable — one stateless decision per run about whether a report section is printed
Acceptance:
- .kogen/intents/module-path-audit-only-for-components/acceptance.feature
- features/steps/module-path-audit-only-for-components__cli.js

Doctor is run on any repository, but today every repository with a go.mod gets a `## Go module paths for <repo>` section about the old addresses of Kogen's own components. After this change the section appears only in a repository that has to do with those components. The ten names are the keys of `componentPaths` in `paths.go`; that list does not change.

The section appears when the repository has a go.mod and at least one of these holds:

- a go.mod declares, requires, replaces, excludes or names as a tool a module with one of the ten names as a whole path part, either side of a replace included;
- a Go file imports such a path;
- the folder that holds a go.mod is named like one of the ten, also when that go.mod declares no module.

A local folder target of a replace (a target starting with `.` or `/`) is not a module. A longer name such as `example.com/kogen-loop-tools` is not one of the ten. Files that the audit skips today (private Kogen state, Git-ignored files, symlinks inside the repository) stay skipped and do not bring the section.

In every other repository the report has no such section and does not mention component paths. Where the section appears, its findings, their order, the wording (including `Clean: no old component paths.`) and the exit status stay as they are. No option, flag or setting is added.

`README.md` describes the audit in one sentence, as something for Kogen's own components; the present mention of "the module-path report" goes into that sentence, which still says the audit covers the whole repository. The paragraph with the linked executor, coordinator and Loop revisions is removed, because go.mod is their record.

Six earlier Intents hold one assertion each that this change makes false; their replaced feature and step files are part of this package and change only that assertion.

## Decisions
- The Go module paths section appears only when a go.mod declares, requires, replaces, excludes or names as a tool a module with one of the ten names as a path part, or a Go file imports one, or the folder that holds a go.mod is named like one of them (decision: D1, round 1) (constraint: a local folder target of a replace is not a module) (constraint: a name counts only as a whole path part) (constraint: a repository without go.mod has no section, as today) (evidence: paths.go; checks.go) (source: request)
- In every other repository the report has no such section and does not mention component paths, and the exit status is that of a run without the audit (decision: D2, round 1) (evidence: checks.go) (source: request)
- Where the section appears, its findings, wording and exit status stay as they are (decision: D3, round 1) (evidence: paths.go; checks.go) (source: request)
- The first result of inspectPaths says whether there is a section, and run in checks.go keeps printing the section on that result (decision: D4, round 1) (evidence: paths.go; checks.go; paths_test.go) (source: request)
- README.md describes the audit in one sentence as something for Kogen's own components and no longer lists revision numbers, because go.mod is their record (decision: D5, round 1) (evidence: README.md; go.mod) (source: request)
- Doctor is a tool for any repository, and the audit stays in the program for Kogen's own components (decision: D6, round 1) (assumption: the owner confirms that Doctor is a tool for any repository) (source: request)
- Every earlier clean expectation whose fixture uses none of the ten names becomes an expectation that the report has no section, also in the three earlier Intents the request does not list, and every other earlier assertion stays as strict as it is (decision: D7, round 1) (evidence: .kogen/intents/doctor-paths-quoted-gomod-slashes/acceptance.feature; .kogen/intents/doctor-recognize-stale-canon-imports/acceptance.feature; .kogen/intents/recognize-component-root-before-module-suffix/acceptance.feature) (source: request)

## Source comparison
- Need 1 and 2 (when the section appears, and its absence everywhere else): addressed in D1 and D2; the scenarios use `example.com/shop`, `example.com/kogen-loop-tools`, `example.com/app` and `github.com/KogenAI/kogen-loop`.
- Need 3 (unchanged findings, wording and exit status): addressed in D3; the scenarios use `kogen-loop`, `github.com/KogenWorks/kogen-doctor` and `github.com/old/kogen-loop`, with `Clean: no old component paths.` unchanged.
- Need 4 (README): addressed in D5 and the README scenario.
- Earlier expectations the request lists: changed for doctor-paths-resolve-dot-root (the `my-app` case that listed exactly "none"), doctor-gomod-compact-quoted-directives and doctor-paths-closing-paren-entry-line (only local replacement targets).
- Earlier Intents the request lists that need no change: doctor-go-mod-factored-module, doctor-quoted-local-replace-space, doctor-ignore-private-and-ignored-go-copies and doctor-scan-module-paths-through-root-link. Each of their clean cases declares, replaces or imports a current component path, so the section stays.
- Earlier expectations the request does not list but makes false by the same rule: doctor-paths-quoted-gomod-slashes (an old path only in a comment), doctor-recognize-stale-canon-imports (the `canon-tools` repository) and recognize-component-root-before-module-suffix (the `kogen-loopish` lookalike).

## Tests
- The section decision for an unrelated module, a longer name, a local replace target, and each of module, require, both replace sides, exclude, tool, import and folder name: a new table-driven test of the first result of inspectPaths in paths_directives_test.go (unit)
- Existing inspectPaths cases without any of the ten names expect no section: update "renamed lookalike" in TestInspectPaths and "non-component" in TestInspectPathsDotRoot in paths_test.go, and "old path only in attached comment" and "local targets" in TestInspectPathsDirectives in paths_directives_test.go; their findings stay empty (unit)
- Existing findings, their order and all other clean cases stay as they are: the remaining cases of the inspectPaths tests (existing)
- The report of the built program with and without the section, its exact body and the exit status: the fixture scenarios in acceptance.feature (scenario)
- README.md names Kogen's own components and lists no revision numbers: the README scenario in acceptance.feature (scenario)
- The six replaced earlier scenarios expect no section: the replaced feature and step files of this package (scenario)
- none: the change adds one yes-or-no decision to a scan that already reads each file once; it adds no query, process or external call, so that work cannot grow with the record count

## Feasibility
- none
