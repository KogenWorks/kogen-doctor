Feature: Doctor lets every declared check run to its own exit

  This feature covers the repository checks that kogen-doctor runs from a project.yaml: no elapsed time ends a check or fabricates its result, and only an explicit interruption by the caller stops one.

  Scenario: A slow finite success and a slow finite nonzero command both finish
    Given doctor-let-declared-checks-finish: the kogen-doctor binary is built
    And doctor-let-declared-checks-finish: a scratch repository whose project.yaml declares these checks:
      | name     | run |
      | slow-ok  | sleep 2; echo final-ok > <marker> |
      | slow-bad | sleep 2; echo final-bad; exit 7 |
      | after    | true |
    When doctor-let-declared-checks-finish: I run kogen-doctor on the scratch repository
    Then doctor-let-declared-checks-finish: the section for "slow-ok" shows exit code 0
    And doctor-let-declared-checks-finish: the section for "slow-ok" shows a duration of at least 2 seconds
    And doctor-let-declared-checks-finish: the marker file contains "final-ok"
    And doctor-let-declared-checks-finish: the section for "slow-bad" shows exit code 7
    And doctor-let-declared-checks-finish: the section for "slow-bad" shows a duration of at least 2 seconds
    And doctor-let-declared-checks-finish: the section for "slow-bad" has the line "final-bad"
    And doctor-let-declared-checks-finish: the section for "after" shows exit code 0
    And doctor-let-declared-checks-finish: the report does not say a check timed out
    And doctor-let-declared-checks-finish: the last line of the report is "passed 2 of 3"

  Scenario: The production check runner has no elapsed-time cutoff
    Then doctor-let-declared-checks-finish: the production check runner has no elapsed-time cutoff

  Scenario: The runner regression covers completion, genuine exit results and interruption instead of a timeout
    Then doctor-let-declared-checks-finish: the TestRunCheck regression passes and no longer expects a timeout
