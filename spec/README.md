# kogen-doctor living specification

This directory holds the zero-dependency Go living specification for `kogen-doctor`.
It pins today's caller-visible CLI, scoping, review, and reporting contract completely offline.

## Layout

- `prose/01-cli-and-scope.md`: caller-visible contract for arguments, exit statuses, scoping, exclusions, and part packing (`CLI-1` through `CLI-5`).
- `prose/02-review-and-report.md`: caller-visible contract for review rules, report format, routes, role validation, structured JSON validation, and failure isolation (`REV-1` through `REV-5`).
- `features/01-cli-and-scope.feature`: executable Gherkin scenarios tagged with `CLI-1` through `CLI-5`.
- `features/02-review-and-report.feature`: executable Gherkin scenarios tagged with `REV-1` through `REV-5`.
- `gherkin_test.go`: minimal Gherkin and prose parser (`//go:build spec`) that checks unique requirement IDs, tag coverage, and exact 1-to-1 step bindings.
- `spec_test.go`: parallel offline test suite (`//go:build spec`) running every scenario against a freshly built `kogen-doctor` binary and isolated temporary directories.
- `stubs/stub.sh`: shared stand-in executor script parameterized per scenario via symlinks (`agy`, `claude`) and environment variables.
- `check.sh`: executable runner that vets `./spec`, builds `kogen-doctor` and the `spec` test binary under a checkout-keyed directory in `TMPDIR`, and runs the test suite.

## Running

Run the living specification with:

```sh
sh spec/check.sh
```

Normal `go test ./...` does not run the files under `spec/` because they carry the `//go:build spec` build constraint.
`spec/check.sh` writes all build outputs under `TMPDIR` and leaves the working tree and `spec/` unchanged.

## Modeling note

There is no Quint model in this specification because `kogen-doctor` is a one-shot read-and-report CLI with no persisted state or concurrent protocol.
