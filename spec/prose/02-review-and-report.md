# Review and Report

This chapter defines the review rules, report format, supported routes, role validation, structured output validation, and failure isolation for `kogen-doctor`.

## REV-1: Review rules, isolated working directory, and report structure

Every review request includes these four rules verbatim:

- `F1. No wrong result: the code does something else than its name, its documentation or its callers expect. Name an input or an order of events and the wrong result it gives.`
- `F2. No hidden failure: a failure must not be answered as success, as an empty result or as a default that the caller cannot tell from a real one. Report it only where somebody would act wrongly on it.`
- `F3. No copied logic: the same function or block of at least 8 lines is not written in two places. Name both.`
- `F4. No test that cannot fail: a test must fail when the behaviour it names is broken.`

Executor review sessions run in an isolated working directory outside the repository.

Every report contains:

- Header `# Source review of <repo-dir>`
- `Model: <model>`
- Warning `Model judgments can be wrong; confirm each before acting on it.`
- For each part: `## Part <n>`, `Folders: <folders>`, `Bytes: <bytes>`, followed by either `- <finding>` lines or `The model reported no violations.`
- Final line `reviewed <done> of <total> parts`

## REV-2: Supported routes and local override precedence

- Supported review routes are executor routes `antigravity` and `claude-code`, and native provider routes `chatgpt` and `supergrok`.
- A `review` role defined in `.kogen/local/models.yaml` overrides `.kogen/models.yaml`.
- `kogen-doctor` sends review requests only to the configured route and never falls back to another route.

## REV-3: Role validation with single diagnostic and zero calls

- A missing `review` role, unsupported executor, unsupported provider, empty model or effort, or a `base_url` on a native route fails immediately with a single diagnostic line in the report (`Review failed; no judgment was made: ...`).
- Zero model requests (and zero runtime preflights) are made when role validation fails.
- The command exits `1`.

## REV-4: Strict structured `violations` JSON validation

- A completed review must submit structured JSON matching `{"violations": ["..."]}` with no additional properties.
- Unknown fields, missing `violations`, non-string array elements, and trailing JSON values are rejected.
- Repeating the same invalid submission or ending without a submission fails the part with `Review failed; no judgment was made:` and exits `1`.

## REV-5: Non-retried per-part failure isolation

- Parts are reviewed sequentially, and a failed part is not retried.
- A failure in one part records `Review failed; no judgment was made:` for that part and does not prevent subsequent parts from being reviewed.
- The final line reports `reviewed <done> of <total> parts`, and the command exits `1` whenever `<done>` is less than `<total>`.
