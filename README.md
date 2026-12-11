# kogen-doctor

A check-up of a repository that finds drift and problems its own checks miss. It only reports; it never edits code.

Usage: `kogen-doctor <repo-dir> [--out <file>]`

Runs every check and prints the report to standard output, or writes it to the file given with `--out`.

The report also contains a model review of the repository's Gherkin features (every `*.feature` file outside `.git`) against the Room principles in the repository's `README.md`. It lists each scenario the model reports as proving behaviour a principle forbids, such as a hard stop on time or count. The review sends the README and all features in one request to OpenAI's `gpt-6-luna` model through the Responses API, using `OPENAI_API_KEY`. If the key is missing or the request fails or is incomplete, the report says the review failed instead of presenting it as clean. The model can be wrong, so confirm each finding.

Doctor also requires `kogen-canon` on PATH. It obtains the repository's stack-specific rules, runs canon checks, and sends the rules and repository source files to the same model for a separate code review. The report includes check findings and model-reported rule violations with their locations; failures to obtain rules, run checks, or complete the model review are reported rather than treated as clean judgments. Confirm model findings before acting on them.

Run `make check` before finishing a change.
