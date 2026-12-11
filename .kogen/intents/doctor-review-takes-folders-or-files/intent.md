# Review only the named folders or files

Slug: doctor-review-takes-folders-or-files
Model: not applicable — doctor is a one-shot read and report; the scoping is a pure filter over files with no state transitions
Acceptance:
- .kogen/intents/doctor-review-takes-folders-or-files/acceptance.feature
- features/steps/doctor-review-takes-folders-or-files__cli.js

`kogen-doctor <repo-dir> [<path>...] [--out <file>]` accepts, after the repository path, a folder or a list of files, and doctor's model reviews send the model only those files. `kogen-doctor <repo> <folder>` gives the model the files under that folder and no others; `kogen-doctor <repo> <file> <file>` gives the model exactly those files. With no path given, behaviour is exactly as today: every file the reviews read now is sent. A named path that does not exist makes doctor exit non-zero and name the path, before any check or model call. There is no size cut-off: a named folder is sent whole, however many files it holds.

The old rule that any argument between the repository path and `--out` is a usage error is replaced: such an argument is now a path. The existing `TestUsage` cases `{"checks", "repo"}` and `{"repo", "extra"}` in checks_test.go no longer produce a usage error and are removed; the other cases stay, and the usage text in that test is updated to the new usage line. README.md's usage line and review descriptions are updated to describe the optional paths. New code carries no comments or docstrings, fallbacks or configuration knobs, and the project's configured checks pass.

## Decisions
- The command line is `kogen-doctor <repo-dir> [<path>...] [--out <file>]`: every argument after the repository path is a path, except that a final `--out <file>` pair still selects the report file. An argument that starts with `-` and is not that final pair, or a missing repository argument, is a usage error with exit code 2. (evidence: checks.go; checks_test.go; README.md) (source: request)
- A named folder selects every regular file beneath it at any depth, a named file selects exactly that file, and a name that merely shares a prefix with a folder (for example `pkg-extra` beside `pkg`) is not selected. Selection is the union of all named paths. An absolute path inside the repository works; how a relative path is resolved is an implementation choice that acceptance does not assert (it passes absolute paths), and this implementation resolves it against the repository directory. (evidence: review.go; canon.go) (assumption: The request does not say whether a relative path is relative to the repository directory or the current directory.) (source: request)
- The selection applies to both model reviews that read repository files. The code review sends only selected files, still skipping `.git`, Markdown, Gherkin and non-text files exactly as today. The principles review sends only selected `*.feature` files, with the repository's README.md as before as its principles source; when no feature file is selected that review is reported as not run. With no path, both reviews send what they send today. (evidence: review.go; canon.go; README.md) (assumption: The request says "the model review" in the singular; scoping both reviews, which together send the whole repository, is the reading that satisfies "sends only those files".) (source: request)
- The configured checks, `kogen-canon rules` and `kogen-canon check`, and the Go module path report keep covering the whole repository; only what the model receives changes. (evidence: checks.go; canon.go; paths.go) (assumption: The request limits only the model review.) (source: request)
- A named path that does not exist, or that lies outside the repository directory, makes doctor print one line naming the path as typed on standard error and exit with code 2 before any configured check, canon command or model request runs, and writes no report. (evidence: checks.go) (assumption: The request fixes only the nonexistent-path case; rejecting a path outside the repository is the same rule, since no file there can be reviewed.) (source: request)
- "No hard limits on time, size or tries anywhere in Kogen; only soft targets." Doctor adds no size, count or time cut-off for the selected files. (assumption: This owner decision is quoted in the request; no tracked file states it, so it is taken from the request alone.) (source: request)
- Acceptance drives the built executable with a local TLS fake of the Responses API reached through a local proxy and a fake `kogen-canon` on PATH, and observes what the model received by unique file contents. The fixture's README.md is the principles source, not a reviewed file, so it is exempt from the "no other file" check; fixture tokens are test data, not product literals. (evidence: features/steps/doctor-uses-canon-rules-and-checks__support/index.js; review.go) (source: request)
- Command line is `kogen-doctor <repo-dir> [<path>...] [--out <file>]`; every argument after the repo is a path except a final `--out <file>` pair; other dash-prefixed arguments are usage errors (exit 2). (decision: D1, round 1) (constraint: extra-argument usage error is retired; TestUsage cases {checks,repo} and {repo,extra} removed) (evidence: checks.go; checks_test.go; README.md) (source: request)
- Paths are resolved relative to the repository directory; a folder selects all files beneath it, a prefix-sharing sibling is not selected. (decision: D2, round 1) (evidence: review.go; canon.go) (assumption: Relative-to-repo vs relative-to-cwd reading of 'after the repository path' is assumed.) (source: request)
- Selection scopes both model reviews (code review and principles review); checks, canon commands and module-path report still cover the whole repository. (decision: D3, round 1) (evidence: review.go; canon.go; README.md) (assumption: Request says 'the model review' singular; both reviews are scoped.) (source: request)
- Configured checks, kogen-canon commands and the Go module path report keep covering the whole repository. (decision: D4, round 1) (evidence: checks.go; canon.go; paths.go) (assumption: The request limits only the model review.) (source: request)
- Missing or outside-repository path: one stderr line naming it, exit 2, before any check, canon command or model request. (decision: D5, round 1) (evidence: checks.go) (assumption: Outside-repo rejection is an assumed extension of the nonexistent-path rule.) (source: request)
- No size, count or time cut-off on selected files (owner decision: no hard limits on time, size or tries). (decision: D6, round 1) (assumption: This owner decision is quoted in the request; no tracked file states it.) (source: request)
- Acceptance uses a local TLS fake Responses service via proxy and a fake kogen-canon; README.md exempt from the no-other-file check. (decision: D7, round 1) (evidence: features/steps/doctor-uses-canon-rules-and-checks__support/index.js; review.go) (source: request)
- A folder selects all files beneath it, a prefix-sharing sibling is not selected; relative-path resolution (against the repository directory) is an unasserted implementation choice, acceptance passes absolute paths. (decision: D8, round 1) (evidence: review.go; canon.go) (assumption: The request does not say whether a relative path is relative to the repository directory or the current directory.) (source: request)
- Selection scopes both model reviews (code review and principles review). (decision: D9, round 1) (evidence: review.go; canon.go; README.md) (assumption: Request says 'the model review' singular; both reviews are scoped.) (source: request)

## Source comparison
- Addressed: `kogen-doctor <repo> <folder>` gives the model the files under that folder and no others — scenario "A folder limits the review to the files under it" (nested file included; sibling `pkg-extra` and outside files excluded) and "A folder limits the review of Gherkin features too".
- Addressed: `kogen-doctor <repo> <file> <file>` gives the model exactly those files — scenario "Named files limit the review to exactly those files".
- Addressed: with no path, behaviour as today — scenario "Without paths every file is reviewed".
- Addressed: nonexistent path exits non-zero, names the path, before any model call — scenario "A path that does not exist stops doctor before any model call".
- Addressed: owner decision of no hard limits — D6 and the 10-versus-100 file scenario, which asserts the same request bound for both sizes and that every file is sent.
- Superseded: the usage error for extra arguments after the repository path, replaced by paths (D1).
- Addressed: no comments, docstrings, fallbacks or config knobs, and checks pass — stated in the outcome paragraph and the Tests list.

## Tests
- A folder selects the files beneath it at any depth and no others, including not a sibling sharing its name prefix: scenario through the built CLI (scenario)
- Named files select exactly those files: scenario through the built CLI (scenario)
- The selection also limits the principles review to the selected feature files: scenario through the built CLI (scenario)
- With no path both reviews send what they send today: scenario through the built CLI (scenario)
- A nonexistent path exits non-zero, names the path and precedes every model call: scenario through the built CLI, plus a unit test that the checks do not run, in checks_test.go (scenario)
- Path selection rules (prefix, nested, absolute path, outside the repository, duplicates): unit tests of the selection in scope_test.go (unit)
- The folder is sent whole with a bounded number of model requests regardless of file count: 10 and 100 file scenario (scenario)
- The usage error no longer applies to extra arguments: update `TestUsage` in checks_test.go (regression)
- The reviews still behave as before when given no selection: existing tests in review_test.go and canon_test.go, updated only for the new parameter (existing)

## Feasibility
- none
