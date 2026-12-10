Feature: Review features against Room principles
  This feature checks the model review through the doctor command.

  Scenario: Report each forbidden scenario
    Given doctor-reads-features-vs-principles: the doctor is built
    And doctor-reads-features-vs-principles: a repository with these Room principles:
      """
      Room principles: Work must not be stopped solely because a time limit or a count limit was reached.
      """
    And doctor-reads-features-vs-principles: the repository has this feature:
      """
      Feature: Work
        Scenario: Stop at a deadline
          Given work remains
          When the time limit is reached
          Then work stops
        Scenario: Stop at a count
          Given work remains
          When the count limit is reached
          Then work stops
        Scenario: Finish naturally
          Given work is complete
          Then work stops
      """
    When doctor-reads-features-vs-principles: I run the doctor with a local model service
    Then doctor-reads-features-vs-principles: the review sent the principles and all scenarios to GPT-6 Luna
    And doctor-reads-features-vs-principles: the report identifies "Stop at a deadline" and "Stop at a count" but not "Finish naturally" as violations

  Scenario: Review collections without one request per scenario
    Given doctor-reads-features-vs-principles: the doctor is built
    And doctor-reads-features-vs-principles: repositories with 10 and 100 scenarios and the same Room principle
    When doctor-reads-features-vs-principles: I run the doctor on both with a local model service
    Then doctor-reads-features-vs-principles: each review sends every scenario and uses at most 1 model request
