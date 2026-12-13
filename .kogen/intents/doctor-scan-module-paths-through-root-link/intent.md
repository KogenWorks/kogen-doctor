# Scan module paths through a symlinked root

Slug: doctor-scan-module-paths-through-root-link
Model: not applicable — the Go module path report is a one-shot read of a repository tree with no state transitions
Acceptance:
- .kogen/intents/doctor-scan-module-paths-through-root-link/acceptance.feature
- features/steps/doctor-scan-module-paths-through-root-link__cli.js

When the repository argument of `kogen-doctor <repo-dir> [<path>...] [--out <file>]` is a symlink to the repository, the report's Go module paths section is the one the physical root gets: the same stale imports and stale module declarations, including nested modules such as `cli/go.mod`, under the same repository-relative names, with the same stale-path failure behavior. A repository whose Go module uses only current paths gets the same clean section; a repository without a Go module gets no module section. Selecting one file for model review never narrows this repository-wide report. Today a symlinked root makes the module walk see nothing, so the whole section is silently omitted although the declared project check still runs.

Only the supplied root is resolved for this purpose. Symlinked files and directories inside the repository are never followed to inspect other content, and `.git` stays excluded. Canon, model inputs, review roles, integration and phase behavior are unchanged. The change adds no comments, fallbacks, options or settings.

The new acceptance driver disables the Cucumber timeout explicitly with `{timeout: -1}` on every step registration and hook and has no scenario deadlines, child process timeouts, kill timers, command or wrapper deadlines, or capped retries; existing acceptance drivers are not edited.

## Decisions
- The module path report resolves the supplied repository root once, then walks that physical root, so a symlinked root reports exactly what the physical root reports: stale imports and module declarations, nested modules such as cli/go.mod, repository-relative names, and the existing exit behavior for stale paths. (constraint: no comments, fallbacks or options) (constraint: reported names stay repository-relative and slash-separated) (evidence: paths.go; checks.go; scope.go) (source: request)
- A module using only current paths gets the same clean section through the symlink; no module means no module section; selecting one file for model review never narrows this repository-wide report. (constraint: the report always covers the whole repository whatever paths are selected) (evidence: checks.go; README.md) (source: request)
- Resolve only the supplied root for this purpose. Never follow symlinked files or directories inside the repository to inspect other content, and keep .git excluded. Only regular files and real directories under the physical root are inspected; at HEAD a symlinked go.mod or .go file is read through its target, and that stops. (constraint: never follow symlinked files or directories inside the repository) (constraint: .git stays excluded) (evidence: paths.go) (source: request)
- The section heading keeps naming the repository argument as supplied, and the root module's component name comes from the physical folder name, as for the physical root. (evidence: paths.go; checks.go) (assumption: The request says reported paths keep their form and the section matches the physical root; keeping the supplied argument in the heading and the physical folder name for the root module is the reading chosen here.) (source: request)
- The change is confined to Doctor's Go path report; Canon, model inputs, review roles, integration and phase behavior stay unchanged, and configured checks still run as before. (decision: D5, round 1) (constraint: no change outside the Go module path report) (evidence: checks.go; scope.go; model_review.go) (source: request)
- The new acceptance driver registers every step and hook, asynchronous or not, with {timeout: -1} and sets no default timeout; it uses no scenario deadlines, child process timeouts, kill timers, command or wrapper deadlines or capped retries in fixture preparation, execution or teardown, and existing drivers are preserved unedited. No hard limits on time, size or tries anywhere in Kogen; only soft targets. (decision: D6, round 1) (constraint: completion or an actual failure decides the result) (evidence: features/steps/doctor-symlinked-root-review-parity__cli.js; .kogen/project.yaml) (source: request)
- Acceptance runs the built doctor offline on isolated temporary repositories with a physical root and a symlink to it, a PATH of /usr/bin:/bin and a temporary HOME, so no model and no kogen-canon is reached; the clean cases compare exit codes between roots instead of asserting zero, because a fixture without a review role already exits 1 at HEAD. (decision: D7, round 1) (constraint: exit codes of the symlink run equal the physical run) (evidence: checks.go; features/steps/doctor-reports-old-module-paths__cli.js) (assumption: Exit code 1 for a clean fixture without a review role is observed at HEAD behavior, kept unchanged.) (source: request)
- The module path report resolves the supplied repository root once, then walks that physical root, so a symlinked root reports exactly what the physical root reports. (decision: D1, round 1) (constraint: no comments, fallbacks or options) (constraint: reported names stay repository-relative) (evidence: paths.go; checks.go; scope.go) (source: request)
- Only regular files and real directories under the physical root are inspected; symlinked files and directories inside the repository are never followed and .git stays excluded. (decision: D2, round 1) (constraint: never follow symlinked files or directories inside the repository) (constraint: .git stays excluded) (evidence: paths.go) (source: request)
- The module report stays repository-wide: selecting one file for model review never narrows it, no module means no section, and current-path modules get the same clean section. (decision: D3, round 1) (evidence: checks.go; README.md) (source: request)
- The new acceptance driver registers every step and hook with {timeout: -1}, with no deadlines, timers or capped retries; existing drivers are not edited. (decision: D4, round 1) (evidence: features/steps/doctor-symlinked-root-review-parity__cli.js; .kogen/project.yaml) (source: request)

## Source comparison
- Addressed: stale import in nested cli/go.mod reported through the symlink like the physical root — scenario "A stale import in a nested module is reported through the symlink".
- Addressed: stale module declarations (nested and root) — scenario "Stale module declarations are reported through the symlink".
- Addressed: README.md as the only review selection does not narrow the report — scenario "Selecting one file for model review does not narrow the module report".
- Addressed: current-path module gets the same clean section — scenario "A module using only current paths gets the same clean section"; no module means no section — scenario "A repository without a Go module has no module section through either root".
- Addressed: declared project check runs through both roots — the "every run ran the declared check" step of each scenario.
- Addressed: symlinks inside the repository are not followed and .git stays excluded — scenario "Symlinks inside the repository and the Git folder are not inspected".
- Addressed: offline isolated physical and symlinked roots, and the {timeout: -1} driver rules — the new step file.
- Kept unchanged: Canon, model inputs, review roles, integration, phase behavior, existing acceptance drivers, Room decisions on standalone Doctor, modules before libraries, no AGENTS.md or GEMINI.md, and no hard limits.
- Not wanted, honoured: no comments, no fallbacks, no options, nothing beyond the outcomes above.

## Tests
- A symlinked root reports stale imports and nested stale module declarations like the physical root, with the same exit behavior: scenarios through the built CLI (scenario)
- Selecting README.md for review does not narrow the module report: scenario through the built CLI (scenario)
- A current-path module gets the same clean section and a repository without a Go module gets none: scenarios through the built CLI (scenario)
- Symlinked files and directories inside the repository are not inspected and .git stays excluded: scenario through the built CLI (scenario)
- inspectPaths on a symlinked root returns the physical root's result, and skips a symlinked go.mod or Go source inside the repository: unit test in paths_test.go with a symlinked temporary repository (regression)
- Existing module path rules keep working: TestInspectPaths, TestOldImport, TestModuleInRenamedCheckout, TestCanonSubmoduleDeclarations in paths_test.go (existing)
- none: the module path report is a local file walk with no database queries or external calls, so its work cannot grow queries or calls with the record count

## Feasibility
- none
