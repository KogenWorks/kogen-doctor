Feature: Doctor reports a review role problem once
  This feature covers the report of kogen-doctor when the review role is missing or has an unsupported provider.

  Background:
    Given report-review-role-error-once: the doctor binary is built

  Scenario: A missing review role is reported once
    Given report-review-role-error-once: an offline repository with a README, a Go file and no review role
    When report-review-role-error-once: I run doctor on the repository
    Then report-review-role-error-once: the run exits with code 1
    And report-review-role-error-once: the report contains "missing review role" exactly once
    And report-review-role-error-once: the report contains "Review failed" exactly once

  Scenario: A review role with an unsupported provider is reported once
    Given report-review-role-error-once: an offline repository with a README, a Go file and a review role served by anthropic
    When report-review-role-error-once: I run doctor on the repository
    Then report-review-role-error-once: the run exits with code 1
    And report-review-role-error-once: the report contains "review role has unsupported provider anthropic" exactly once
    And report-review-role-error-once: the report contains "Review failed" exactly once
