Feature: kogen-doctor checks runs a repository's declared checks and writes a report
  This feature covers the command kogen-doctor checks, which runs every check
  declared in a repository's .kogen/project.yaml and writes one Markdown report.

  Scenario: Every check runs and is reported
    Given doctor-checks-report: the kogen-doctor binary is built
    And doctor-checks-report: a scratch repository whose project.yaml declares these checks:
      | name | run               |
      | ok   | true              |
      | bad  | echo boom; exit 3 |
    When doctor-checks-report: I run kogen-doctor checks on the scratch repository
    Then doctor-checks-report: the exit code is 0
    And doctor-checks-report: the report title names the scratch repository and a UTC start time
    And doctor-checks-report: the report has a section for the check "ok"
    And doctor-checks-report: the section for "ok" shows the command "true"
    And doctor-checks-report: the section for "ok" shows exit code 0
    And doctor-checks-report: the section for "ok" states a duration in seconds
    And doctor-checks-report: the section for "bad" shows the command "echo boom; exit 3"
    And doctor-checks-report: the section for "bad" shows exit code 3
    And doctor-checks-report: the section for "bad" states a duration in seconds
    And doctor-checks-report: the section for "bad" has the line "boom"
    And doctor-checks-report: the last line of the report is "passed 1 of 2"

  Scenario: A failure does not stop later checks
    Given doctor-checks-report: the kogen-doctor binary is built
    And doctor-checks-report: a marker path outside the scratch repository
    And doctor-checks-report: a scratch repository whose project.yaml declares these checks:
      | name  | run            |
      | first | exit 1         |
      | mark  | touch <marker> |
    When doctor-checks-report: I run kogen-doctor checks on the scratch repository
    Then doctor-checks-report: the exit code is 0
    And doctor-checks-report: the marker file exists
    And doctor-checks-report: the last line of the report is "passed 1 of 2"

  Scenario: Report only
    Given doctor-checks-report: the kogen-doctor binary is built
    And doctor-checks-report: a scratch repository whose project.yaml declares these checks:
      | name | run               |
      | ok   | true              |
      | bad  | echo boom; exit 3 |
    And doctor-checks-report: the scratch repository is a git repository with all its files committed
    When doctor-checks-report: I run kogen-doctor checks on the scratch repository with --out to a file outside it
    Then doctor-checks-report: the exit code is 0
    And doctor-checks-report: the report file exists outside the scratch repository
    And doctor-checks-report: the last line of the report is "passed 1 of 2"
    And doctor-checks-report: git status --porcelain in the scratch repository is empty

  Scenario: Missing config
    Given doctor-checks-report: the kogen-doctor binary is built
    And doctor-checks-report: a scratch directory without a project.yaml
    When doctor-checks-report: I run kogen-doctor checks on the scratch repository
    Then doctor-checks-report: the exit code is 2
    And doctor-checks-report: standard error is one line naming project.yaml
