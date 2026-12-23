Feature: Doctor does not look for old module paths
  This feature runs the built Doctor with a stand-in for the model program that reports none.
  Its scenario is item 1 of the request. Item 3, README.md does not contain "module path" or "module-path", is a one-time proof in intent.md. Item 4, the project's own checks pass, is decided by the configured checks.

  Background:
    Given doctor-drops-old-module-path-audit: Doctor is built
    And doctor-drops-old-module-path-audit: a repository in a folder named "kogen-loop" with a review role
    And doctor-drops-old-module-path-audit: its go.mod declares "github.com/old/kogen-loop"
    And doctor-drops-old-module-path-audit: a stand-in for the model program that reports no violations

  Scenario: An old module path changes neither the exit status nor the report
    When doctor-drops-old-module-path-audit: I run Doctor on the repository
    Then doctor-drops-old-module-path-audit: the exit status is 0
    And doctor-drops-old-module-path-audit: the report does not contain "github.com/old/kogen-loop"
    And doctor-drops-old-module-path-audit: the report has exactly these sections in this order:
      | Part 1 |
    And doctor-drops-old-module-path-audit: the last line of the report is "reviewed 1 of 1 parts"
