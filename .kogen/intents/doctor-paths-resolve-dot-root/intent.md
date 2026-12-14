# Resolve dot root before naming repository

Slug: doctor-paths-resolve-dot-root
Model: not applicable — the change is a stateless path computation with no state to model
Acceptance:
- .kogen/intents/doctor-paths-resolve-dot-root/acceptance.feature
- features/steps/doctor-paths-resolve-dot-root__cli.js

The problem: `inspectPaths` in `paths.go:95-97` derives the root repository folder name with `filepath.Base(filepath.Clean(repo))`, which evaluates to `"."` when `repo` is `"."` and therefore misses `componentPaths[name]` at `paths.go:107`. Reproduced with `go test -v . -run TestReproInspectPathsDot`: in a directory named `kogen-doctor` containing `go.mod` with `module example.com/thing`, `inspectPaths(absDir)` returned `(true, [{go.mod example.com/thing}])`, whereas `inspectPaths(".")` inside that directory returned `(true, [])`.

This feature makes `inspectPaths` resolve a relative or `.` root path to an absolute path (using `filepath.Abs`) before it takes `filepath.Base` for the repository folder name, so that `inspectPaths(".")` inside a component directory reports exactly the same root `go.mod` module-path findings as `inspectPaths(absDir)`. `inspectPaths(".")` stays clean inside a component directory declaring its expected module path (`kogen-doctor` declaring `module github.com/KogenWorks/kogen-doctor`) and inside a non-component directory (`my-app` declaring `module example.com/my-app`). Nothing else changes: no new option, fallback or comment.

## Decisions
- `inspectPaths` makes its root absolute with `filepath.Abs` before the existing symlink resolution and before the root folder name is taken, so a `.` or relative root yields the same repository name as the absolute path. (decision: D1, round 1) (evidence: paths.go; scope.go; paths_test.go) (source: request)
- Acceptance reaches the behavior through the real CLI entry point by running the built `kogen-doctor` with `.` as the repository argument and the repository as its working directory, and compares the report's Go module paths section with the run on the absolute path. (decision: D2, round 1) (evidence: checks.go; features/steps/doctor-reports-old-module-paths__cli.js) (source: request)
- Go tests in `paths_test.go` cover `inspectPaths(".")` inside a component directory with a mismatched module path, with the matching module path, and inside a non-component directory. (decision: D3, round 1) (evidence: paths_test.go) (source: request)
- Every check in `.kogen/project.yaml` passes after the change. (decision: D4, round 1) (evidence: .kogen/project.yaml) (source: request)

## Source comparison
- Item 1 (resolve `.`/relative root with `filepath.Abs` before `filepath.Base`): addressed in `paths.go` and by the scenario "Dot root in a component directory reports the same finding as the absolute path".
- Item 2 (component directory with expected module path and non-component directory stay clean with `.`): addressed by the scenarios "Dot root in a component directory with its module path is clean" and "Dot root in a non-component directory is clean".
- Item 3 (automated Go tests for the three cases): addressed under Tests.
- Item 4 (every check passes): addressed by the scenario "Configured checks pass".
- Not wanted (comments, fallbacks, options, anything beyond the outcomes): honored; no settings are added.

## Tests
- `.` root in a component directory with a mismatched module path reports the same finding as the absolute path: add a test in `paths_test.go` that changes into a temporary directory named `kogen-doctor` declaring `module example.com/thing` and compares `inspectPaths(".")` with `inspectPaths(absDir)` (unit)
- `.` root in a component directory with its matching module path stays clean: add a test in `paths_test.go` using `kogen-doctor` declaring `module github.com/KogenWorks/kogen-doctor` (unit)
- `.` root in a non-component directory stays clean: add a test in `paths_test.go` using `my-app` declaring `module example.com/my-app` (unit)
- CLI reports the same module-path findings for `.` and the absolute path: the acceptance scenarios of this Intent (scenario)
- Every configured check passes: the scenario "Configured checks pass" (existing)

## Feasibility
- none
