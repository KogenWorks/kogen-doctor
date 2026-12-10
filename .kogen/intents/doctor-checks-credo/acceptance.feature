Feature: kogen-doctor checks adds Credo for Elixir repositories that use kogen_credo
  This feature covers the extra credo check that kogen-doctor checks appends after
  the declared checks when the repository's mix.exs lists :kogen_credo.

  Scenario: Credo added for kogen_credo repositories
    Given doctor-checks-credo: the kogen-doctor binary is built
    And doctor-checks-credo: a scratch repository whose project.yaml declares these checks:
      | name | run  |
      | ok   | true |
    And doctor-checks-credo: the scratch repository has a mix.exs that lists the dependency :kogen_credo
    And doctor-checks-credo: a mix stub first on PATH that prints its arguments and exits 0
    When doctor-checks-credo: I run kogen-doctor checks on every scratch repository
    Then doctor-checks-credo: the exit code is 0 for every run
    And doctor-checks-credo: the report has a section for the check "credo"
    And doctor-checks-credo: the section for "credo" shows the command "mix credo --strict --format oneline"
    And doctor-checks-credo: the section for "credo" shows exit code 0
    And doctor-checks-credo: the section for "ok" comes before the section for "credo"
    And doctor-checks-credo: the mix stub was called once with the arguments "credo --strict --format oneline" in the scratch repository
    And doctor-checks-credo: the last line of every report is "passed 2 of 2"

  Scenario: Its failure is reported
    Given doctor-checks-credo: the kogen-doctor binary is built
    And doctor-checks-credo: a scratch repository whose project.yaml declares these checks:
      | name | run  |
      | ok   | true |
    And doctor-checks-credo: the scratch repository has a mix.exs that lists the dependency :kogen_credo
    And doctor-checks-credo: a mix stub first on PATH that prints "found 3 warnings" and exits 1
    When doctor-checks-credo: I run kogen-doctor checks on every scratch repository
    Then doctor-checks-credo: the exit code is 0 for every run
    And doctor-checks-credo: the report has a section for the check "credo"
    And doctor-checks-credo: the section for "credo" shows the command "mix credo --strict --format oneline"
    And doctor-checks-credo: the section for "credo" shows exit code 1
    And doctor-checks-credo: the section for "credo" has the line "found 3 warnings"
    And doctor-checks-credo: the last line of every report is "passed 1 of 2"

  Scenario: Other repositories unchanged
    Given doctor-checks-credo: the kogen-doctor binary is built
    And doctor-checks-credo: a scratch repository whose project.yaml declares these checks:
      | name | run  |
      | ok   | true |
    And doctor-checks-credo: a scratch repository whose project.yaml declares these checks:
      | name | run  |
      | ok   | true |
    And doctor-checks-credo: the scratch repository has a mix.exs that lists only the dependency :credo
    And doctor-checks-credo: a scratch repository whose project.yaml declares these checks:
      | name | run  |
      | ok   | true |
    And doctor-checks-credo: the scratch repository has a mix.exs that mentions kogen_credo only in a comment
    And doctor-checks-credo: a mix stub first on PATH that prints its arguments and exits 0
    When doctor-checks-credo: I run kogen-doctor checks on every scratch repository
    Then doctor-checks-credo: the exit code is 0 for every run
    And doctor-checks-credo: no report has a section for the check "credo"
    And doctor-checks-credo: the mix stub was never called
    And doctor-checks-credo: the last line of every report is "passed 1 of 1"

  Scenario: No duplicate
    Given doctor-checks-credo: the kogen-doctor binary is built
    And doctor-checks-credo: a scratch repository whose project.yaml declares these checks:
      | name  | run           |
      | ok    | true          |
      | credo | echo declared |
    And doctor-checks-credo: the scratch repository has a mix.exs that lists the dependency :kogen_credo
    And doctor-checks-credo: a mix stub first on PATH that prints its arguments and exits 0
    When doctor-checks-credo: I run kogen-doctor checks on every scratch repository
    Then doctor-checks-credo: the exit code is 0 for every run
    And doctor-checks-credo: the report has exactly one section for the check "credo"
    And doctor-checks-credo: the section for "credo" shows the command "echo declared"
    And doctor-checks-credo: the mix stub was never called
    And doctor-checks-credo: the last line of every report is "passed 2 of 2"
