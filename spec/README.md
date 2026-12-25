# kogen-doctor specification

This folder is the living specification of `kogen-doctor`, checked by every Build through `sh spec/check.sh`.

`kogen-doctor` is a read-only CLI that selects repository source files, partitions them into bounded parts, sends each part through the repository's configured `review` role against four fault rules, writes a report, and exits with a status reflecting completeness.

## Structure

- `prose/01-cli-and-scope.md` (`CLI-1` to `CLI-5`) — CLI usage, `--out` flag, exit status, path scoping, exclusions, and 300,000-byte partitioning.
- `prose/02-review-and-report.md` (`REV-1` to `REV-5`) — four rules, report layout, review routes and overrides, invalid roles, structured `violations` validation, and per-part failure isolation.
- `features/01-cli-and-scope.feature` — executable Gherkin scenarios for CLI, scope, exclusions, and partitioning.
- `features/02-review-and-report.feature` — executable Gherkin scenarios for routes, rules, report formatting, validation, and failures.
- `gherkin_test.go`, `spec_test.go`, `stubs/stub.sh` — Go test runner (`//go:build spec`) that parses every feature, checks requirement coverage and step bindings, builds the real binary, and runs every scenario against a shared offline stand-in executor script parameterized via environment variables.
- `check.sh` — vets `./spec`, builds `kogen-doctor` and the `spec` test binary (`//go:build spec`) into a checkout-keyed directory under `TMPDIR`, and runs all scenarios offline.

## Checking it

```sh
sh spec/check.sh
```

## Model

No Quint model is included. `kogen-doctor` is a one-shot read-and-report CLI: it computes source parts once, reviews each part in order, writes one report, and exits without persisted state or concurrent protocols.
