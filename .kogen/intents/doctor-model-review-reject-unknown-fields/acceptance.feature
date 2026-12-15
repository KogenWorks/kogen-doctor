@doctor-model-review-reject-unknown-fields
Feature: Reject unreadable structured review submissions
  This feature preserves valid {"violations":[...]} responses.

  Scenario: Reject an unknown property
    Given doctor-model-review-reject-unknown-fields: the executor reports this structured_output:
      """
      {"violations":[],"extra":true}
      """
    When doctor-model-review-reject-unknown-fields: I run Doctor on the review repository
    Then doctor-model-review-reject-unknown-fields: Doctor makes no judgment, reporting "Review failed; no judgment was made: unreadable model response" and exiting 1

  Scenario: Reject a second JSON value
    Given doctor-model-review-reject-unknown-fields: the native review call submits these raw arguments:
      """
      {"violations":[]} {}
      """
    When doctor-model-review-reject-unknown-fields: I run Doctor on the review repository
    Then doctor-model-review-reject-unknown-fields: Doctor makes no judgment, reporting "Review failed; no judgment was made: unreadable model response" and exiting 1

  Scenario: Keep ordered findings with trailing whitespace
    Given doctor-model-review-reject-unknown-fields: the native review call submits these raw arguments:
      """
      {"violations":["a.feature: First finding","a.feature: Second finding"]}

      """
    When doctor-model-review-reject-unknown-fields: I run Doctor on the review repository
    Then doctor-model-review-reject-unknown-fields: Doctor exits 0 and reports this principles judgment:
      """
      Feature files reviewed: 1

      The model reported these scenarios as forbidden by a principle:

      - a.feature: First finding
      - a.feature: Second finding

      Model judgments can be wrong; confirm each before acting on it.
      """

  Scenario: Keep a clean review with no findings
    Given doctor-model-review-reject-unknown-fields: the executor reports this structured_output:
      """
      {"violations":[]}
      """
    When doctor-model-review-reject-unknown-fields: I run Doctor on the review repository
    Then doctor-model-review-reject-unknown-fields: Doctor exits 0 and reports this principles judgment:
      """
      Feature files reviewed: 1

      The model reported no scenario that a principle forbids.

      Model judgments can be wrong; confirm each before acting on it.
      """
