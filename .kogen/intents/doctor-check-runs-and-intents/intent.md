# Check runs ignore rule and tracked intents

Slug: doctor-check-runs-and-intents
Model: not applicable — one-shot read-only Git checks with no persisted state or concurrent protocol
Acceptance:
- .kogen/intents/doctor-check-runs-and-intents/acceptance.feature
- features/steps/doctor-check-runs-and-intents__cli.js

When checking a Git repository, `kogen-doctor` checks that transient `.kogen/runs/` (used for `.kogen/runs/<slug>/`) is ignored by `.gitignore` and reports any tracked `.kogen/intents/` paths. Both checks run offline via Git without modifying or deleting tracked `.kogen/intents/` files, without changing any prompts or model-calling logic, and without adding new flags, options, or configuration files. A repository that ignores `.kogen/runs/` and has no tracked `.kogen/intents/` files passes both checks cleanly.

## Decisions
- Run both checks only in Git repositories (where `.git` exists) using `git check-ignore` and `git ls-files`, leaving non-Git directories free of Git check findings (evidence: scope.go) (source: request)
- Report missing `.kogen/runs/` ignore rule and tracked `.kogen/intents/` paths in the review report without changing the exit status when every review part completes (evidence: README.md; spec/prose/01-cli-and-scope.md) (source: request)
- Never auto-delete or untrack `.kogen/intents/` files, and do not change any prompts or model-calling logic (evidence: source_review.go; model_review.go) (source: request)
- Check both conditions independently so a missing `.kogen/runs/` ignore rule does not suppress reporting tracked `.kogen/intents/` paths (assumption: users want both findings reported in a single run when both are present) (source: request)
- Keep the implementation simple with no new flags, options, or configuration files, following Kogen principle #2 (evidence: README.md) (source: request)
- Emit repository check findings only when at least one issue is found so clean repository reports remain unchanged (evidence: source_review.go; spec/spec_test.go) (source: request)

## Source comparison
- `.kogen/runs/<slug>/`: context for transient run directories ignored by `.kogen/runs/` in `.gitignore` (addressed).
- `.gitignore`: evaluated through Git (`git check-ignore -q .kogen/runs/`) rather than text matching so standard Git ignore rules work (addressed).
- `.kogen/runs/`: checked as ignored in Git repositories; missing ignore rule is reported as a finding (addressed).
- `.kogen/intents/`: checked via `git ls-files -z -- .kogen/intents/`; every tracked path is reported as a finding and never deleted or untracked (addressed).
- `kogen-doctor`: existing CLI interface, prompts, model-calling logic, and exit status contract (`0` when all parts are reviewed) remain unchanged (addressed).

## Tests
- Missing `.kogen/runs/` ignore rule is reported as a finding: `TestRepoChecks` and acceptance scenario `Missing runs ignore rule is reported` (integration)
- Tracked `.kogen/intents/` paths are reported without deleting or untracking them: `TestRepoChecks` and acceptance scenario `Tracked intents file is reported without deletion` (integration)
- Both findings are reported together when both conditions hold: `TestRepoChecks` and acceptance scenario `Both missing runs ignore rule and tracked intents are reported` (scenario)
- Clean repository ignoring `.kogen/runs/` with no tracked `.kogen/intents/` files reports neither finding and exits 0: `TestRepoChecks` and acceptance scenario `Clean repository reports neither finding` (scenario)
- Existing CLI, scoping, review, and spec behavior remain unchanged: `go test ./...` and `sh spec/check.sh` (existing)

## Feasibility
- none
