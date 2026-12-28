# kogen-doctor

A check-up of a repository's source that finds faults its own checks miss. It only reports; it never edits code.

Doctor has no configuration file.

## Install

```sh
go install github.com/KogenWorks/kogen-doctor@latest
```

## Run

```sh
kogen-doctor .
```

Usage: `kogen-doctor <repo-dir> [<path>...] [--out <file>]`

A model reviews the source against four rules: no wrong result, no hidden failure, no copied logic and no test that cannot fail. The report goes to standard output, or to the file given with `--out <file>` or `--out=<file>`. Either spelling may appear anywhere after the repository directory, before, between or after the optional paths.

## Sign-in and data sent

`kogen-doctor` uses the first signed-in CLI it finds on `PATH`, with no configuration file and no switch to override the choice:

1. Claude Code (`claude`), when `claude auth status --json` reports `loggedIn: true`, `apiProvider: "firstParty"` and `authMethod` equal to `"claude.ai"` or `"oauth_token"`.
2. Antigravity (`agy`), when `agy login --status` exits `0`.

Sign in to one of those programs before running `kogen-doctor`. The selected source files are sent to that provider (Anthropic for Claude Code, Google for Antigravity) for review. When neither program is signed in, nothing is sent and `kogen-doctor` exits `1`.

## What is reviewed

The source is every text file except `*.md` and `*.feature` files, without the files Git ignores and without `.kogen`. Optional paths, relative to the repository or absolute paths inside it, select files and folders. Folders include files at every depth; without paths the review covers the whole repository.

The source is reviewed in parts. A part is a run of whole files whose contents total at most 300,000 bytes. Each part is one call, one after the other, and a failed part is not retried or sent to the other program. A file above 300,000 bytes is not sent; the report names it under `Not reviewed`.

The report names the model and harness (`claude-code` or `antigravity`) and gives, for each part, its folders, its size and the violations the model reported, each with its rule, file and line. Its last line says how many parts were reviewed. The model can be wrong, so confirm each finding.

## Exit status

Findings and files above the limit do not change the status.

- `0`: every part was reviewed.
- `1`: a part failed, no signed-in model was found, the files cannot be listed or read, or the report cannot be written.
- `2`: wrong arguments.

Run `make check` before finishing a change.
