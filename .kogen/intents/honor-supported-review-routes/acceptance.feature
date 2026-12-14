Feature: Doctor honors the repository's selected Review route
  This feature uses a standalone Doctor binary and isolated offline runtimes.
  The model and effort values below are test inputs written into the fixture lineup,
  not provider availability claims or defaults Doctor must set.

  Scenario Outline: Both reviews use only the selected route
    Given honor-supported-review-routes: a fixture selecting "<route>" with model "<model>" and effort "<effort>"
    When honor-supported-review-routes: Doctor reviews the selected folder using "<reply>" replies and writes to "<destination>"
    Then honor-supported-review-routes: both scoped reviews reach only the selected route with that model and effort
    And honor-supported-review-routes: Doctor reports the "<reply>" results with exit code 0

    Examples:
      | route       | model            | effort | reply    | destination |
      | antigravity | gemini-3.1-pro   | high   | findings | file        |
      | claude-code | claude-haiku-5-5 | low    | findings | stdout      |
      | chatgpt     | gpt-6.1-terra    | medium | findings | stdout      |
      | supergrok   | grok-4.7         | xhigh  | findings | stdout      |
      | antigravity | gemini-3.1-pro   | high   | empty    | stdout      |
      | claude-code | claude-haiku-5-5 | low    | empty    | stdout      |
      | chatgpt     | gpt-6.1-terra    | medium | empty    | stdout      |
      | supergrok   | grok-4.7         | xhigh  | empty    | stdout      |

  Scenario Outline: Incomplete work is not a clean review
    Given honor-supported-review-routes: a fixture selecting "<route>" with model "<model>" and effort "<effort>"
    When honor-supported-review-routes: Doctor reviews the selected folder using "<reply>" replies and writes to "<destination>"
    Then honor-supported-review-routes: Doctor reports both reviews failed with a cause matching "<cause>" and exits nonzero
    And honor-supported-review-routes: both scoped reviews reach only the selected route with that model and effort

    Examples:
      | route       | model            | effort | reply         | destination | cause      |
      | antigravity | gemini-3.1-pro   | high   | refused       | stdout      | finish     |
      | antigravity | gemini-3.1-pro   | high   | no submission | file        | structured |
      | antigravity | gemini-3.1-pro   | high   | invalid       | stdout      | violation  |
      | claude-code | claude-haiku-5-5 | low    | refused       | stdout      | refused    |
      | claude-code | claude-haiku-5-5 | low    | no submission | stdout      | structured |
      | claude-code | claude-haiku-5-5 | low    | invalid       | stdout      | violation  |
      | chatgpt     | gpt-6.1-terra    | medium | refused       | stdout      | refused    |
      | chatgpt     | gpt-6.1-terra    | medium | no submission | stdout      | submission |
      | chatgpt     | gpt-6.1-terra    | medium | invalid       | stdout      | violation  |
      | supergrok   | grok-4.7         | xhigh  | refused       | stdout      | refused    |
      | supergrok   | grok-4.7         | xhigh  | no submission | stdout      | submission |
      | supergrok   | grok-4.7         | xhigh  | invalid       | stdout      | violation  |

  Scenario Outline: An unusable Review role cannot trigger fallback
    Given honor-supported-review-routes: a fixture selecting "<route>" with model "unused-model" and effort "medium"
    When honor-supported-review-routes: Doctor reviews the selected folder using "empty" replies and writes to "stdout"
    Then honor-supported-review-routes: Doctor reports both reviews failed with a cause matching "<cause>" and exits nonzero
    And honor-supported-review-routes: no model route is contacted

    Examples:
      | route     | cause               |
      | missing   | missing review role |
      | unknown   | review.*executor    |
      | anthropic | review.*anthropic   |
