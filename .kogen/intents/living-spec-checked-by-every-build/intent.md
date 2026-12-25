# Add living specification checked by every build

Slug: living-spec-checked-by-every-build
Model: not applicable — adding a living specification and registering its check in project.yaml introduces no new application state or concurrent protocol
Acceptance:
- .kogen/intents/living-spec-checked-by-every-build/acceptance.feature
- features/steps/living-spec-checked-by-every-build__spec.js

Add a zero-dependency Go living specification under `spec/` and register it as the `spec` check in `.kogen/project.yaml` so every Build runs it. Past Intents under `.kogen/intents/` are not rerun after they land; this living specification pins today's caller-visible contract of `kogen-doctor` offline. Branch `lab/living-spec` is not present in this checkout's Git refs, so every required file and behavior is stated below and decidable from the checkout and this Intent.

Deliver the following files under `spec/` (with `//go:build spec` on Go files so normal `go test ./...` does not run them twice, and with no comments, docstrings, or TODOs in Go code aside from the `//go:build spec` build constraint):
- `spec/README.md` mapping the `spec/` layout, explaining how to run `sh spec/check.sh`, and stating plainly that no Quint model is included (`no Quint model`) because `kogen-doctor` is a one-shot read-and-report CLI with no persisted state or concurrent protocol.
- `spec/prose/01-cli-and-scope.md` (`CLI-1` through `CLI-5`) and `spec/prose/02-review-and-report.md` (`REV-1` through `REV-5`) stating today's caller-visible contract.
- `spec/features/01-cli-and-scope.feature` and `spec/features/02-review-and-report.feature` covering every prose requirement with lasting, falsifiable promises:
  - CLI and scope (`CLI-1`..`CLI-5`): invalid arguments and `--out` separated/equals forms in any position; both a missing path and an existing path escaping the repository root exiting 2 with empty stdout and no output file written; exit codes 0, 1, and 2 including unwritable `--out`; recursive folder/file scoping without sibling prefix bleed and symlinked root parity; exclusion of `.md`, `.feature`, binary, `.kogen/local`, and Git-ignored files in a Git repo and exclusion of `.kogen/local`, `.md`, and `.feature` in a non-Git checkout (asserting exact sent files); 300,000-byte part packing with `## Not reviewed`; empty selections making zero requests and exiting 0.
  - Review and report (`REV-1`..`REV-5`): verbatim four review rules (`F1`–`F4`), isolated working directory outside the repository, and report structure (`# Source review of`, `Model:`, model-judgment warning, `## Part 1`, `Folders:`, `Bytes:`, findings or `The model reported no violations.`, and `reviewed <done> of <total> parts`); supported executor and native review routes plus local override in `.kogen/local/models.yaml` winning over `.kogen/models.yaml` with no route fallback; single-diagnostic failure on missing or invalid review roles with zero model calls; strict structured `violations` JSON validation rejecting unknown fields, missing `violations`, and non-string elements; non-retried per-part failure isolation.
- `spec/gherkin_test.go` and `spec/spec_test.go` (`//go:build spec`) plus one executable stand-in executor script `spec/stubs/stub.sh` (mode 0755) verifying unique prose IDs, requirement-tag coverage, exact 1-to-1 step bindings with zero unused bindings, parameterizing the shared stub per scenario via environment variables and symlinks so per-scenario OS launch overhead stays low, and running every scenario offline in parallel against isolated temporary directories.
- Executable `spec/check.sh` (mode 0755) vetting `./spec`, building `kogen-doctor` and the `spec` test binary with `-trimpath` and `-buildvcs=false` into a checkout-keyed directory under `TMPDIR`, and running the test binary, leaving the working tree and `spec/` clean.

Wire the living spec into `.kogen/project.yaml` through `.kogen/intents/living-spec-checked-by-every-build/protected-changes.json` (a nonempty JSON array of `path`, `before`, and `after` standard padded base64 entries), keeping every existing line of `.kogen/project.yaml` byte for byte and inserting only these two lines directly after the `go-test` check:
```yaml
    - name: spec
      run: 'sh spec/check.sh'
```

Verification commands preserved from the request:
- `test -x spec/check.sh && sh spec/check.sh && test -z "$(git status --porcelain -- spec)"`
- `test -f spec/prose/01-cli-and-scope.md && test -f spec/prose/02-review-and-report.md && test -f spec/features/01-cli-and-scope.feature && test -f spec/features/02-review-and-report.feature && grep -qi 'no Quint model' spec/README.md`
- `grep -A1 'name: spec' .kogen/project.yaml | grep -q 'sh spec/check.sh'`

Unchanged behaviour: all existing Go source code, build scripts, `go.mod`, and existing files under `features/steps` do not change. Earlier Intents under `.kogen/intents/` are history and the existing Go unit tests stay green.

## Decisions
- Add zero-dependency living specification under spec/ with build tag spec and executable spec/check.sh (decision: D1, round 1) (constraint: Normal go test ./... does not execute spec tests) (constraint: go.mod remains unchanged) (evidence: go.mod; checks.go; scope.go; source_review.go; model_review.go) (source: request)
- Register the spec check in .kogen/project.yaml directly after go-test via protected-changes.json (decision: D2, round 1) (constraint: Keep every existing line of .kogen/project.yaml byte for byte) (evidence: .kogen/project.yaml) (source: request)
- Keep existing Go source, build scripts, go.mod, and existing files under features/steps unchanged and omit a Quint model for the one-shot CLI (decision: D3, round 1) (constraint: No comments, docstrings, or TODOs in Go files under spec/ aside from the //go:build spec directive) (evidence: main.go; Makefile; scripts/check.sh; scripts/check-commands.txt) (source: request)

## Source comparison
- Addressed: `spec/README.md`, `spec/prose/01-cli-and-scope.md` (`CLI-1`..`CLI-5`), `spec/prose/02-review-and-report.md` (`REV-1`..`REV-5`), `spec/features/01-cli-and-scope.feature`, `spec/features/02-review-and-report.feature`, `spec/gherkin_test.go`, `spec/spec_test.go`, `spec/stubs/stub.sh`, and `spec/check.sh` are specified in full and verified by `acceptance.feature`.
- Addressed: `.kogen/project.yaml` replacement inserting `- name: spec` and `run: 'sh spec/check.sh'` directly after `go-test` is provided in `.kogen/intents/living-spec-checked-by-every-build/protected-changes.json`, and its scenario is listed under `unproven` with `needs` set to `.kogen/project.yaml` in `controls.json`.
- Note on `lab/living-spec`: the branch `lab/living-spec` is not present in this checkout's Git refs; the complete contract from the request is stated directly in this Intent so Build and Review are fully decidable from the checkout.
- Preserved: all required non-secret literals and unchanged-behaviour boundaries (existing Go source, build scripts, `go.mod`, existing `features/steps` files, and earlier `.kogen/intents/` history).

## Tests
- Living specification documentation, prose chapters, feature files, and no-Quint rationale exist: spec documentation scenario in acceptance.feature (scenario)
- Living specification runner vets `./spec`, builds `kogen-doctor` and the `spec` test binary with `-trimpath` and `-buildvcs=false` under `TMPDIR`, runs all `CLI-1`..`CLI-5` and `REV-1`..`REV-5` scenarios offline in parallel, checks unique prose IDs, requirement-tag coverage, and 1-to-1 step bindings, and leaves `spec/` clean: executable `spec/check.sh` scenario in acceptance.feature and Go living-spec suite in `spec/spec_test.go` (integration)
- `.kogen/project.yaml` registers the `spec` check running `sh spec/check.sh` directly after `go-test` without changing existing lines: project configuration scenario in acceptance.feature (scenario)
- Existing `kogen-doctor` CLI, scope, private-file exclusion, part packing, and model review behavior stays unchanged: existing Go tests via `GOFLAGS=-trimpath go test ./...` (existing)

## Feasibility
- none
