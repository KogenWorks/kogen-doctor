# Review and Report

This chapter defines the review rules, report format, harness selection, structured output validation, and failure isolation for `kogen-doctor`.

## REV-1: Review rules, isolated working directory, and report structure

Every review request includes these four rules verbatim:

- `F1. No wrong result: the code does something else than its name, its documentation or its callers expect. Name an input or an order of events and the wrong result it gives.`
- `F2. No hidden failure: a failure must not be answered as success, as an empty result or as a default that the caller cannot tell from a real one. Report it only where somebody would act wrongly on it.`
- `F3. No copied logic: the same function or block of at least 8 lines is not written in two places. Name both.`
- `F4. No test that cannot fail: a test must fail when the behaviour it names is broken.`

Review calls run in a new empty temporary directory outside the repository.

Every report contains:

- Header `# Source review of <repo-dir>`
- `Model:` (with the model name when a harness is selected, empty otherwise)
- `Harness:` (`claude-code` or `antigravity`, empty otherwise)
- Warning `Model judgments can be wrong; confirm each before acting on it.`
- For each part: `## Part <n>`, `Folders: <folders>`, `Bytes: <bytes>`, followed by either `- <finding>` lines or `The model reported no violations.`
- Final line `reviewed <done> of <total> parts`

## REV-2: Automatic harness selection

- `kogen-doctor` ignores `.kogen/models.yaml` and `.kogen/local/models.yaml` and reads no Kogen files.
- It chooses the first signed-in program on `PATH`:
  1. `claude`, when `claude auth status --json` exits `0` with `loggedIn: true`, `apiProvider: "firstParty"`, and `authMethod` equal to `"claude.ai"` or `"oauth_token"`.
  2. `agy`, when `agy login --status` exits `0`.
- For Claude Code, the 13 API key, cloud account, and parent session environment variables are removed for both calls, `--model sonnet` and `--effort low` are passed, and `Model:` lists the sorted keys of `modelUsage` across all parts joined with `, ` (falling back to `sonnet`).
- For Antigravity, the environment is unchanged, `--model gemini-4-hydrogen`, `--effort low`, and `--mode plan` are passed without `--dangerously-skip-permissions`, and `Model:` is `gemini-4-hydrogen`.

## REV-3: No signed-in model fails once with zero calls

- When neither `claude` nor `agy` is signed in, the report has empty `Model:` and `Harness:` lines and a single diagnostic: `Review failed; no judgment was made: no signed-in model found: sign in to Claude Code (claude) or Antigravity (agy)`.
- Zero model requests are made.
- The command exits `1`.

## REV-4: Strict structured `violations` JSON validation

- Each part makes exactly one call with no correction round.
- A completed review must return structured JSON matching `{"violations": ["..."]}` with no additional properties.
- Unknown fields, missing `violations`, non-string array elements, trailing JSON values, missing structured output, and error results fail the part with `Review failed; no judgment was made:` and exit `1`.

## REV-5: Non-retried per-part failure isolation

- Parts are reviewed sequentially, and a failed part is not retried or sent to the other program.
- A failure in one part records `Review failed; no judgment was made:` for that part and does not prevent subsequent parts from being reviewed.
- The final line reports `reviewed <done> of <total> parts`, and the command exits `1` whenever `<done>` is less than `<total>`.
