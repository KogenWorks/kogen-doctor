Feature: The Scenario review compares scenarios with the project's own rules
  This feature runs the built Doctor on fixture repositories with a recording review program in place of the model.
  The stub kogen-canon has no rules, so every recorded call belongs to the Scenario review.

  Background:
    Given scenario-review-uses-project-rules: Doctor is built
    And scenario-review-uses-project-rules: a repository with a passing check and a review role
    And scenario-review-uses-project-rules: the repository has a feature file with the scenario "Stop at a deadline"

  Scenario: Only the Principles section and the scenarios are sent
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop

      An online shop.

      ## Principles

      - Work never stops because of time.
      - A failed payment is shown.
      - Prices include tax.

      ## Install

      Run the installer.
      """
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the review program was called 1 time
    And scenario-review-uses-project-rules: the recorded input contains each of:
      | Work never stops because of time. |
      | A failed payment is shown.        |
      | Prices include tax.               |
      | Scenario: Stop at a deadline      |
    And scenario-review-uses-project-rules: the recorded input contains none of:
      | An online shop.    |
      | Install            |
      | Run the installer. |
    And scenario-review-uses-project-rules: the recorded input asks which scenario contradicts which rule and to quote the rule
    And scenario-review-uses-project-rules: neither the recorded input nor the report contains the word Room
    And scenario-review-uses-project-rules: the exit status is 0

  Scenario: A Project rules section runs to the next heading of the same or a higher level
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop

      ### Project rules

      - Work never stops because of time.
      - A failed payment is shown.

      #### Prices

      - Prices include tax.

      ## Install

      Run the installer.
      """
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the review program was called 1 time
    And scenario-review-uses-project-rules: the recorded input contains each of:
      | Work never stops because of time. |
      | A failed payment is shown.        |
      | Prices include tax.               |
      | Scenario: Stop at a deadline      |
    And scenario-review-uses-project-rules: the recorded input contains none of:
      | Install            |
      | Run the installer. |

  Scenario: A README without such a heading skips the review
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop

      This shop has principles and rules, but nobody wrote them down.
      """
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the review program was called 0 times
    And scenario-review-uses-project-rules: the Scenario review section contains "Not run: README.md has no section on principles or rules"
    And scenario-review-uses-project-rules: after that reason the section says what heading to write in README.md
    And scenario-review-uses-project-rules: neither the recorded input nor the report contains the word Room
    And scenario-review-uses-project-rules: the exit status is 0

  Scenario: A heading inside a fenced code block does not count
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop

      ```markdown
      ## Principles

      - Work never stops because of time.
      ```
      """
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the review program was called 0 times
    And scenario-review-uses-project-rules: the Scenario review section contains "Not run: README.md has no section on principles or rules"

  Scenario: Without rules and without feature files the missing feature files are the only reason
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop
      """
    And scenario-review-uses-project-rules: the repository has no feature files
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the review program was called 0 times
    And scenario-review-uses-project-rules: the Scenario review section contains "Not run: no Gherkin feature files."
    And scenario-review-uses-project-rules: the Scenario review section does not contain "no section on principles or rules"
    And scenario-review-uses-project-rules: the exit status is 0

  Scenario: A missing review role counts the same when the rules are missing
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop
      """
    And scenario-review-uses-project-rules: the repository names no review role
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the Scenario review section contains "Not run: README.md has no section on principles or rules"
    And scenario-review-uses-project-rules: the report contains "Exit status 1: review role problems (1)"
    And scenario-review-uses-project-rules: the exit status is 1

  Scenario: A finding stands under Scenario review
    Given scenario-review-uses-project-rules: the repository has this README.md:
      """
      # Shop

      ## House RULES

      - Work never stops because of time.
      """
    And scenario-review-uses-project-rules: the review program reports "work.feature: Stop at a deadline contradicts a rule"
    When scenario-review-uses-project-rules: I run Doctor on the repository
    Then scenario-review-uses-project-rules: the Scenario review section contains "- work.feature: Stop at a deadline contradicts a rule"
    And scenario-review-uses-project-rules: neither the recorded input nor the report contains the word Room
    And scenario-review-uses-project-rules: the exit status is 0

  Scenario: Doctor's README explains the review with an example
    When scenario-review-uses-project-rules: I read README.md of this repository
    Then scenario-review-uses-project-rules: it names the "Scenario review"
    And scenario-review-uses-project-rules: it shows an example section whose heading contains principles or rules
