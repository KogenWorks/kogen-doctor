# Ignore commented-out Credo dependencies

Slug: doctor-ignore-commented-kogen-credo-in-mix
Model: not applicable — check selection is a one-shot operation with no persistent state.
Acceptance:
- .kogen/intents/doctor-ignore-commented-kogen-credo-in-mix/acceptance.feature
- features/steps/doctor-ignore-commented-kogen-credo-in-mix__cli.js
- features/steps/doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs

Change comment handling in `checksForRepo(repo string, declared []check) []check`. Replace the raw-file matching behavior for comments, not the existing matching behavior outside comments. A comment runs through the end of its line; it does not hide active code before it or on other lines. Preserve declared checks and their order, including when `mix.exs` is missing or unreadable (evidence: checks.go; checks_test.go).

## Decisions
- `checksForRepo` ignores `:kogen_credo` when it appears only inside `#` comments in `mix.exs` and does not append a `credo` check (source: request)
- When `mix.exs` contains an active (uncommented) `:kogen_credo` dependency and no `credo` check is already declared, `checksForRepo` still appends `{Name: "credo", Run: "mix credo --strict --format oneline"}` (evidence: checks.go; checks_test.go) (source: request)
- Doctor runs standalone, without the `kogen` command, and also as part of it; this fix does not change either entry point (source: request)
- Reusable modules inside a codebase come before extracting a library; no library extraction is in scope (source: request)
- No AGENTS.md or GEMINI.md files (source: request)
- No added code comments, fallbacks, options, or unrelated work (source: request)

## Source comparison
- Addressed: the request's `go test -v -run TestReproCommentedCredo .` reproduction used only a commented dependency with `"~> 0.1"` and saw an extra `credo` after `{Name:test Run:mix test}`. “Full-line comment does not add Credo” preserves the file contents and requires only the declared check. “Inline comment does not add Credo” covers the other requested comment form.
- Addressed: “Active dependency still adds Credo” expects the exact requested name and `mix credo --strict --format oneline` after `mix test`, including when the active entry precedes a trailing comment. “Declared Credo takes precedence” preserves the no-duplicate condition from the request and `checks.go`.
- Superseded: `checks.go` matches the entire file and the `literal substring in comment` case of `TestChecksForRepo` in `checks_test.go` expects the spurious addition. Replace that expectation, add the inline regression, retain the active case, and preserve the other selection cases.
- Addressed: the Decisions preserve the three supplied owner decisions and the request's exclusions. The scenarios use the standalone command from `README.md`; the change is in selection, not wiring.

## Tests
- Full-line and inline comment-only matches leave the list unchanged: update `TestChecksForRepo` in `checks_test.go` to cover both cases in place of the old comment expectation (unit)
- An active dependency appends the exact Credo check after the declared checks: retain the active `TestChecksForRepo` case and cover an active entry before an inline comment (unit)
- Comment-only matches do not run the Credo command: “Full-line comment does not add Credo” and “Inline comment does not add Credo” (regression)
- Active matches append and run the check unless it is already declared: “Active dependency still adds Credo” and “Declared Credo takes precedence” (scenario)
- Preserve the existing checks: `make check` (evidence: README.md; Makefile; scripts/check-commands.txt) (existing)

## Feasibility
- Go 1.27.2 is available. The deliberately offline fresh-cache probe could not resolve the existing pinned modules (exit 1, 0.2 s); the normal `go test -count=1 -v -run '^TestChecksForRepo$' .` resolved them and passed the existing cases, including the obsolete expectation (exit 0, 16.2 s). The fix needs no new dependency.
- The configured Node/Cucumber runner, Go build, real binary and local Mix and canon stubs worked for the targeted active-dependency scenario on the unchanged tree (exit 0, 15.2 s). The canon stub returns no rules and the fixture has no Gherkin files, so neither review invokes a model.
- The correct control patch applies, is formatted, and passes the focused Go tests; the four wrong patches apply against it (exit 0, 18.7 s).
- evidence: {"id":"report-observer","kind":"observer","inputs":["features/steps/doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs"],"observers":["features/steps/doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" -e 'const check = require(\"./features/steps/doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs\"); const rows = [{name:\"test\",command:\"mix test\"},{name:\"credo\",command:\"mix credo --strict --format oneline\"}]; const stdout = rows.map(r => `## ${r.name}\\n\\nCommand: \\`${r.command}\\`\\n\\nExit code: 0\\n`).join(\"\\n\"); check({status:0,stderr:\"\",stdout}, \"test\\ncredo --strict --format oneline\\n\", rows); console.log(\"observer accepted\");'","exit":0,"output":"observer accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" -e 'const check = require(\"./features/steps/doctor-ignore-commented-kogen-credo-in-mix__observer/report.cjs\"); const assert = require(\"node:assert/strict\"); const rows = [{name:\"test\",command:\"mix test\"},{name:\"credo\",command:\"mix credo --strict --format oneline\"}]; const stdout = rows.map(r => `## ${r.name}\\n\\nCommand: \\`${r.command}\\`\\n\\nExit code: 0\\n`).join(\"\\n\"); const result = {status:0,stderr:\"\",stdout}; const log = \"test\\ncredo --strict --format oneline\\n\"; for (const [actual,calls,expected] of [[{...result,stdout:stdout.replace(\" --strict\", \"\")},log,rows],[result,\"test\\n\",rows],[result,log,rows.slice(0,1)],[{...result,status:1},log,rows]]) assert.throws(() => check(actual,calls,expected), {code:\"ERR_ASSERTION\"}); console.log(\"observer rejected\"); process.exitCode = 23;'","exit":23,"output":"observer rejected\n"}]}
