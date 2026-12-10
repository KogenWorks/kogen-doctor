Feature: kogen-doctor runs everything in one command
  This feature covers the single command kogen-doctor with a repository directory,
  which runs every check declared in the repository's .kogen/project.yaml and prints
  one report, and the removal of the checks subcommand.

  Scenario: One command
    Given kogen-doctor-one-command: the kogen-doctor binary is built
    And kogen-doctor-one-command: a marker path outside the scratch repository
    And kogen-doctor-one-command: a scratch repository whose project.yaml declares these checks:
      | name | run               |
      | ok   | true              |
      | bad  | echo boom; exit 3 |
      | mark | touch <marker>    |
    When kogen-doctor-one-command: I run kogen-doctor with only the scratch repository directory
    Then kogen-doctor-one-command: the exit code is 0
    And kogen-doctor-one-command: the report title names the repository and a UTC start time
    And kogen-doctor-one-command: the section for "ok" shows exit code 0
    And kogen-doctor-one-command: the section for "bad" shows exit code 3
    And kogen-doctor-one-command: the section for "bad" has the line "boom"
    And kogen-doctor-one-command: the section for "mark" shows exit code 0
    And kogen-doctor-one-command: the marker file exists
    And kogen-doctor-one-command: the last line of the report is "passed 2 of 3"

  Scenario: No subcommand
    Given kogen-doctor-one-command: the kogen-doctor binary is built
    And kogen-doctor-one-command: a marker path outside the scratch repository
    And kogen-doctor-one-command: a scratch repository whose project.yaml declares these checks:
      | name | run            |
      | mark | touch <marker> |
    When kogen-doctor-one-command: I run kogen-doctor with the word "checks" and then the scratch repository directory
    Then kogen-doctor-one-command: the exit code is 2
    And kogen-doctor-one-command: standard error is exactly the line "usage: kogen-doctor <repo-dir> [--out <file>]"
    And kogen-doctor-one-command: standard output is empty
    And kogen-doctor-one-command: the marker file does not exist

  Scenario: README
    When kogen-doctor-one-command: I read README.md of this repository
    Then kogen-doctor-one-command: README.md does not contain "weekly"
    And kogen-doctor-one-command: README.md does not contain "kogen-doctor checks"
    And kogen-doctor-one-command: README.md contains "check-up"
    And kogen-doctor-one-command: README.md contains "kogen-doctor <repo-dir> [--out <file>]"

  Scenario: Existing checks
    Given kogen-doctor-one-command: the kogen-doctor binary is built
    When kogen-doctor-one-command: I run kogen-doctor with only the directory of this repository
    Then kogen-doctor-one-command: the exit code is 0
    And kogen-doctor-one-command: the section for "format" shows exit code 0
    And kogen-doctor-one-command: the section for "compile" shows exit code 0
    And kogen-doctor-one-command: the section for "vet" shows exit code 0
    And kogen-doctor-one-command: the section for "go-test" shows exit code 0
    And kogen-doctor-one-command: the last line of the report is "passed 4 of 4"
