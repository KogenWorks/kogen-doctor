# Check scenarios against the project's own rules

Slug: scenario-review-uses-project-rules
Model: not applicable — one pass over README.md and the feature files with no state kept between runs
Acceptance:
- .kogen/intents/scenario-review-uses-project-rules/acceptance.feature
- features/steps/scenario-review-uses-project-rules__cli.js

Doctor sends the whole README of a repository to a model and asks which scenarios break "the Room principles" in it, also when the README holds no such principles. After this change the review uses the rules a repository has really written down, for any repository that has both rules and scenarios, and it is skipped in one clear line for every other one.

- The rules are the sections of README.md whose heading contains the word principles or rules, in any case and at any level, each up to the next heading of the same or a higher level. A section includes its own heading line and its lower headings. A heading inside a fenced code block does not count, and a `#` line inside a fenced block does not end a section.
- The request to the model holds only these sections and the selected scenarios. It asks which scenario contradicts which rule, and asks to quote the rule. The example of a hard stop on time or on count leaves the instructions, because it is a rule of our own projects.
- Without such a section no model is called and the review is skipped with this line: ``Not run: README.md has no section on principles or rules. To run this review, add a heading such as `## Principles` to README.md and write the rules below it.``
- The feature files are looked for first. Without them the only reason given is `Not run: no Gherkin feature files.`, whether or not README.md has rules.
- The report section is called `Scenario review`. The old section title and the old reason about a missing README.md with Room principles are removed, with no alias.
- README.md of this repository explains the review under its new name, with an example of a rules section, and no longer mentions Room.

Everything else about the review stays: the review role, the selected paths, the files that are never read, the two sentences that introduce the findings or say that there are none, the failure texts and the exit status. No option or setting is added.

Earlier Intents hold the old section title, or fixtures whose README has no such heading. Their replaced feature and step files are part of this package; Build does not edit them.

## Decisions
- The review stays, for any repository that writes down rules and has scenarios (assumption: the owner confirms that the review is kept) (source: request)
- The rules come from a section of README.md whose heading contains the word principles or rules (any case, any level, up to the next heading of the same or a higher level) (evidence: review.go) (source: request)
- When several sections of README.md have such a heading, all of them are sent, in the order of the file (assumption: the owner accepts that no written rule is left out silently) (source: request)
- A README.md that is missing, or is a link and so not read, gives the same reason as one without such a section (evidence: review_test.go; scope.go) (source: request)
- A review without such a section is a skipped review: no model is called and the exit status does not change (evidence: checks.go) (source: request)
- When rules and feature files are both missing, the report gives one reason, the missing feature files (evidence: review.go) (source: request)
- A missing review role is treated as today: a review skipped for want of rules counts like one skipped for want of feature files (evidence: checks.go) (source: request)
- The request to the model holds only the rules found and the scenarios, asks which scenario contradicts which rule, and asks to quote the rule (evidence: review.go) (source: request)
- The section is called `Scenario review`, and neither the request nor the report contains the word Room; as an open limit beside this, Doctor passes on the text of the repository it checks unchanged, so that text can contain the word (evidence: review.go) (source: request)
- The skipped line names the heading to add and the file it belongs in (assumption: the owner accepts the wording shown above) (source: request)

## Source comparison
- Needs 1 to 6 and all seven acceptance items: addressed in the Decisions and in acceptance.feature, with the literals `Scenario review`, `## Principles`, `## Install`, `### Project rules`, `Not run: README.md has no section on principles or rules` and `Not run: no Gherkin feature files.` unchanged.
- Left open: the request does not say whether a heading underlined with `=` or `-` counts. This Intent neither requires nor forbids it, and no scenario tests it. The correct implementation in controls.json finds only headings written with `#`.
- Superseded: the title `Room principles review` and the reason `no README.md with Room principles`.
- Earlier expectations the request lists: replaced for doctor-cli-out-flag-position-and-equals, doctor-exclude-private-review-inputs, doctor-let-model-reviews-finish, doctor-reads-features-vs-principles, doctor-report-invalid-executor-without-rules, doctor-review-through-executor-v3, doctor-uses-canon-rules-and-checks, report-review-role-error-once, honor-supported-review-routes, doctor-model-review-reject-unknown-fields, doctor-review-takes-folders-or-files and doctor-symlinked-root-review-parity. Only the title and the fixture README change; every other assertion stays.
- Not listed by the request but false for the same reason: doctor-exit-status-reflects-findings, which names the old title and needs a heading in its fixture.
- Several scenarios of these earlier Intents already fail today for reasons that have nothing to do with this change, such as a retired model endpoint; they are not repaired here.

## Tests
- Which README sections are rules (case, level, lower headings kept, end at the same or a higher heading, several sections, fenced blocks, no such heading): a new table-driven test of the rule sections in review_test.go (unit)
- Without a section the review is skipped with the new reason, and with both missing the reason is the feature files: update TestReviewPrinciplesSkipped and TestReviewPrinciplesDoesNotFollowReadmeSymlink in review_test.go (integration)
- With rules and scenarios the review runs as before: give the README a rules heading in TestReviewPrinciplesFailures in review_test.go, in TestExecutorReviewResults, TestNativeReviewRoleDoesNotStartClaude and TestAntigravityReviewUsesIsolatedWorkingDirectory in model_review_test.go, in TestIgnoreLookupFailureClosesReviews in private_review_test.go and in TestOutputFlagForms and TestScopedRunKeepsWholeRepositoryChecks in checks_test.go (integration)
- A skipped review is no cause of status 1: TestExitCauses in checks_test.go (existing)
- What the program sends and reports, and the README: acceptance.feature (scenario)
- none: no scenario with two record counts, because the review still puts every selected feature file into one single model request, so the number of requests cannot grow with the number of scenarios

## One-time proofs
- Room is gone from the code and the README: `! grep -nw Room *.go README.md`

## Proof size
The feature has one short scenario for each acceptance case of the request, one for the missing review role and one for the README. They share one step file. It carries its own stub kogen-canon and recording review program, because an Intent may not use the step files of another Intent.

## Feasibility
- none
