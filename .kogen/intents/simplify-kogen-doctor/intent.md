# Replace Elixir tokenizer with regex for Credo

Slug: simplify-kogen-doctor
Model: not applicable — checksForRepo is a stateless check on declared checks and mix.exs with no persistent or interacting state
Acceptance:
- .kogen/intents/simplify-kogen-doctor/acceptance.feature
- features/steps/simplify-kogen-doctor__cli.js

Replace the hand-written Elixir tokenizer in `checksForRepo` (`checks.go`) with one regular expression. When no declared check is named `credo` and `mix.exs` exists and contains `:kogen_credo` not followed by a further letter, digit or underscore, append the `credo` check with the exact name `credo` and command `mix credo --strict --format oneline`. Otherwise return the declared checks unchanged.

Remove `elixirNameRuneBefore` and `elixirNameRune` from `checks.go`, along with any imports only they needed (`unicode` and `unicode/utf8`). Accepted change of behaviour: a mention of `:kogen_credo` inside a comment, a string, a sigil or a heredoc now also adds Credo, and quoted spellings of the atom no longer add it.

Delete the tokenizer-only test files `checks_heredoc_test.go` and `checks_quoted_atom_test.go`, and remove the tokenizer-only cases from `checks_test.go`. Keep or add cases in `checks_test.go` for: a plain dependency adds Credo; a `mix.exs` without the atom leaves the checks unchanged; a longer name that starts with the atom does not add Credo; a declared `credo` check is not duplicated; and a commented-out dependency adds Credo.

Keep `modulePath` in `module_path.go`, its tests, and `paths.go` unchanged. Add no comments, options, or fallbacks, and make no edits to non-retired earlier Intents, including `doctor-checks-credo`. Retired material is deleted, never edited.

This change retires Intent doctor-credo-charlist-interpolation.
This change retires Intent doctor-credo-digit-sigils.
This change retires Intent doctor-credo-ignore-strings-and-prefixes.
This change retires Intent doctor-credo-quoted-atom.
This change retires Intent doctor-credo-raw-sigil-backslash.
This change retires Intent doctor-credo-tilde-char-literal.
This change retires Intent doctor-elixir-interpolated-string-credo.
This change retires Intent doctor-heredoc-sigil-close.
This change retires Intent doctor-ignore-commented-kogen-credo-in-mix.
This change retires Intent doctor-mix-elixir-char-literals.
This change retires Intent doctor-mix-heredoc-midline-close.
This change retires Intent doctor-mix-ignore-credo-sigils.
This change retires Intent doctor-raw-sigil-escaped-delim.

This change retires .kogen/intents/doctor-credo-charlist-interpolation/intent.md.
This change retires .kogen/intents/doctor-credo-charlist-interpolation/acceptance.feature.
This change retires .kogen/intents/doctor-credo-charlist-interpolation/controls.json.
This change retires features/steps/doctor-credo-charlist-interpolation__cli.js.
This change retires features/steps/doctor-credo-charlist-interpolation__observer/report.cjs.
This change retires .kogen/intents/doctor-credo-digit-sigils/intent.md.
This change retires .kogen/intents/doctor-credo-digit-sigils/acceptance.feature.
This change retires .kogen/intents/doctor-credo-digit-sigils/controls.json.
This change retires features/steps/doctor-credo-digit-sigils__cli.js.
This change retires features/steps/doctor-credo-digit-sigils__observer/report.cjs.
This change retires .kogen/intents/doctor-credo-ignore-strings-and-prefixes/intent.md.
This change retires .kogen/intents/doctor-credo-ignore-strings-and-prefixes/acceptance.feature.
This change retires .kogen/intents/doctor-credo-ignore-strings-and-prefixes/controls.json.
This change retires features/steps/doctor-credo-ignore-strings-and-prefixes__cli.js.
This change retires features/steps/doctor-credo-ignore-strings-and-prefixes__observer/report.cjs.
This change retires .kogen/intents/doctor-credo-quoted-atom/intent.md.
This change retires .kogen/intents/doctor-credo-quoted-atom/acceptance.feature.
This change retires .kogen/intents/doctor-credo-quoted-atom/controls.json.
This change retires features/steps/doctor-credo-quoted-atom__cli.js.
This change retires features/steps/doctor-credo-quoted-atom__observer/report.cjs.
This change retires .kogen/intents/doctor-credo-raw-sigil-backslash/intent.md.
This change retires .kogen/intents/doctor-credo-raw-sigil-backslash/acceptance.feature.
This change retires .kogen/intents/doctor-credo-raw-sigil-backslash/controls.json.
This change retires features/steps/doctor-credo-raw-sigil-backslash__cli.js.
This change retires features/steps/doctor-credo-raw-sigil-backslash__observer/report.cjs.
This change retires .kogen/intents/doctor-credo-tilde-char-literal/intent.md.
This change retires .kogen/intents/doctor-credo-tilde-char-literal/acceptance.feature.
This change retires .kogen/intents/doctor-credo-tilde-char-literal/controls.json.
This change retires features/steps/doctor-credo-tilde-char-literal__cli.js.
This change retires features/steps/doctor-credo-tilde-char-literal__observer/report.cjs.
This change retires .kogen/intents/doctor-elixir-interpolated-string-credo/intent.md.
This change retires .kogen/intents/doctor-elixir-interpolated-string-credo/acceptance.feature.
This change retires .kogen/intents/doctor-elixir-interpolated-string-credo/controls.json.
This change retires features/steps/doctor-elixir-interpolated-string-credo__cli.js.
This change retires features/steps/doctor-elixir-interpolated-string-credo__observer/report.cjs.
This change retires .kogen/intents/doctor-heredoc-sigil-close/intent.md.
This change retires .kogen/intents/doctor-heredoc-sigil-close/acceptance.feature.
This change retires .kogen/intents/doctor-heredoc-sigil-close/controls.json.
This change retires features/steps/doctor-heredoc-sigil-close__cli.js.
This change retires features/steps/doctor-heredoc-sigil-close__observer/report.cjs.
This change retires .kogen/intents/doctor-ignore-commented-kogen-credo-in-mix/intent.md.
This change retires .kogen/intents/doctor-ignore-commented-kogen-credo-in-mix/acceptance.feature.
This change retires .kogen/intents/doctor-ignore-commented-kogen-credo-in-mix/controls.json.
This change retires features/steps/doctor-ignore-commented-kogen-credo-in-mix__cli.js.
This change retires features/steps/doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs.
This change retires .kogen/intents/doctor-mix-elixir-char-literals/intent.md.
This change retires .kogen/intents/doctor-mix-elixir-char-literals/acceptance.feature.
This change retires .kogen/intents/doctor-mix-elixir-char-literals/controls.json.
This change retires features/steps/doctor-mix-elixir-char-literals__cli.js.
This change retires features/steps/doctor-mix-elixir-char-literals__observer/report.cjs.
This change retires .kogen/intents/doctor-mix-heredoc-midline-close/intent.md.
This change retires .kogen/intents/doctor-mix-heredoc-midline-close/acceptance.feature.
This change retires .kogen/intents/doctor-mix-heredoc-midline-close/controls.json.
This change retires features/steps/doctor-mix-heredoc-midline-close__cli.js.
This change retires features/steps/doctor-mix-heredoc-midline-close__observer/report.cjs.
This change retires .kogen/intents/doctor-mix-ignore-credo-sigils/intent.md.
This change retires .kogen/intents/doctor-mix-ignore-credo-sigils/acceptance.feature.
This change retires .kogen/intents/doctor-mix-ignore-credo-sigils/controls.json.
This change retires features/steps/doctor-mix-ignore-credo-sigils__cli.js.
This change retires features/steps/doctor-mix-ignore-credo-sigils__observer/report.cjs.
This change retires .kogen/intents/doctor-raw-sigil-escaped-delim/intent.md.
This change retires .kogen/intents/doctor-raw-sigil-escaped-delim/acceptance.feature.
This change retires .kogen/intents/doctor-raw-sigil-escaped-delim/controls.json.
This change retires features/steps/doctor-raw-sigil-escaped-delim__cli.js.
This change retires features/steps/doctor-raw-sigil-escaped-delim__observer/report.cjs.

## Decisions
- checksForRepo appends the credo check (name "credo", command "mix credo --strict --format oneline") when no declared check is named credo and mix.exs matches one regular expression for :kogen_credo not followed by a letter, digit or underscore; otherwise declared checks are returned unchanged (decision: D1, round 1) (constraint: single regular expression replaces the hand-written Elixir tokenizer) (constraint: mentions inside comments, strings, sigils or heredocs now add Credo) (constraint: quoted atom spellings no longer add Credo) (evidence: checks.go) (source: request)
- Remove elixirNameRuneBefore, elixirNameRune, imports only they needed (unicode and unicode/utf8), tokenizer-only test files checks_heredoc_test.go and checks_quoted_atom_test.go, and tokenizer-only cases in checks_test.go (decision: D2, round 1) (constraint: keep or add checks_test.go cases for plain dependency, missing atom, longer name prefix, declared credo not duplicated, and commented-out dependency) (constraint: leave modulePath in module_path.go, its tests, and paths.go unchanged) (evidence: checks.go; checks_test.go; checks_heredoc_test.go; checks_quoted_atom_test.go) (source: request)
- Retire the thirteen tokenizer-only Intents with all their Intent files, step files and observers, while keeping every other earlier Intent including doctor-checks-credo untouched (decision: D3, round 1) (constraint: retired material is deleted, never edited) (evidence: .kogen/intents/doctor-checks-credo/intent.md; .kogen/intents/doctor-checks-credo/acceptance.feature; features/steps/doctor-checks-credo__cli.js) (source: request)

## Source comparison
- Replace Elixir tokenizer in checksForRepo with one regular expression matching :kogen_credo not followed by a letter, digit or underscore, appending credo (`mix credo --strict --format oneline`) when no declared check is named credo: addressed by D1 and acceptance.feature scenarios; source: request.
- Remove elixirNameRuneBefore, elixirNameRune and imports only they needed: addressed by D2 and One-time proofs; source: request.
- Accepted change of behaviour (mentions in comments, strings, sigils or heredocs now add Credo; quoted atom spellings no longer add Credo): addressed by D1 and scenarios "Commented-out dependency adds Credo" and "Quoted atom does not add Credo"; source: request.
- Delete checks_heredoc_test.go, checks_quoted_atom_test.go and tokenizer-only cases in checks_test.go while keeping or adding the five required cases in checks_test.go: addressed by D2, Tests and One-time proofs; source: request.
- Retire the thirteen tokenizer-only Intents with their step files, drivers and observers, carrying the thirteen retirement sentences unchanged and leaving doctor-checks-credo and all other earlier Intents untouched: addressed by D3, prose retirement declarations and One-time proofs; source: request.
- Out of scope (modulePath in module_path.go, its tests, paths.go; no comments, options, fallbacks or edits to non-retired Intents): preserved as explicit boundaries in prose and D2/D3; source: request.

## Tests
- plain dependency tuple adds the credo check: TestChecksForRepo in checks_test.go and scenario "Plain dependency adds Credo" (unit)
- mix.exs without the atom leaves declared checks unchanged: TestChecksForRepo in checks_test.go and scenario "No atom leaves checks unchanged" (unit)
- longer name starting with the atom does not add credo: TestChecksForRepo in checks_test.go and scenario "Longer name starting with the atom gets no Credo" (unit)
- declared credo check is not duplicated: TestChecksForRepo in checks_test.go and scenario "Declared credo check is not duplicated" (unit)
- commented-out dependency adds the credo check: TestChecksForRepo in checks_test.go and scenario "Commented-out dependency adds Credo" (scenario)
- quoted atom spelling does not add the credo check: scenario "Quoted atom does not add Credo" (scenario)
- existing checks and non-retired Intents continue to pass: configured checks (format, compile, vet, go-test) and doctor-checks-credo (existing)

## One-time proofs
- Removed tokenizer helpers: `! grep -rnE 'elixirNameRuneBefore|elixirNameRune' --include='*.go' .`
- Removed tokenizer test files: `test ! -e checks_heredoc_test.go && test ! -e checks_quoted_atom_test.go`
- Removed retired Intent folders: `for s in doctor-credo-charlist-interpolation doctor-credo-digit-sigils doctor-credo-ignore-strings-and-prefixes doctor-credo-quoted-atom doctor-credo-raw-sigil-backslash doctor-credo-tilde-char-literal doctor-elixir-interpolated-string-credo doctor-heredoc-sigil-close doctor-ignore-commented-kogen-credo-in-mix doctor-mix-elixir-char-literals doctor-mix-heredoc-midline-close doctor-mix-ignore-credo-sigils doctor-raw-sigil-escaped-delim; do test ! -e ".kogen/intents/$s" || exit 1; done`
- Removed retired step files and observers: `for s in doctor-credo-charlist-interpolation doctor-credo-digit-sigils doctor-credo-ignore-strings-and-prefixes doctor-credo-quoted-atom doctor-credo-raw-sigil-backslash doctor-credo-tilde-char-literal doctor-elixir-interpolated-string-credo doctor-heredoc-sigil-close doctor-ignore-commented-kogen-credo-in-mix doctor-mix-elixir-char-literals doctor-mix-heredoc-midline-close doctor-mix-ignore-credo-sigils doctor-raw-sigil-escaped-delim; do test ! -e "features/steps/${s}__cli.js" && test ! -e "features/steps/${s}__observer" || exit 1; done`

## Feasibility
- none
