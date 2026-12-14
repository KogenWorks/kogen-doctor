# kogen-doctor

A check-up of a repository that finds drift and problems its own checks miss. It only reports; it never edits code.

Usage: `kogen-doctor <repo-dir> [<path>...] [--out <file>]`

Runs every check and prints the report to standard output, or writes it to the file given with `--out <file>` or `--out=<file>`. Either spelling may appear anywhere after the repository directory, before, between or after the optional paths. Optional paths, relative to the repository or absolute paths inside it, select files and folders for both model reviews. Folders include files at every depth; without paths the reviews cover the whole repository. Checks, canon commands and the module-path report always cover the whole repository.

The report also contains a model review of the selected Gherkin features (`*.feature` files outside `.git`) against the Room principles in the repository's `README.md`. It lists each scenario the model reports as proving behaviour a principle forbids, such as a hard stop on time or count. The review sends the README and selected features in one request through kogen-executor's Claude Code executor, using the `review` role in the repository's model lineup. If no features are selected, the review is not run. If the role is missing or the request fails or is incomplete, the report says the review failed instead of presenting it as clean. The model can be wrong, so confirm each finding.

Doctor also requires `kogen-canon` on PATH. It obtains the repository's stack-specific rules, runs canon checks, and sends the rules and selected repository source files to the same model for a separate code review. The report includes check findings and model-reported rule violations with their locations; failures to obtain rules, run checks, or complete the model review are reported rather than treated as clean judgments. Confirm model findings before acting on them.

Run `make check` before finishing a change.
