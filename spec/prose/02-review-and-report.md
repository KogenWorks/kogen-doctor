# 02 Review routes, structured submissions, and reports

Each selected part is reviewed once through the repository's configured `review` role against four fault rules.

**REV-1 — Four rules and report format.** Every model request contains the exact four rules (`F1`–`F4`) verbatim and asks for rule ID, file, and line. The report starts with `# Source review of <repo>`, names `Model: <model>`, warns that model judgments can be wrong, includes one `## Part <n>` section per part with `Folders:`, `Bytes:`, and either `- <finding>` lines or `The model reported no violations.`, and ends with `reviewed <done> of <total> parts`.

**REV-2 — Review role routes and local override.** Doctor reads `models.review` from `.kogen/models.yaml`, overridden wholesale by `.kogen/local/models.yaml` (or local alone). Supported routes are `antigravity` (read-only in an isolated working directory outside the repo), `claude-code` (through `kogen-executor`), and native `chatgpt`/`supergrok`. Doctor never substitutes another route.

**REV-3 — Unusable review role.** A missing `review` role, unknown executor, unsupported provider, disallowed base URL, or blank model/effort is reported once with `Review failed; no judgment was made:`, sends zero model requests, prints the part headers, ends with `reviewed 0 of <total> parts`, and exits `1`.

**REV-4 — Structured `violations` validation.** A completed review must submit a JSON object with a string array `violations`, no unknown fields, and no trailing JSON. An empty `violations` array means no findings. Missing, malformed, non-string, or extra-property submissions are rejected with feedback and fail the part if repeated, never passing as a clean review.

**REV-5 — Independent part failures.** A failed part is never retried, records `Review failed; no judgment was made:` under its section, allows subsequent parts to run, finishes with `reviewed <ok> of <total> parts`, and exits `1`.
