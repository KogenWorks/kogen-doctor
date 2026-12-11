Feature: Doctor reviews code using the repository's canon
  This feature covers problem group D in factory-work-by-problem.
  Canon review augments, rather than replaces, deterministic checks and Room principles review.

  Background:
    Given doctor-uses-canon-rules-and-checks: the doctor executable is built

  Scenario: Broken Go rules identify code locations
    Given doctor-uses-canon-rules-and-checks: a "violating" "go" repository
    When doctor-uses-canon-rules-and-checks: I run doctor with local canon and model services
    Then doctor-uses-canon-rules-and-checks: the model reads the stack's canon rules and code and canon checks run
    And doctor-uses-canon-rules-and-checks: the report identifies the violated prose rule and its code location
    And doctor-uses-canon-rules-and-checks: the report identifies the coded canon violation and its code location
    And doctor-uses-canon-rules-and-checks: deterministic checks and principles review stay unchanged
    And doctor-uses-canon-rules-and-checks: doctor text does not contain "weekly"

  Scenario: Elixir uses its own canon
    Given doctor-uses-canon-rules-and-checks: a "violating" "elixir" repository
    When doctor-uses-canon-rules-and-checks: I run doctor with local canon and model services
    Then doctor-uses-canon-rules-and-checks: the model reads the stack's canon rules and code and canon checks run
    And doctor-uses-canon-rules-and-checks: the report identifies the violated prose rule and its code location
    And doctor-uses-canon-rules-and-checks: the report identifies the coded canon violation and its code location
    And doctor-uses-canon-rules-and-checks: deterministic checks and principles review stay unchanged

  Scenario Outline: Compliant code has no canon finding
    Given doctor-uses-canon-rules-and-checks: a "clean" "<stack>" repository
    When doctor-uses-canon-rules-and-checks: I run doctor with local canon and model services and write the report with --out
    Then doctor-uses-canon-rules-and-checks: the model reads the stack's canon rules and code and canon checks run
    And doctor-uses-canon-rules-and-checks: the report has no canon findings
    And doctor-uses-canon-rules-and-checks: deterministic checks and principles review stay unchanged
    And doctor-uses-canon-rules-and-checks: doctor text does not contain "weekly"
    Examples:
      | stack  |
      | go     |
      | elixir |

  Scenario: Reviewing more source files does not multiply service work
    Given doctor-uses-canon-rules-and-checks: violating Go repositories with 2 and 12 source files
    When doctor-uses-canon-rules-and-checks: I run doctor on both with local canon and model services
    Then doctor-uses-canon-rules-and-checks: both reports identify every context-parameter violation using at most 2 model requests per repository
    And doctor-uses-canon-rules-and-checks: both runs obtain canon rules once and run canon checks once
