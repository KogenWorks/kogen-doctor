Feature: Doctor lets its model review finish

  This feature covers the model review of kogen-doctor: no elapsed time ends a review session, and only an explicit cancellation of the caller's context stops one.

  Scenario: The review completes after a session that pauses before its structured response
    Given doctor-let-model-reviews-finish: the kogen-doctor binary is built
    And doctor-let-model-reviews-finish: a repository with a README, a feature file, a source file and a review role served by Claude Code
    And doctor-let-model-reviews-finish: a fake Claude Code that pauses 3 seconds and then answers with "F1 marker.txt:1 — marker file in the repository"
    When doctor-let-model-reviews-finish: I run kogen-doctor on the repository
    Then doctor-let-model-reviews-finish: Part 1 of the report lists "F1 marker.txt:1 — marker file in the repository"
    And doctor-let-model-reviews-finish: Claude Code ran 1 time with model "claude-haiku-5-5" and effort "low"
    And doctor-let-model-reviews-finish: the run took at least 3 seconds

  Scenario Outline: A review session that fails after a pause is still reported as a failed review
    Given doctor-let-model-reviews-finish: the kogen-doctor binary is built
    And doctor-let-model-reviews-finish: a repository with a README, a feature file, a source file and a review role served by Claude Code
    And doctor-let-model-reviews-finish: a fake Claude Code that pauses 1 seconds and then <ending>
    When doctor-let-model-reviews-finish: I run kogen-doctor on the repository
    Then doctor-let-model-reviews-finish: Part 1 of the report says the review failed and does not report a clean review

    Examples:
      | ending                                  |
      | exits with code 3                       |
      | returns an invalid structured response  |

  Scenario: Cancelling the context stops an in-flight review session and removes its temporary directory
    Given doctor-let-model-reviews-finish: a repository with a README, a feature file, a source file and a review role served by Claude Code
    And doctor-let-model-reviews-finish: a fake Claude Code that never answers
    And doctor-let-model-reviews-finish: a scratch copy of the sources with a test that cancels an in-flight model review
    When doctor-let-model-reviews-finish: I run that test
    Then doctor-let-model-reviews-finish: the test passes
    And doctor-let-model-reviews-finish: the fake Claude Code process is no longer running
    And doctor-let-model-reviews-finish: no doctor-review temporary directory remains

  Scenario: The model review code holds no elapsed-time deadline
    Then doctor-let-model-reviews-finish: model_review.go contains no elapsed-time deadline

  Scenario: Existing review behavior is unchanged
    Then doctor-let-model-reviews-finish: the existing review tests pass
