Feature: Doctor's review calls its model through kogen-executor
  This feature covers kogen-doctor's model review of the source.
  It takes its model from the review role of the repository's lineup and runs it through Claude Code.

  Background:
    Given doctor-review-through-executor-v3: the doctor binary is built

  Scenario: The root package and README name neither the OpenAI endpoint nor its key variable
    Then doctor-review-through-executor-v3: no root Go file or README.md contains "api.openai.com"
    And doctor-review-through-executor-v3: no root Go file or README.md contains "OPENAI_API_KEY"

  Scenario: The review runs through Claude Code with the review role of the lineup
    Given doctor-review-through-executor-v3: a repository with a README, a feature file and 2 source files, whose lineup names a review role served by Claude Code
    And doctor-review-through-executor-v3: a fake Claude Code that answers the review with "F1: marker1.txt:1 breaks the rule"
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: the run exits with code 0
    And doctor-review-through-executor-v3: the report lists "F1: marker1.txt:1 breaks the rule" under Part 1 and names model "claude-haiku-5-5"
    And doctor-review-through-executor-v3: Claude Code ran 1 time
    And doctor-review-through-executor-v3: every Claude Code run used model "claude-haiku-5-5" with effort "low"
    And doctor-review-through-executor-v3: one Claude Code prompt contains both "F1. No wrong result" and "SOURCE-MARKER-2"
    And doctor-review-through-executor-v3: no Claude Code prompt contains "README-MARKER-5"
    And doctor-review-through-executor-v3: no Claude Code prompt contains "FEATURE-MARKER-1"

  Scenario Outline: The number of Claude Code runs does not grow with the number of small source files
    Given doctor-review-through-executor-v3: a repository with a README, a feature file and <sources> source files, whose lineup names a review role served by Claude Code
    And doctor-review-through-executor-v3: a fake Claude Code that reports no violations
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: Claude Code ran 1 time
    And doctor-review-through-executor-v3: one Claude Code prompt contains both "SOURCE-MARKER-1" and "SOURCE-MARKER-<sources>"

    Examples:
      | sources |
      | 3       |
      | 30      |

  Scenario: A lineup that names no review role fails the review and the run
    Given doctor-review-through-executor-v3: a repository with a README, a feature file and 1 source file, whose lineup names only the shape and build roles
    And doctor-review-through-executor-v3: a fake Claude Code that reports no violations
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: the run exits with a nonzero code
    And doctor-review-through-executor-v3: the report says the review failed and names the missing role "review"
    And doctor-review-through-executor-v3: Claude Code ran 0 times

  Scenario: A repository without a lineup file has no review role
    Given doctor-review-through-executor-v3: a repository with a README, a feature file and 1 source file, and no lineup file
    And doctor-review-through-executor-v3: a fake Claude Code that reports no violations
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: the run exits with a nonzero code
    And doctor-review-through-executor-v3: the report says the review failed and names the missing role "review"
    And doctor-review-through-executor-v3: Claude Code ran 0 times
