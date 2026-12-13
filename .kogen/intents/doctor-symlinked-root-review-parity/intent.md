# Review a symlinked root like the physical root

Slug: doctor-symlinked-root-review-parity
Model: not applicable — doctor is a one-shot read and report; selecting review input is a pure filter over files with no state transitions
Acceptance:
- .kogen/intents/doctor-symlinked-root-review-parity/acceptance.feature
- features/steps/doctor-symlinked-root-review-parity__cli.js

When the repository argument of `kogen-doctor <repo-dir> [<path>...] [--out <file>]` is a symlink to the repository, doctor's two model reviews (the Room principles review of feature files and the canon code review of source files) send the same allowed feature files and source files as they send for the physical root, each file once, under the same relative paths. This holds for a whole-repository run and for a run scoped with paths. Today a symlinked root makes both reviews walk nothing: no feature files, no source files and no error.

The physical repository boundary is preserved: the reviews do not follow symlinks inside the repository, and a named path that escapes the repository through a symlink is rejected with exit code 2 naming the path, before any model request. The reviews also ignore private settings: nothing under `.kogen/local` is sent to the model. Configured checks, canon commands, report sections and exit codes behave as for the physical root. The change adds no comments, fallbacks, options or settings.

## Decisions
- Both model reviews walk the physical repository root: a repository argument that is a symlink to the repository is resolved first, so the principles review and the code review see the same allowed feature files and source files as the physical root. (decision: D1, round 1) (constraint: no comments, fallbacks or options) (constraint: features and source files are each sent once) (evidence: scope.go; review.go; canon.go) (source: request)
- Every allowed file is sent once, under the same relative path (relative to the physical root, slash-separated) whether the run starts from the symlink or the physical root, and whether scoped paths are typed relative, absolute under the symlink or absolute under the physical root. (decision: D2, round 1) (constraint: a file appearing twice or under a different relative path is wrong) (evidence: scope.go; review.go; canon.go) (source: request)
- Private settings are the repository's `.kogen/local` folder (its files are never committed): the reviews never send anything under it, in whole-repository and scoped runs alike, through the symlink and the physical root. (decision: D3, round 1) (constraint: applies even when a scoped path names `.kogen` or a parent of `.kogen/local`) (evidence: README.md; model_review.go; .gitignore) (assumption: The request does not define 'private settings'; reading them as `.kogen/local` is an assumption the user must confirm.) (source: request)
- The physical repository boundary holds: symlinks inside the repository are not followed by the reviews, and a named path that resolves outside the physical repository (for example through an in-repository symlink) is rejected with one stderr line naming the path as typed, exit code 2, before any check or model request. This already holds at HEAD and stays. (decision: D4, round 1) (constraint: no model request for a rejected path) (evidence: scope.go; scope_test.go; checks.go) (source: request)
- Configured checks, canon commands, the report sections and exit codes behave exactly as for the physical root; only what the reviews send changes. The Go module path report is not part of this request and is left unchanged. (decision: D5, round 1) (constraint: no change outside review input selection beyond the private-settings exclusion) (evidence: checks.go; paths.go) (assumption: The module path report also walks the repository argument unresolved; the request names only reviews, so it is left unchanged.) (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. Doctor adds no cap on files: each review stays one model request however many files are selected. (decision: D6, round 1) (constraint: request count stays within the same bound for 10 and 100 files) (evidence: review.go; canon.go) (assumption: No tracked file states the owner decision; it is taken from the request.) (source: request)
- Acceptance runs the built doctor against a temporary repository with a symlink to it, a fake kogen-canon on PATH and a fake Claude Code installed in a temporary HOME (kogen-executor's offline seam, with KOGEN_CLAUDE_CODE_URL pointing at an unused local address), so no live model is called. The seam name and runtime location are literals chosen by the Shaper, copied from the existing executor-v3 acceptance step file. (constraint: fake Claude Code records every prompt it receives) (evidence: features/steps/doctor-review-through-executor-v3__cli.js; model_review.go) (assumption: The seam is not re-verified against the executor source outside this checkout; the fake was run against the built doctor and worked.) (source: request)
- Acceptance runs the built doctor against a temporary repository with a symlink to it, a fake kogen-canon on PATH and a fake Claude Code installed in a temporary HOME (kogen-executor's offline seam, with KOGEN_CLAUDE_CODE_URL pointing at an unused local address), so no live model is called. The seam name and runtime location are literals chosen by the Shaper, copied from the existing executor-v3 acceptance step file. (decision: D7, round 1) (constraint: fake Claude Code records every prompt it receives) (evidence: features/steps/doctor-review-through-executor-v3__cli.js; model_review.go) (assumption: Not re-verified against the executor source outside this checkout; the fake was run against the built doctor and worked.) (source: request)

## Source comparison
- Addressed: whole-repository review through a symlinked root sees the same features and source as the physical root, once each, same relative paths — scenario "Whole-repository review through the symlink matches the physical root".
- Addressed: scoped review through a symlinked root sees the same files, however paths are written — scenario "Scoped review through the symlink matches the physical root however the paths are written".
- Addressed: physical boundary kept and an escaping path through a symlink rejected — scenario "The physical boundary holds and a path escaping through a symlink is rejected".
- Addressed: private settings ignored — scenario "Private settings are ignored by the whole and the scoped review" (D3, an assumption).
- Addressed: temporary repository and recording fixture, no live model, both paths and normal check behavior — scenario "The checks and review reports behave normally through the symlink" and the fake Claude Code that records prompts.
- Addressed: no hard limits — scenario "The number of Claude Code requests does not grow with the number of files".
- Kept unchanged: Room decisions on kogen-canon checks and model review, the review model being the repository lineup's role, every model call going through kogen-executor, modules before libraries, no AGENTS.md or GEMINI.md; the change touches none of them.
- Not wanted, honoured: no comments, no fallbacks, no options, nothing beyond the outcomes above.

## Tests
- Whole-repository review through a symlinked root sends the same feature files and source files, once each, as the physical root: scenario through the built CLI with a symlink fixture (scenario)
- Scoped review through a symlinked root, with paths typed relative, absolute under the symlink or absolute under the physical root, sends the same files as the physical root: scenario through the built CLI (scenario)
- Nothing under `.kogen/local` is sent, whole or scoped: scenario through the built CLI (scenario)
- An in-repository symlink is not followed and a path escaping through it is rejected before any model request: scenario through the built CLI (scenario)
- Configured checks and review sections behave normally through the symlink: scenario through the built CLI (scenario)
- The number of model requests stays within the same bound for 10 and 100 files: scenario through the built CLI (scenario)
- findFeatures and the canon source walk through a symlinked root return the files of the physical root with the same relative paths, and skip `.kogen/local`: unit tests in review_test.go and canon_test.go using a symlinked temporary repository (regression)
- Scope selection, prefix and outside-repository rejection keep working: existing TestScope in scope_test.go, extended with an escaping symlink (existing)

## Feasibility
- none
