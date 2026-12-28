Feature: Review rules, report format, harness selection, validation, and failure isolation

  @REV-1
  Scenario: Review prompt contains verbatim F1-F4 rules, runs outside repo, and formats clean and findings reports
    Given a repository with one Go file for clean and findings runs
    When I run kogen-doctor for both clean and findings modes
    Then prompts contain verbatim F1-F4 rules, cwd is outside the repo, and reports match the required structure

  @REV-2
  Scenario: Harness selection prefers Claude Code, then Antigravity, ignoring repository lineups
    Given a repository with a lineup marker and one Go file
    When I run kogen-doctor with Claude signed in, only Antigravity signed in, and oauth_token auth
    Then each run selects the expected harness and model and ignores the lineup marker

  @REV-3
  Scenario: No signed-in model fails once with zero model calls
    Given a valid repository with one Go file
    When I run kogen-doctor with neither program signed in
    Then it exits 1 with empty Model and Harness headers, one failure diagnostic, and zero model calls

  @REV-4
  Scenario: Strict violations JSON validation rejects unknown fields, missing violations, non-string items, missing submission, and trailing JSON
    Given a valid repository with one Go file
    When I run kogen-doctor for unknown field, missing violations, non-string element, missing submission, and trailing JSON modes
    Then every invalid response exits 1 with Review failed and no clean judgment

  @REV-5
  Scenario: Failing part is not retried and subsequent parts are still reviewed
    Given a two-part repository where part 1 fails and part 2 succeeds
    When I run kogen-doctor on the two-part repository
    Then it exits 1 with two model calls, part 1 failed, part 2 reviewed, and reviewed 1 of 2 parts
