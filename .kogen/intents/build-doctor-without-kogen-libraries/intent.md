# Build doctor without kogen libraries

Slug: build-doctor-without-kogen-libraries
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### build-doctor-without-kogen-libraries

Depends-on: doctor-runs-without-lineup

### Problem
Doctor is its own tool, but after the change it depends on, it still requires `github.com/KogenAI/kogen-loop`, a module of the former organisation name, for interrupt handling and command groups. That module declares the `KogenAI` path itself, so changing only the path in Doctor's `go.mod` cannot build.

Doctor has no configuration, and `README.md` does not say so.

### Need
- Doctor requires no Kogen module: `go.mod` and `go.sum` name nothing under `KogenAI`, and non-test and test code import none. The standard library replaces what `kogen-loop` provided.
- Behaviour is unchanged: SIGINT, SIGTERM and SIGHUP end the started reviewer process group (SIGTERM, then SIGKILL after 5 seconds), Doctor prints `interrupted by <signal>` and exits 130, 143 or 129. Only the first signal counts.
- `README.md` states this sentence: Doctor has no configuration file. It keeps the install line `go install github.com/KogenWorks/kogen-doctor@latest`.
- Unit tests, the living spec under `spec/` and `spec/check.sh` stay green without the removed module.
- Unchanged: command line, rules, model choice, report and exit statuses.

### Acceptance
Run from the repository root. Each fails today.

```sh
deps=$(go list -deps -test ./...) && ! printf '%s\n' "$deps" | grep -q 'github.com/KogenAI/' && ! grep -q 'KogenAI' go.mod go.sum
```

```sh
grep -qF 'Doctor has no configuration file' README.md && grep -qF 'go install github.com/KogenWorks/kogen-doctor@latest' README.md
```
