Feature: Doctor reports an unusable review executor when canon returns no rules
  This feature covers the canon review of kogen-doctor when kogen-canon succeeds with empty rules and no feature files are in scope.

  Background:
    Given doctor-report-invalid-executor-without-rules: the doctor binary is built

  Scenario: A review role that is not served by Claude Code fails the run and the report names both problems
    Given doctor-report-invalid-executor-without-rules: a repository with a passing check, a README and a source file under selected, whose review role is served by chatgpt
    And doctor-report-invalid-executor-without-rules: a kogen-canon on the PATH that succeeds with no rules
    When doctor-report-invalid-executor-without-rules: I run doctor on the repository with only that source file in scope
    Then doctor-report-invalid-executor-without-rules: the run exits with code 1
    And doctor-report-invalid-executor-without-rules: the Canon review section says the code review was not run and contains "review role requires executor: claude-code"
    And doctor-report-invalid-executor-without-rules: the Canon review section says the code review was not run and contains "there are no rules for this repository"
    And doctor-report-invalid-executor-without-rules: the Room principles review section says "Not run: no Gherkin feature files."
    And doctor-report-invalid-executor-without-rules: the report says the check passed

  Scenario: A lineup without a review role still fails the run and the report names both problems
    Given doctor-report-invalid-executor-without-rules: a repository with a passing check, a README and a source file under selected, whose lineup has no review role
    And doctor-report-invalid-executor-without-rules: a kogen-canon on the PATH that succeeds with no rules
    When doctor-report-invalid-executor-without-rules: I run doctor on the repository with only that source file in scope
    Then doctor-report-invalid-executor-without-rules: the run exits with code 1
    And doctor-report-invalid-executor-without-rules: the Canon review section says the code review was not run and contains "missing review role"
    And doctor-report-invalid-executor-without-rules: the Canon review section says the code review was not run and contains "there are no rules for this repository"
    And doctor-report-invalid-executor-without-rules: the Room principles review section says "Not run: no Gherkin feature files."

  Scenario: A Claude Code review role with empty rules passes and says the code review was not run
    Given doctor-report-invalid-executor-without-rules: a repository with a passing check, a README and a source file under selected, whose review role is served by Claude Code
    And doctor-report-invalid-executor-without-rules: a kogen-canon on the PATH that succeeds with no rules
    When doctor-report-invalid-executor-without-rules: I run doctor on the repository with only that source file in scope
    Then doctor-report-invalid-executor-without-rules: the run exits with code 0
    And doctor-report-invalid-executor-without-rules: the Canon review section says the code review was not run and contains "there are no rules for this repository"
    And doctor-report-invalid-executor-without-rules: the Room principles review section says "Not run: no Gherkin feature files."
    And doctor-report-invalid-executor-without-rules: the report says the check passed
