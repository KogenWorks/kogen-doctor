Feature: Doctor reviews call their model through kogen-executor
  This feature covers kogen-doctor's two model reviews: the Room principles review and the canon review.
  Each takes its model from the review role of the repository's lineup and runs it through Claude Code.

  Background:
    Given doctor-review-through-executor-v3: the doctor binary is built

  Scenario: The root package and README name neither the OpenAI endpoint nor its key variable
    Then doctor-review-through-executor-v3: no root Go file or README.md contains "api.openai.com"
    And doctor-review-through-executor-v3: no root Go file or README.md contains "OPENAI_API_KEY"

  Scenario: Both reviews run through Claude Code with the review role of the lineup
    Given doctor-review-through-executor-v3: a repository with a README, 2 feature files and a source file, whose lineup names a review role served by Claude Code
    And doctor-review-through-executor-v3: a fake kogen-canon on the PATH
    And doctor-review-through-executor-v3: a fake Claude Code that answers the principles review with "f1.feature: FEATURE-MARKER-1 — breaks a principle" and the canon review with "CANON-RULE-ONE: marker.txt:1 breaks the rule"
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: the run exits with code 0
    And doctor-review-through-executor-v3: the Room principles review section lists "f1.feature: FEATURE-MARKER-1 — breaks a principle" and names model "claude-haiku-5-5"
    And doctor-review-through-executor-v3: the Canon review section lists "CANON-RULE-ONE: marker.txt:1 breaks the rule"
    And doctor-review-through-executor-v3: Claude Code ran 2 times
    And doctor-review-through-executor-v3: every Claude Code run used model "claude-haiku-5-5" with effort "low"
    And doctor-review-through-executor-v3: one Claude Code prompt contains both "README-MARKER-5" and "FEATURE-MARKER-2"
    And doctor-review-through-executor-v3: one Claude Code prompt contains both "CANON-RULE-ONE" and "SOURCE-MARKER-9"

  Scenario Outline: The number of Claude Code runs does not grow with the number of feature files
    Given doctor-review-through-executor-v3: a repository with a README, <features> feature files and a source file, whose lineup names a review role served by Claude Code
    And doctor-review-through-executor-v3: a fake kogen-canon on the PATH
    And doctor-review-through-executor-v3: a fake Claude Code that reports no violations
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: Claude Code ran 2 times
    And doctor-review-through-executor-v3: one Claude Code prompt contains both "README-MARKER-5" and "FEATURE-MARKER-<features>"

    Examples:
      | features |
      | 3        |
      | 30       |

  Scenario: A lineup that names no review role fails the review and the run
    Given doctor-review-through-executor-v3: a repository with a README, 1 feature file and a source file, whose lineup names only the shape and build roles
    And doctor-review-through-executor-v3: a fake kogen-canon on the PATH
    And doctor-review-through-executor-v3: a fake Claude Code that reports no violations
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: the run exits with a nonzero code
    And doctor-review-through-executor-v3: the Room principles review section says the review failed and names the missing role "review"
    And doctor-review-through-executor-v3: Claude Code ran 0 times

  Scenario: A repository without a lineup file has no review role
    Given doctor-review-through-executor-v3: a repository with a README, 1 feature file and a source file, and no lineup file
    And doctor-review-through-executor-v3: a fake kogen-canon on the PATH
    And doctor-review-through-executor-v3: a fake Claude Code that reports no violations
    When doctor-review-through-executor-v3: I run doctor on the repository
    Then doctor-review-through-executor-v3: the run exits with a nonzero code
    And doctor-review-through-executor-v3: the Room principles review section says the review failed and names the missing role "review"
    And doctor-review-through-executor-v3: Claude Code ran 0 times
