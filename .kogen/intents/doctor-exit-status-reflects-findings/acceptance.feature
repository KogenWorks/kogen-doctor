Feature: Doctor's exit status reflects what it found
  This feature runs the built Doctor on fixture repositories that name a review role, with a stub kogen-canon and a recording review program in place of the model.

  Background:
    Given doctor-exit-status-reflects-findings: Doctor is built
    And doctor-exit-status-reflects-findings: a repository with a README, a feature file, a source file and a review role

  Scenario: Everything passes
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 without a finding
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 0
    And doctor-exit-status-reflects-findings: the review program was asked 2 times
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 1 of 1"

  Scenario: A failing check gives status 1 and later checks still run
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run                              |
      | unit-tests | echo '1 test, 1 failure'; exit 1 |
      | later      | touch later-check-ran            |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 without a finding
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the check that creates "later-check-ran" ran
    And doctor-exit-status-reflects-findings: the report has these sections in this order:
      | unit-tests             |
      | later                  |
      | Room principles review |
      | Canon review           |
    And doctor-exit-status-reflects-findings: the report contains "1 test, 1 failure"
    And doctor-exit-status-reflects-findings: the line above the passed line names 1 of "check"
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 1 of 2"

  Scenario: A report file is complete when a check fails
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run                              |
      | unit-tests | echo '1 test, 1 failure'; exit 1 |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 without a finding
    When doctor-exit-status-reflects-findings: I run Doctor on the repository with "--out" and a report file
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the report has these sections in this order:
      | unit-tests             |
      | Room principles review |
      | Canon review           |
    And doctor-exit-status-reflects-findings: the report contains "1 test, 1 failure"
    And doctor-exit-status-reflects-findings: the line above the passed line names 1 of "check"
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 0 of 1"

  Scenario: One kogen-canon finding gives status 1
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 1 with these findings:
      | go-init main.go:3 init function with side effects |
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the report contains "go-init main.go:3 init function with side effects"
    And doctor-exit-status-reflects-findings: the line above the passed line names 1 of "finding"
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 1 of 1"

  Scenario: A missing kogen-canon gives status 1
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon is not on PATH
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the report contains "exec: \"kogen-canon\": executable file not found in $PATH"
    And doctor-exit-status-reflects-findings: the line above the passed line names "kogen-canon"
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 1 of 1"

  Scenario: A failed kogen-canon check gives status 1
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 2 without a finding
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the line above the passed line names 1 of "kogen-canon"

  Scenario: Failed reviews are named with their number
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 without a finding
    And doctor-exit-status-reflects-findings: the review program fails every request
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the line above the passed line names 2 of "review"

  Scenario: Old module paths are named with their number
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 without a finding
    And doctor-exit-status-reflects-findings: the repository go.mod declares the module "github.com/old/kogen-loop"
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the line above the passed line names 1 of "module path"

  Scenario: A repository without kogen-canon rules is not a failure
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has no rules and its check exits 0 without a finding
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 0
    And doctor-exit-status-reflects-findings: the report does not contain "Review failed"
    And doctor-exit-status-reflects-findings: the Canon review section says the code review was not run because "there are no rules for this repository"
    And doctor-exit-status-reflects-findings: the review program was asked 1 time
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 1 of 1"

  Scenario: Violations reported by the model do not change the status
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 without a finding
    And doctor-exit-status-reflects-findings: the model reports these violations:
      | review     | violation                                      |
      | principles | work.feature: Stop at a deadline — a hard stop |
      | principles | work.feature: Stop after ten — a hard count    |
      | canon      | FIXTURE-RULE main.go:1 first breach            |
      | canon      | FIXTURE-RULE main.go:3 second breach           |
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 0
    And doctor-exit-status-reflects-findings: the report contains "work.feature: Stop at a deadline — a hard stop"
    And doctor-exit-status-reflects-findings: the report contains "work.feature: Stop after ten — a hard count"
    And doctor-exit-status-reflects-findings: the report contains "FIXTURE-RULE main.go:1 first breach"
    And doctor-exit-status-reflects-findings: the report contains "FIXTURE-RULE main.go:3 second breach"

  Scenario: Two causes at once are both named
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run    |
      | unit-tests | exit 1 |
      | lint       | exit 4 |
      | format     | true   |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 1 with these findings:
      | go-init main.go:3 init function with side effects |
      | go-getenv main.go:4 environment read              |
      | go-getenv main.go:5 environment read              |
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 1
    And doctor-exit-status-reflects-findings: the line above the passed line names 2 of "check"
    And doctor-exit-status-reflects-findings: the line above the passed line names 3 of "finding"
    And doctor-exit-status-reflects-findings: the last line of the report is "passed 1 of 3"

  Scenario: What kogen-canon check writes to standard error is not a finding
    Given doctor-exit-status-reflects-findings: the repository declares these checks:
      | name       | run  |
      | unit-tests | true |
    And doctor-exit-status-reflects-findings: kogen-canon has a rule and its check exits 0 after writing "Skipped one generated folder." to standard error
    When doctor-exit-status-reflects-findings: I run Doctor on the repository
    Then doctor-exit-status-reflects-findings: the exit status is 0
    And doctor-exit-status-reflects-findings: the report does not contain "Skipped one generated folder."

  Scenario: The README lists the three statuses
    When doctor-exit-status-reflects-findings: I read README.md of this repository
    Then doctor-exit-status-reflects-findings: README.md has a line for each status with its meaning:
      | status | words                                                   |
      | 0      | every check passed, kogen-canon                         |
      | 1      | check failed, kogen-canon, finding, module path, review |
      | 2      | could not start, arguments, configuration               |
