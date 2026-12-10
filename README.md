# kogen-doctor

A check-up of a repository that finds drift and problems its own checks miss. It only reports; it never edits code.

Usage: `kogen-doctor <repo-dir> [--out <file>]`

Runs every check and prints the report to standard output, or writes it to the file given with `--out`.

Run `make check` before finishing a change.
