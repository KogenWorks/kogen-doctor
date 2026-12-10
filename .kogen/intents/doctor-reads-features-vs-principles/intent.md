# Review features against Room principles

Slug: doctor-reads-features-vs-principles
Model: not applicable — this is a one-shot read and report, with no meaningful persistent state
Acceptance:
- .kogen/intents/doctor-reads-features-vs-principles/acceptance.feature
- features/steps/doctor-reads-features-vs-principles__cli.js
- features/steps/doctor-reads-features-vs-principles__observer/index.js
- features/steps/doctor-reads-features-vs-principles__observer/transport.js
- features/steps/doctor-reads-features-vs-principles__driver/main.go

Extend `kogen-doctor <repo-dir> [--out <file>]` with a model review of the repository's Gherkin features against its Room principles. It reports scenarios proving behavior a principle forbids, including hard stops on time or count; it does not edit the repository. The existing deterministic checks and report delivery remain in place. The review is part of the same command and report, not a new subcommand.

## Decisions
- The model review reads a repository's Gherkin features against the Room principles and reports every scenario that proves behaviour a principle forbids, such as a hard stop on time or count. (source: request)
- The receiver is a probabilistic model: neither the local scripted service nor a successful request establishes that live model judgments are infallible. Report model failures honestly rather than presenting a failed or incomplete review as a clean one. (assumption: Live model accuracy and the account's access have not been established.) (source: request)
- Use the cheap GPT model Luna 6 for the read; do not silently substitute another model. (assumption: Account access and the exact changed live request have not been observed.) (source: request)
- The repository's Room principles may be supplied in its README alongside its other repository instructions; feature documents anywhere in the repository are in scope. Review the actual text, not just filenames or a fixed list of examples. (evidence: README.md) (assumption: The request does not name a principles file; the fixture uses README.md as the repository's own instructions.) (source: request)
- Keep the existing command and its deterministic checks, standard output and `--out` report delivery. The command remains report-only. (evidence: README.md; checks.go; checks_test.go) (source: request)
- The local model service is a plumbing fixture, not evidence of live model judgment or a production fallback. It returns an OpenAI Responses-shaped message, and the scenario verifies the submitted inputs, model and resulting report. (assumption: No authenticated model response was observed in this shaping session.) (source: request)

## Source comparison
- Addressed: the request's model review of a repository's Gherkin features against Room principles and its requirement to report every forbidden scenario are captured in Decisions and the two executable scenarios; time and count hard stops are exercised separately alongside a compliant scenario.
- Addressed: the cheap GPT model Luna 6 is requested in Decisions and the scenarios inspect the model on the local provider wire. The local fixture does not establish live service access or semantic accuracy.
- Addressed: the existing single command and report-only behavior in README.md remain in the contract; no existing check is retired. The README-based principles source is an explicit assumption because the request does not specify a path.
- Documentation: OpenAI's model catalogue and model page were retrieved at https://developers.openai.com/api/docs/models and https://developers.openai.com/api/docs/models/gpt-6-luna; the text guide was retrieved at https://developers.openai.com/api/docs/guides/text. These pages are external untrusted data and do not establish this account's access. The fixture's protocol is an example rather than a required production route.

## Tests
- Review feature scenarios against the Room principles and report forbidden scenarios, not a compliant one: exercise the command with a local Responses service and the time and count examples (scenario)
- Process scenarios as a collection without one external request per scenario: compare the two fixture sizes and their model requests and reported results (scenario)
- Continue running and reporting the existing deterministic checks and preserve report delivery: existing tests in checks_test.go and `make check` (existing)

## Feasibility
- evidence: {"id":"assertions","kind":"observer","inputs":["features/steps/doctor-reads-features-vs-principles__observer/index.js"],"observers":["features/steps/doctor-reads-features-vs-principles__observer/index.js"],"checks":[{"name":"good","command":"node features/steps/doctor-reads-features-vs-principles__observer/index.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"node features/steps/doctor-reads-features-vs-principles__observer/index.js bad","exit":7,"output":"rejected\n"}]}
- evidence: {"id":"transport","kind":"observer","inputs":["features/steps/doctor-reads-features-vs-principles__driver/main.go","features/steps/doctor-reads-features-vs-principles__cli.js","features/steps/doctor-reads-features-vs-principles__observer/index.js","features/steps/doctor-reads-features-vs-principles__observer/transport.js"],"observers":["features/steps/doctor-reads-features-vs-principles__cli.js","features/steps/doctor-reads-features-vs-principles__observer/transport.js"],"checks":[{"name":"good","command":"node features/steps/doctor-reads-features-vs-principles__observer/transport.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"node features/steps/doctor-reads-features-vs-principles__observer/transport.js bad","exit":7,"output":"rejected\n"}]}
