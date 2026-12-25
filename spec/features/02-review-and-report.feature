Feature: Review rules, report format, routes, validation, and failure isolation

  @REV-1
  Scenario: Review prompt contains verbatim F1-F4 rules, runs outside repo, and formats clean and findings reports
    Given a repository configured for antigravity review with a clean run and a findings run
    When I run kogen-doctor for both clean and findings modes
    Then prompts contain verbatim F1-F4 rules, cwd is outside the repo, and reports match the required structure

  @REV-2
  Scenario: Supported executor and native routes work with local override winning and no fallback
    Given repositories configured for antigravity, claude-code, chatgpt, supergrok, and local override
    When I run kogen-doctor across all supported routes
    Then each route receives only its own request with the configured model and effort and no fallback occurs

  @REV-3
  Scenario: Missing or invalid review roles fail once with zero model calls
    Given repositories with missing, unsupported executor, unsupported provider, empty model, empty effort, and native base_url roles
    When I run kogen-doctor on each invalid-role repository
    Then each run exits 1 with a single failure diagnostic and zero model calls

  @REV-4
  Scenario: Strict violations JSON validation rejects unknown fields, missing violations, non-string items, and trailing JSON
    Given a repository configured for antigravity review returning malformed structured outputs
    When I run kogen-doctor for unknown field, missing violations, non-string element, missing submission, and trailing JSON modes
    Then every invalid response exits 1 with Review failed and no clean judgment

  @REV-5
  Scenario: Failing part is not retried and subsequent parts are still reviewed
    Given a two-part repository where part 1 fails and part 2 succeeds
    When I run kogen-doctor on the two-part repository
    Then it exits 1 with two model calls, part 1 failed, part 2 reviewed, and reviewed 1 of 2 parts
