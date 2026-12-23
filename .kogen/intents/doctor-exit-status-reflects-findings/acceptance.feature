Feature: Doctor's exit status reflects what it found
  This feature runs the built Doctor on fixture repositories that name a review role, with a recording review program in place of the model.

  Background:
    Given doctor-exit-status-reflects-findings: Doctor is built
    And doctor-exit-status-reflects-findings: a repository with a README, a feature file, a source file and a review role

  Scenario: Everything passes
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 0
    And doctor-exit-status-reflects-findings: the review program was asked 1 time
    And doctor-exit-status-reflects-findings: the last line of the report is "reviewed 1 of 1 parts"

  Scenario: A failed review gives status 1
    Given doctor-exit-status-reflects-findings: the review program fails every request
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the report contains "Review failed; no judgment was made:"
    And doctor-exit-status-reflects-findings: the last line of the report is "reviewed 0 of 1 parts"

  Scenario: A report file is complete when the review fails
    Given doctor-exit-status-reflects-findings: the review program fails every request
    When doctor-exit-status-reflects-findings: I run Doctor on the repository with "--out" and a report file
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the report has these sections in this order:
      | Part 1 |
    And doctor-exit-status-reflects-findings: the report contains "Review failed; no judgment was made:"
    And doctor-exit-status-reflects-findings: the last line of the report is "reviewed 0 of 1 parts"

  Scenario: Violations reported by the model do not change the status
    Given doctor-exit-status-reflects-findings: the model reports these violations:
      | violation                  |
      | F1 main.go:1 first breach  |
      | F2 main.go:3 second breach |
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 0
    And doctor-exit-status-reflects-findings: the report contains "F1 main.go:1 first breach"
    And doctor-exit-status-reflects-findings: the report contains "F2 main.go:3 second breach"

  Scenario: The README lists the three statuses
    When doctor-exit-status-reflects-findings: I read README.md of this repository
    Then doctor-exit-status-reflects-findings: README.md has a line for each status with its meaning:
      | status | words                            |
      | 0      | every part, reviewed             |
      | 1      | part failed, role, files, report |
      | 2      | arguments                        |
