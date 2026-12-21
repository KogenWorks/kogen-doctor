# kogen-doctor

A check-up of a repository that finds drift and problems its own checks miss. It only reports; it never edits code.

Usage: `kogen-doctor <repo-dir> [<path>...] [--out <file>]`

Runs every check and prints the report to standard output, or writes it to the file given with `--out <file>` or `--out=<file>`. Either spelling may appear anywhere after the repository directory, before, between or after the optional paths. Optional paths, relative to the repository or absolute paths inside it, select files and folders for both model reviews. Folders include files at every depth; without paths the reviews cover the whole repository. Checks, canon commands and the module-path report always cover the whole repository. The report shows CPU utilisation per check and flags low utilisation.

The report also contains a model review of the selected Gherkin features (`*.feature` files outside `.git`) against the Room principles in the repository's `README.md`. It lists each scenario the model reports as proving behaviour a principle forbids, such as a hard stop on time or count. Both reviews use the explicitly named `review` role in the repository's model lineup, including its whole-role local override. Supported routes are Antigravity through installed `agy` in read-only mode, Claude Code through kogen-executor with its hooks, and Kogen Loop using a ChatGPT or SuperGrok subscription. Doctor does not substitute another route. If no features are selected, the principles review is not run. Missing or unsupported roles and failed, refused, malformed or incomplete requests are reported as failures, not clean judgments. A completed review must explicitly submit a structured `violations` array; an empty array means no findings, while response text alone is not a submission. Doctor sends validation errors back to the model for correction. Repeating the same invalid submission fails the review. The model can be wrong, so confirm each finding.

Doctor also requires `kogen-canon` on PATH. It obtains the repository's stack-specific rules, runs canon checks, and sends the rules and selected repository source files to the same model for a separate code review. The report includes check findings and model-reported rule violations with their locations; failures to obtain rules, run checks, or complete the model review are reported rather than treated as clean judgments. Confirm model findings before acting on them.

The linked executor revision is `a99a354cefa1a1f1f2838232ad5ef5cdfc96247c`, the coordinator revision is `58c78d64fa5ae9d7748aa19fae0c445cb9511070`, and the Loop revision is `6258bd797320`.

Run `make check` before finishing a change.
