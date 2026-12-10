# Add Credo check for kogen_credo repositories

Slug: doctor-checks-credo
Model: not applicable — the command is a one-shot batch run (read config, read mix.exs, run checks, write report) with no state that persists or interacts between runs
Acceptance:
- .kogen/intents/doctor-checks-credo/acceptance.feature
- features/steps/doctor-checks-credo__cli.js

This extends `kogen-doctor checks <repo-dir>` (design `kogen-doctor-design-20261209`, step 1: the repository's checks plus `kogen_credo` for Elixir). When `<repo-dir>/mix.exs` exists and contains `:kogen_credo`, one more check is run after the declared ones, named `credo`, with the command `mix credo --strict --format oneline` in `<repo-dir>` and the same 15-minute limit. It is reported like any other check and counts in the closing `passed N of M` line. When `mix.exs` is missing or does not contain `:kogen_credo`, nothing changes. When a declared check is already named `credo`, the extra check is not added. Nothing existing is replaced or removed. The command still only reports and never edits the repository.

## Decisions
- Credo is added when <repo-dir>/mix.exs exists and contains the literal text :kogen_credo; a missing or unreadable mix.exs means no change (evidence: checks.go; main.go) (source: request)
- The extra check is appended after the declared checks, named credo, running mix credo --strict --format oneline in <repo-dir> through the existing runCheck with checkLimit (15 minutes), so it is reported and counted like any other check (evidence: checks.go) (assumption: The 15-minute limit is not observable in acceptance; it follows from reusing the existing limit.) (source: request)
- No extra credo check is added when a declared check is already named credo (exact name match) (evidence: checks.go) (source: request)
- The command never edits the repository: reading mix.exs is the only access added, and no setting, flag or environment variable is added (decision: D4, round 1) (evidence: checks.go) (source: request)
- Credo is added when <repo-dir>/mix.exs exists and contains the literal text :kogen_credo (decision: D1, round 1) (constraint: plain substring match) (constraint: missing or unreadable mix.exs means no change) (evidence: checks.go; main.go) (assumption: none beyond the request) (source: request)
- The extra check is appended after the declared checks, named credo, running mix credo --strict --format oneline in <repo-dir> through the existing runCheck with checkLimit (15 minutes) (decision: D2, round 1) (constraint: reported and counted like any check) (evidence: checks.go) (assumption: 15-minute limit is not observable in acceptance; it follows from reusing checkLimit) (source: request)
- No extra credo check is added when a declared check is already named credo (decision: D3, round 1) (constraint: exact name match) (evidence: checks.go) (assumption: none) (source: request)

## Source comparison
- Credo added for kogen_credo repositories, command shown, counted in `passed 2 of 2`, placed after declared checks, run in the repository: addressed by scenario "Credo added for kogen_credo repositories"; source: request.
- Credo failure reported (exit code 1, output line `found 3 warnings`), command still exits 0, `passed 1 of 2`: addressed by scenario "Its failure is reported"; source: request.
- No mix.exs, or mix.exs without `:kogen_credo`: addressed by scenario "Other repositories unchanged" (stub never called, no credo section); source: request.
- A declared check already named credo: addressed by scenario "No duplicate"; source: request.
- Existing report behavior (title, sections, exit codes 0 and 2, --out): kept, covered by scenarios of the doctor-checks-report Intent and the Go tests; source: request ("Keep make check passing").

## Tests
- credo is added after the declared checks, with its command, run in the repository, counted in the closing line: scenario "Credo added for kogen_credo repositories" through the built binary with a mix stub on PATH (scenario)
- a failing credo is reported with exit code and output, the command still exits 0, and the closing line counts it: scenario "Its failure is reported" (scenario)
- repositories without mix.exs or without :kogen_credo get no credo section and mix is never called: scenario "Other repositories unchanged" (scenario)
- a declared check named credo suppresses the extra check: scenario "No duplicate" (scenario)
- the check-list extension appends exactly one credo check only for a mix.exs containing :kogen_credo and no declared credo: Go test of the extension rule (unit)
- none: the operation adds at most one check to the configured list and issues no queries or external calls per record, so work does not scale with a record count
- the existing configured checks (format, compile, vet, go-test) and the doctor-checks-report scenarios continue to pass: `make check` (existing)

## Feasibility
- none
