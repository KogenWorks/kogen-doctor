# CLI and Scope

This chapter defines the caller-visible command-line interface, exit statuses, scoping, exclusions, and part packing for `kogen-doctor`.

## CLI-1: Arguments and `--out` flag positions

Usage is `kogen-doctor <repo-dir> [<path>...] [--out <file>]`.

- Missing `<repo-dir>`, a leading flag before `<repo-dir>`, unknown flags, duplicate `--out` flags, `--out` without a value, `--out` followed by a flag, or `--out=` with an empty value exit `2` and print the usage message to standard error.
- `--out <file>` and `--out=<file>` are accepted anywhere after `<repo-dir>`: before, between, or after optional path arguments.
- When `--out` is set, the report is written to `<file>` and standard output remains empty.

## CLI-2: Path validation and exit statuses

- A non-existent `<repo-dir>` or a `<repo-dir>` that is not a directory exits `2`.
- Any optional path that is missing, empty, or resolves outside `<repo-dir>` (including an existing file or directory reached via `..` or symlink) exits `2`, writes nothing to standard output, and writes no `--out` file.
- Exit `0`: every part was reviewed (including when findings are reported or oversized files are listed under `## Not reviewed`, and when zero files are selected).
- Exit `1`: a review part failed, the review role is missing or unusable, files cannot be listed or read, or `--out` cannot be written.
- Exit `2`: invalid arguments or invalid path selection.

## CLI-3: Recursive scoping and symlinked root parity

- Without optional paths, `kogen-doctor` reviews the entire repository.
- Optional paths may be relative to `<repo-dir>` or absolute paths inside it.
- Folder selections include files at every depth without matching sibling paths that only share the same string prefix (for example, `pkg` must not match `pkg2/a.go`).
- Invoking `kogen-doctor` through a symlinked `<repo-dir>` produces the same scoped selection and review results as invoking it on the real directory.

## CLI-4: File exclusions

- In a Git repository, `kogen-doctor` excludes `*.md`, `*.feature`, binary files (invalid UTF-8 or containing a NUL byte), `.git`, `.kogen/local`, and files ignored by Git.
- In a non-Git checkout, `kogen-doctor` excludes `*.md`, `*.feature`, binary files, and `.kogen/local`.
- Only the included regular text files are sent to the model.

## CLI-5: Part packing, oversized files, and empty selections

- Selected source files are packed sequentially into whole-file parts whose total file content bytes do not exceed `300,000` bytes.
- A file strictly larger than `300,000` bytes is not sent to the model and is listed under `## Not reviewed` with its path, byte count, and the `300,000` byte limit. It does not end or prevent packing of other files.
- When no files remain after scoping and exclusions, `kogen-doctor` makes zero model requests, outputs `reviewed 0 of 0 parts`, and exits `0`.
