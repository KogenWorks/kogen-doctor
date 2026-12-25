Feature: Review routes, structured submissions, and reports
  kogen-doctor sends the four rules through the configured review route, validates structured JSON submissions, and isolates per-part failures.

  @REV-1 @CLI-2
  Scenario: Requests carry all four rules verbatim and reported violations keep exit status 0
    Given a fixture repo with local-only antigravity review role "gemini-3.1-pro" effort "high"
    And repo file "a.go" with text "package a"
    And antigravity answers in order:
      | violations                                                  |
      | ["F1 a.go:1 wrong result","F2 a.go:1 hidden error"]         |
    When I run doctor on the repo with args ""
    Then exit code is 0
    And request 1 contains the four rules verbatim
    And request 1 ran outside the repository directory
    And request 1 contains files "a.go" and no other files
    And report contains "# Source review of "
    And report contains "Model: gemini-3.1-pro"
    And report contains "Model judgments can be wrong"
    And report contains "## Part 1"
    And report contains "Folders: ."
    And report contains "Bytes: 10"
    And report contains "- F1 a.go:1 wrong result"
    And report contains "- F2 a.go:1 hidden error"
    And report ends with "reviewed 1 of 1 parts"

  @REV-2
  Scenario: Claude Code route works through kogen-executor and local override wins over team lineup
    Given a fixture repo with team antigravity role and local claude-code review role "claude-haiku-5-5" effort "low"
    And repo file "src/a.go" with text "package src"
    And claude-code answers with structured output '{"violations":[]}'
    When I run doctor on the repo with args "src"
    Then exit code is 0
    And report contains "Model: claude-haiku-5-5"
    And report contains "The model reported no violations."
    And report ends with "reviewed 1 of 1 parts"
    And 0 antigravity requests were made

  @REV-2
  Scenario: Native chatgpt role never falls back to Claude Code
    Given a fixture repo with raw models yaml:
      """
      models:
        review:
          provider: chatgpt
          model: gpt-6.1-terra
          effort: medium
      """
    And repo file "a.go" with text "package a"
    And a trap claude-code binary is installed
    When I run doctor on the repo with args ""
    Then exit code is 1
    And report contains "Review failed; no judgment was made:"
    And the trap claude-code binary was not invoked

  @REV-3
  Scenario Outline: Missing or invalid review role is reported once and sends zero requests
    Given a fixture repo with raw models yaml:
      """
      <yaml>
      """
    And repo file "src/a.go" with 200000 bytes
    And repo file "src/b.go" with 200000 bytes
    When I run doctor on the repo with args "src"
    Then exit code is 1
    And 0 model requests were made
    And report contains "<needle>" exactly 1 time
    And report ends with "reviewed 0 of 2 parts"

    Examples:
      | yaml                                                                                   | needle                                  |
      | models: {}                                                                             | missing review role                     |
      | models:\n  review: {executor: unknown-exec, model: demo, effort: low}                  | review role executor or lineup invalid  |
      | models:\n  review: {provider: anthropic, model: demo, effort: low}                     | anthropic                               |
      | models:\n  review: {provider: chatgpt, model: "", effort: low}                         | model and effort                        |

  @REV-4
  Scenario Outline: Malformed or extra-property structured output fails review rather than passing clean
    Given a fixture repo with claude-code review role "claude-haiku-5-5" effort "low"
    And repo file "src/a.go" with text "package src"
    And claude-code answers with structured output '<json>'
    When I run doctor on the repo with args "src"
    Then exit code is 1
    And report contains "Review failed; no judgment was made:"
    And report contains "<problem>"
    And report does not contain "The model reported no violations."
    And report ends with "reviewed 0 of 1 parts"

    Examples:
      | json                           | problem                   |
      | {"violations":[],"extra":true} | unreadable model response |
      | {}                             | missing violations        |
      | {"violations":[null]}          | non-string violation      |

  @REV-5
  Scenario: A failed part is not retried and remaining parts still run and complete
    Given a fixture repo with claude-code review role "claude-haiku-5-5" effort "low"
    And repo file "src/a.go" with 200000 bytes
    And repo file "src/sub/b.go" with 200000 bytes
    And repo file "src/z.go" with 200000 bytes
    And claude-code answers in order:
      | structured_output                        |
      | {"violations":["F1 src/a.go:1 first"]}   |
      | FAIL                                     |
      | {"violations":["F2 src/z.go:1 third"]}   |
    When I run doctor on the repo with args "--out OUT src"
    Then exit code is 1
    And 3 model requests were made
    And the output file contains "- F1 src/a.go:1 first"
    And the output file contains "Review failed; no judgment was made:"
    And the output file contains "- F2 src/z.go:1 third"
    And the output file ends with "reviewed 2 of 3 parts"
