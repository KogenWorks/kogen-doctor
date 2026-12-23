# kogen-doctor

A check-up of a repository's source that finds faults its own checks miss. It only reports; it never edits code.

Usage: `kogen-doctor <repo-dir> [<path>...] [--out <file>]`

A model reviews the source against four rules: no wrong result, no hidden failure, no copied logic and no test that cannot fail. The report goes to standard output, or to the file given with `--out <file>` or `--out=<file>`. Either spelling may appear anywhere after the repository directory, before, between or after the optional paths.

## What is reviewed

The source is every text file except `*.md` and `*.feature` files, without the files Git ignores and without `.kogen/local`. Optional paths, relative to the repository or absolute paths inside it, select files and folders. Folders include files at every depth; without paths the review covers the whole repository.

The source is reviewed in parts. A part is a run of whole files whose contents total at most 300,000 bytes. Each part is one review session, one after the other, and a failed part is not started again. A file above 300,000 bytes is not sent; the report names it under `Not reviewed`.

The report names the model and gives, for each part, its folders, its size and the violations the model reported, each with its rule, file and line. Its last line says how many parts were reviewed. The model can be wrong, so confirm each finding.

## The review role

The review uses the explicitly named `review` role in the repository's model lineup, including its whole-role local override. Supported routes are Antigravity through installed `agy` in read-only mode, Claude Code through kogen-executor with its hooks, and Kogen Loop using a ChatGPT or SuperGrok subscription. Doctor does not substitute another route. A missing or unsupported role is reported once and nothing is sent. Failed, refused, malformed or incomplete requests are reported as failures, not clean judgments. A completed review must explicitly submit a structured `violations` array; an empty array means no findings, while response text alone is not a submission. Doctor sends validation errors back to the model for correction. Repeating the same invalid submission fails the review.

## Exit status

Findings and files above the limit do not change the status.

- `0`: every part was reviewed.
- `1`: a part failed, the review role is unusable, the files cannot be listed or read, or the report cannot be written.
- `2`: wrong arguments.

Run `make check` before finishing a change.
