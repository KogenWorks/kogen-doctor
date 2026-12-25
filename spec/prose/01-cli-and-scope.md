# 01 CLI, scoping, exclusions, and partitioning

`kogen-doctor <repo-dir> [<path>...] [--out <file>]` selects source files inside a repository and packs them into bounded review parts.

**CLI-1 — Arguments and `--out` option.** `--out <file>` and `--out=<file>` are accepted anywhere after `<repo-dir>` (before, between, or after optional paths). Missing `<repo-dir>`, leading flag arguments, unknown flags, duplicate or empty `--out`, a missing or non-directory `<repo-dir>`, or a selected path that does not exist or escapes `<repo-dir>` exits `2` with empty standard output, nothing written to `--out`, and one line on standard error (syntax errors print `usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]`).

**CLI-2 — Report destination and exit status.** The report is written to standard output or to `--out`. Exit status is `0` when every part was reviewed (reported violations and oversized files do not change status `0`), and `1` when a part fails, the review role is unusable, files cannot be listed or read, or `--out` cannot be written. A failed review still writes its complete report when `--out` is writable.

**CLI-3 — Path scoping and symlinked roots.** Without optional paths, the whole repository is selected. Optional relative or absolute paths inside `<repo-dir>` restrict review to those files and folders at every depth without matching sibling folders that merely share a prefix. Passing a symbolic link to `<repo-dir>` selects the same files as the physical directory.

**CLI-4 — Exclusions.** `.md` files, `.feature` files, binary or invalid-UTF-8 files, `.git`, `.kogen/local`, and Git-ignored files (root and nested `.gitignore`) are never sent to a model, even when explicitly named as paths. Checkouts without `.git` still exclude `.kogen/local`, `.md`, and `.feature`.

**CLI-5 — Part size limit and empty selection.** Selected files are packed whole in walk order into parts of at most `300,000` bytes. A file over `300,000` bytes is never sent, ends no part, and appears under `## Not reviewed` with its byte size and the `300000` limit. When no reviewable source file is selected, no model request is made, the report ends with `reviewed 0 of 0 parts`, and exit status is `0`.
