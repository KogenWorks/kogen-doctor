Feature: Doctor reports a review role problem once
  This feature covers the Canon review section of kogen-doctor when no Gherkin features are selected and the review role is missing or not served by Claude Code.

  Background:
    Given report-review-role-error-once: the doctor binary is built

  Scenario: A missing review role with canon rules is reported once
    Given report-review-role-error-once: an offline repository with a README, a Go file, a passing check, no features and no review role
    And report-review-role-error-once: a kogen-canon on the PATH that returns rules
    When report-review-role-error-once: I run doctor on the repository
    Then report-review-role-error-once: the run exits with code 1
    And report-review-role-error-once: the report contains "missing review role" exactly once
    And report-review-role-error-once: the Canon review section contains "Review failed"
    And report-review-role-error-once: the Room principles review section contains "Not run: no Gherkin feature files."
    And report-review-role-error-once: the report says the check passed

  Scenario: A missing review role with empty canon rules keeps the no-rules reason
    Given report-review-role-error-once: an offline repository with a README, a Go file, a passing check, no features and no review role
    And report-review-role-error-once: a kogen-canon on the PATH that returns no rules
    When report-review-role-error-once: I run doctor on the repository
    Then report-review-role-error-once: the run exits with code 1
    And report-review-role-error-once: the report contains "missing review role" exactly once
    And report-review-role-error-once: the Canon review section contains "there are no rules for this repository"
    And report-review-role-error-once: the Canon review section does not contain "Review failed"
    And report-review-role-error-once: the Room principles review section contains "Not run: no Gherkin feature files."
    And report-review-role-error-once: the report says the check passed

  Scenario: A review role not served by Claude Code with canon rules is reported once
    Given report-review-role-error-once: an offline repository with a README, a Go file, a passing check, no features and a review role served by chatgpt
    And report-review-role-error-once: a kogen-canon on the PATH that returns rules
    When report-review-role-error-once: I run doctor on the repository
    Then report-review-role-error-once: the run exits with code 1
    And report-review-role-error-once: the report contains "review role requires executor: claude-code" exactly once
    And report-review-role-error-once: the Canon review section contains "Review failed"
    And report-review-role-error-once: the Room principles review section contains "Not run: no Gherkin feature files."
    And report-review-role-error-once: the report says the check passed

  Scenario: A review role not served by Claude Code with empty canon rules keeps the no-rules reason
    Given report-review-role-error-once: an offline repository with a README, a Go file, a passing check, no features and a review role served by chatgpt
    And report-review-role-error-once: a kogen-canon on the PATH that returns no rules
    When report-review-role-error-once: I run doctor on the repository
    Then report-review-role-error-once: the run exits with code 1
    And report-review-role-error-once: the report contains "review role requires executor: claude-code" exactly once
    And report-review-role-error-once: the Canon review section contains "there are no rules for this repository"
    And report-review-role-error-once: the Canon review section does not contain "Review failed"
    And report-review-role-error-once: the Room principles review section contains "Not run: no Gherkin feature files."
    And report-review-role-error-once: the report says the check passed
