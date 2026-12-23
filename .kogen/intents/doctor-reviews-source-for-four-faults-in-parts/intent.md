# Review source for four faults in parts

Slug: doctor-reviews-source-for-four-faults-in-parts
Model: not applicable — the parts are computed once and reviewed in order, and no state survives a run
Acceptance:
- .kogen/intents/doctor-reviews-source-for-four-faults-in-parts/acceptance.feature
- features/steps/doctor-reviews-source-for-four-faults-in-parts__cli.js

Doctor only reviews source. One model review with four fixed rules replaces the Scenario review and the review with the rules of kogen-canon. The declared checks with Credo and CPU use, both kogen-canon calls and the Scenario review go, with their code, tests and README text. Doctor needs neither kogen-canon nor .kogen/project.yaml. The option of kogen-canon that gives rules for the phase doctor stays in kogen-canon.

The request to the model holds the five lines of rules in acceptance.feature word for word in place of Canon's rules. As today, it asks for the rule ID, file and line of each violation, and gives each file as `File <path>:` followed by its content.

The report is built like this:

- a title line that names the repository, then `Model: <model>` and the existing note `Model judgments can be wrong; confirm each before acting on it.`;
- per part the heading `## Part 1` (2, 3 and so on), a line `Folders: <folders, separated by a comma and a space>`, a line `Bytes: <number>`, and then one `- <finding>` line per finding, or `The model reported no violations.`, or `Review failed; no judgment was made: <reason>`, each block separated by an empty line. The folder of a file at the root of the repository is `.`;
- if there are files above the limit, `## Not reviewed` with one line per file: its path, its size in bytes and the reason, which names the limit of 300000 bytes;
- the last line, `reviewed 2 of 3 parts` with the real numbers.

When the review role is unusable or the files cannot be listed or read, the line `Review failed; no judgment was made: <reason>` stands once above the parts, no request is made, and the last line still counts the parts that are known.

Build deletes canon.go and review.go and puts the choice of source, the parts and the report in source_review.go. checks.go keeps `run` with its arguments. model_review.go and scope.go keep their behaviour, and `modelReview` keeps its signature, because model_review_cancel_test.go stays. README.md describes only what is left and gives each status on its own line: `0`: every part was reviewed. `1`: a part failed, the review role is unusable, the files cannot be listed or read, or the report cannot be written. `2`: wrong arguments.

Tests: checks_test.go keeps only the tests of usage, `--out` and invalid paths, without checks in their fixtures. canon_test.go and review_test.go go; the symlink test of the sources and the helper writeFiles move to source_review_test.go. model_review_test.go and private_review_test.go move to the source review and keep the names of their tests, because doctor-let-model-reviews-finish runs four of them by name. review_goal_test.go, scope_test.go and model_review_cancel_test.go stay unchanged.

The reference implementation in controls.json empties canon.go and review.go where Build deletes them, and leaves out the Go tests.

Twelve earlier Intents stay with a changed feature file and changed step files, all in this package. The following ten Intents test only what is removed. Build deletes their files.

This change retires .kogen/intents/doctor-checks-credo/acceptance.feature.
This change retires .kogen/intents/doctor-checks-credo/controls.json.
This change retires .kogen/intents/doctor-checks-credo/intent.md.
This change retires features/steps/doctor-checks-credo__cli.js.
This change retires .kogen/intents/doctor-checks-report/acceptance.feature.
This change retires .kogen/intents/doctor-checks-report/controls.json.
This change retires .kogen/intents/doctor-checks-report/intent.md.
This change retires features/steps/doctor-checks-report__cli.js.
This change retires .kogen/intents/doctor-flags-low-cpu-utilisation/acceptance.feature.
This change retires .kogen/intents/doctor-flags-low-cpu-utilisation/controls.json.
This change retires .kogen/intents/doctor-flags-low-cpu-utilisation/intent.md.
This change retires features/steps/doctor-flags-low-cpu-utilisation__cli.js.
This change retires .kogen/intents/doctor-let-declared-checks-finish/acceptance.feature.
This change retires .kogen/intents/doctor-let-declared-checks-finish/controls.json.
This change retires .kogen/intents/doctor-let-declared-checks-finish/intent.md.
This change retires features/steps/doctor-let-declared-checks-finish__runner.js.
This change retires .kogen/intents/simplify-kogen-doctor/acceptance.feature.
This change retires .kogen/intents/simplify-kogen-doctor/controls.json.
This change retires .kogen/intents/simplify-kogen-doctor/intent.md.
This change retires features/steps/simplify-kogen-doctor__cli.js.
This change retires .kogen/intents/kogen-doctor-one-command/acceptance.feature.
This change retires .kogen/intents/kogen-doctor-one-command/controls.json.
This change retires .kogen/intents/kogen-doctor-one-command/intent.md.
This change retires features/steps/kogen-doctor-one-command__cli.js.
This change retires .kogen/intents/doctor-retain-duplicate-code-findings/acceptance.feature.
This change retires .kogen/intents/doctor-retain-duplicate-code-findings/controls.json.
This change retires .kogen/intents/doctor-retain-duplicate-code-findings/intent.md.
This change retires features/steps/doctor-retain-duplicate-code-findings__cli.js.
This change retires .kogen/intents/doctor-uses-canon-rules-and-checks/acceptance.feature.
This change retires .kogen/intents/doctor-uses-canon-rules-and-checks/canon-fixtures.json.
This change retires .kogen/intents/doctor-uses-canon-rules-and-checks/controls.json.
This change retires .kogen/intents/doctor-uses-canon-rules-and-checks/intent.md.
This change retires features/steps/doctor-uses-canon-rules-and-checks__cli.js.
This change retires features/steps/doctor-uses-canon-rules-and-checks__support/driver.go.
This change retires features/steps/doctor-uses-canon-rules-and-checks__support/index.js.
This change retires features/steps/doctor-uses-canon-rules-and-checks__support/observer.js.
This change retires .kogen/intents/doctor-reads-features-vs-principles/acceptance.feature.
This change retires .kogen/intents/doctor-reads-features-vs-principles/controls.json.
This change retires .kogen/intents/doctor-reads-features-vs-principles/intent.md.
This change retires features/steps/doctor-reads-features-vs-principles__cli.js.
This change retires features/steps/doctor-reads-features-vs-principles__driver/main.go.
This change retires features/steps/doctor-reads-features-vs-principles__observer/index.js.
This change retires features/steps/doctor-reads-features-vs-principles__observer/transport.js.
This change retires .kogen/intents/scenario-review-uses-project-rules/acceptance.feature.
This change retires .kogen/intents/scenario-review-uses-project-rules/controls.json.
This change retires .kogen/intents/scenario-review-uses-project-rules/intent.md.
This change retires .kogen/intents/scenario-review-uses-project-rules/protected-changes.json.
This change retires features/steps/scenario-review-uses-project-rules__cli.js.

## Decisions
- Doctor only reviews source, and its request holds the four rules word for word in place of Canon's rules (evidence: canon.go) (source: request)
- Source is what the Canon review sends today: selected text files except .md and .feature, without private and ignored files (evidence: canon.go; scope.go) (source: request)
- A part is a run of whole files, in the order Doctor walks them today, whose contents total at most 300,000 bytes; only the contents count, not the line with the path (evidence: scope.go) (source: request)
- A file that would exceed the limit starts the next part, and a file above 300,000 bytes is never sent and ends no part (source: request)
- Each part is one review session, one after the other, and a failed part is not started again; corrections of a malformed answer stay inside the session of the part (evidence: model_review.go) (source: request)
- The selected paths and the limit of a part alone bound the cost of a run: no time limit, no cap on parts, no option; the limit is a constant (source: request)
- Status 0 means that every part was reviewed, 1 that a part failed, the review role is unusable, the files cannot be listed or read, or the report cannot be written, and 2 wrong arguments; findings and files above the limit do not change it (source: request)
- An unusable role is reported once, before any request, and the last line then counts 0 reviewed parts of the parts found (evidence: model_review.go) (source: request)
- With a usable role and no source selected there is no request, the last line is `reviewed 0 of 0 parts` and the status is 0 (source: request)
- A repository argument that is no existing directory is a wrong argument with status 2 and one line on standard error, as it ends today through the missing configuration file (evidence: checks.go; scope.go) (source: request)
- Selection by path, the review role and its routes, the refusal of malformed answers, interruption and `--out` stay; an interrupted run writes no report (evidence: checks.go; model_review.go; scope.go) (source: request)
- doctor-drops-old-module-path-audit is not in the request's list, but its scenarios assert a declared check, two review sections and `passed 1 of 1`; its first scenario moves to the new report and its second one, on a failing check, goes (evidence: .kogen/intents/doctor-drops-old-module-path-audit/acceptance.feature) (source: request)
- Where a changed earlier scenario still expected Doctor to refuse a ChatGPT role or to call api.openai.com, its fixture now uses an unsupported provider or the stand-in for Claude Code, because Doctor supports the ChatGPT route today (evidence: model_review.go; features/steps/doctor-review-takes-folders-or-files__cli.js; features/steps/report-review-role-error-once__cli.js) (source: request)
- The fixture of doctor-model-review-reject-unknown-fields copies the loop module so that it can be written and adds the import it uses; its assertions stay as strict as they are (evidence: features/steps/doctor-model-review-reject-unknown-fields__cli.js) (source: request)
- In doctor-let-model-reviews-finish the assertion that the unit test files equal an old commit goes, because the request moves these files; the tests it runs by name stay (evidence: features/steps/doctor-let-model-reviews-finish__cli.js; model_review_test.go) (source: request)

## Source comparison
- Needs 1 to 7: addressed in the prose, the Decisions and acceptance.feature, with the text of the rules, `## Part 1`, `Review failed; no judgment was made:`, `## Not reviewed`, `reviewed 2 of 3 parts`, `reviewed 0 of 0 parts` and `--out` unchanged.
- Acceptance items 1 to 6: one scenario each with the number of the item.
- Acceptance item 7: a scenario for the three statuses, one-time proofs for the removed text, and the configured checks of the project.
- Superseded: status 1 for a failed check or a kogen-canon finding, the line of causes above `passed N of M`, and that line itself.
- The measurements of 23 December are the reason for the change and need no proof.

## Tests
- The request holds the four rules, whole files and nothing else: acceptance.feature, items 1 and 6 (scenario)
- Parts follow the order of the files, hold at most 300,000 bytes and pass over larger files: acceptance.feature, items 2 and 3 and the scenario on the exact limit (scenario)
- The bounds of a part at 300,000 and 300,001 bytes, and its folders and bytes: a table test in source_review_test.go (unit)
- A failed part does not stop the others and is not started again: acceptance.feature, item 4 (scenario)
- An unusable role is reported once and nothing is sent: acceptance.feature, item 5 (scenario)
- Files that cannot be listed give status 1: the test of the failed ignore lookup in private_review_test.go, moved to the source review (integration)
- A repository argument that is no directory gives status 2: the tests of invalid paths in checks_test.go (integration)
- A report that cannot be written gives status 1: TestOutputWriteFailure in checks_test.go without its check (integration)
- The number of requests does not grow with the number of small files: acceptance.feature with 10 and 100 files (scenario)
- Private and ignored files stay out of the sources: private_review_test.go for the source review (integration)
- Routes, malformed answers and the local role stay: model_review_test.go for the source review and review_goal_test.go (existing)
- README.md gives the three statuses: acceptance.feature, item 7 (scenario)

## One-time proofs
- README.md does not name what was removed: `! grep -niE 'kogen-canon|scenario review|credo|cpu|utilisation|gherkin|principles|project\.yaml' README.md`
- The program does not name what was removed: `! grep -nE 'kogen-canon|kogen_credo|project\.yaml|reviewPrinciples|reviewCanon|runCheck' $(ls *.go | grep -v _test.go)`
- The files of the removed reviews are deleted: `for f in canon.go review.go canon_test.go review_test.go; do test ! -e "$f" || exit 1; done`
- The files of the ten retired Intents are deleted: `! find .kogen/intents features/steps -type f | grep -E '/(doctor-checks-credo|doctor-checks-report|doctor-flags-low-cpu-utilisation|doctor-let-declared-checks-finish|simplify-kogen-doctor|kogen-doctor-one-command|doctor-retain-duplicate-code-findings|doctor-uses-canon-rules-and-checks|doctor-reads-features-vs-principles|scenario-review-uses-project-rules)(/|__)'`

## Proof size
The new proof is one feature file and one step file with a stand-in for the model program. The rest of the package is the whole content of the earlier feature and step files whose assertions this change makes false.

## Feasibility
- none
