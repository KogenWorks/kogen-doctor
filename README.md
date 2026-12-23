# kogen-doctor

A check-up of a repository that finds drift and problems its own checks miss. It only reports; it never edits code.

Usage: `kogen-doctor <repo-dir> [<path>...] [--out <file>]`

Runs every check and prints the report to standard output, or writes it to the file given with `--out <file>` or `--out=<file>`. Either spelling may appear anywhere after the repository directory, before, between or after the optional paths. Optional paths, relative to the repository or absolute paths inside it, select files and folders for both model reviews. Folders include files at every depth; without paths the reviews cover the whole repository. Checks and canon commands always cover the whole repository. The module-path report is for Kogen's own components: it appears only in a repository that has to do with them, and it covers the whole repository. The report shows CPU utilisation per check and flags low utilisation.

The exit status says what Doctor found:

- `0`: every check passed, kogen-canon reported nothing, and nothing that was supposed to run failed to run.
- `1`: a check failed, kogen-canon reported a finding or failed to run, an old module path was found, or a review failed or its review role is unusable.
- `2`: Doctor could not start: wrong arguments or unreadable configuration.

With status 1 the line above `passed N of M` names each cause and its number. What a model reports does not change the status.

The report also contains a `Scenario review`: a model compares the scenarios in the selected Gherkin features (`*.feature` files outside `.git`) with the rules the repository has written down, and lists each scenario it reports as contradicting one of them. The rules are every section of the repository's `README.md` whose heading contains the word "principles" or "rules", in any case and at any level, each up to the next heading of the same or a higher level. Write the heading with `#`; a heading inside a fenced code block does not count. For example:

```markdown
## Principles

- A long import is never stopped because of the time it takes.
- Every failed payment is shown to the customer.
```

Only these sections and the selected scenarios are sent to the model. Without feature files, or without such a section, the Scenario review is not run: the report says why, and that is not a failure.

Both reviews use the explicitly named `review` role in the repository's model lineup, including its whole-role local override. Supported routes are Antigravity through installed `agy` in read-only mode, Claude Code through kogen-executor with its hooks, and Kogen Loop using a ChatGPT or SuperGrok subscription. Doctor does not substitute another route. Missing or unsupported roles and failed, refused, malformed or incomplete requests are reported as failures, not clean judgments. A completed review must explicitly submit a structured `violations` array; an empty array means no findings, while response text alone is not a submission. Doctor sends validation errors back to the model for correction. Repeating the same invalid submission fails the review. The model can be wrong, so confirm each finding.

Doctor also requires `kogen-canon` on PATH. It obtains the repository's stack-specific rules, runs canon checks, and sends the rules and selected repository source files to the same model for a separate code review. The report includes check findings and model-reported rule violations with their locations; failures to obtain rules, run checks, or complete the model review are reported rather than treated as clean judgments. When kogen-canon has no rules for the repository, the code review is not run, which is not a failure. Confirm model findings before acting on them.

Run `make check` before finishing a change.
