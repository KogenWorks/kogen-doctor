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
      {"violations":["F1 a.go:1 First finding","F1 a.go:1 Second finding"]}

      """
    When doctor-model-review-reject-unknown-fields: I run Doctor on the review repository
    Then doctor-model-review-reject-unknown-fields: Doctor exits 0 and reports this judgment:
      """
      - F1 a.go:1 First finding
      - F1 a.go:1 Second finding
      """

  Scenario: Keep a clean review with no findings
    Given doctor-model-review-reject-unknown-fields: the executor reports this structured_output:
      """
      {"violations":[]}
      """
    When doctor-model-review-reject-unknown-fields: I run Doctor on the review repository
    Then doctor-model-review-reject-unknown-fields: Doctor exits 0 and reports this judgment:
      """
      The model reported no violations.
      """
