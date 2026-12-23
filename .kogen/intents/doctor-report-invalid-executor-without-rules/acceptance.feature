Feature: Doctor reports an unusable review role
  This feature covers kogen-doctor when one source file is in scope and the review role is missing or has an unsupported provider.

  Background:
    Given doctor-report-invalid-executor-without-rules: the doctor binary is built

  Scenario: A review role with an unsupported provider fails the run and the report names the problem
    Given doctor-report-invalid-executor-without-rules: a repository with a README and a source file under selected, whose review role is served by anthropic
    When doctor-report-invalid-executor-without-rules: I run doctor on the repository with only "selected/src/main.rs" in scope
    Then doctor-report-invalid-executor-without-rules: the run exits with code 1
    And doctor-report-invalid-executor-without-rules: the report says the review failed and contains "review role has unsupported provider anthropic"
    And doctor-report-invalid-executor-without-rules: the last line of the report is "reviewed 0 of 1 parts"

  Scenario: A lineup without a review role fails the run and the report names the problem
    Given doctor-report-invalid-executor-without-rules: a repository with a README and a source file under selected, whose lineup has no review role
    When doctor-report-invalid-executor-without-rules: I run doctor on the repository with only "selected/src/main.rs" in scope
    Then doctor-report-invalid-executor-without-rules: the run exits with code 1
    And doctor-report-invalid-executor-without-rules: the report says the review failed and contains "missing review role"
    And doctor-report-invalid-executor-without-rules: the last line of the report is "reviewed 0 of 1 parts"

  Scenario: A Claude Code review role without source in scope passes
    Given doctor-report-invalid-executor-without-rules: a repository with a README and a source file under selected, whose review role is served by Claude Code
    When doctor-report-invalid-executor-without-rules: I run doctor on the repository with only "README.md" in scope
    Then doctor-report-invalid-executor-without-rules: the run exits with code 0
    And doctor-report-invalid-executor-without-rules: the report does not say the review failed
    And doctor-report-invalid-executor-without-rules: the last line of the report is "reviewed 0 of 0 parts"
