Feature: Inspect factored Go module declarations

  Scenario: Report the old module in the reproduced multiline block
    Given doctor-go-mod-factored-module: checkout "checkout" has this go.mod:
      """
      module (
      	github.com/KogenAI/kogen-canon
      )
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 1 and the module paths section reads:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      """

  Scenario: Report a clean current module in a kogen-canon checkout
    Given doctor-go-mod-factored-module: checkout "kogen-canon" has this go.mod:
      """
      module (
      	github.com/KogenWorks/kogen-canon
      )
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 0 and the module paths section reads:
      """
      Clean: no old component paths.
      """

  Scenario Outline: Report old modules in single-line blocks
    Given doctor-go-mod-factored-module: checkout "checkout" has this go.mod:
      """
      <declaration>
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 1 and the module paths section reads:
      """
      - go.mod: <old path>
      """

    Examples:
      | declaration                                                | old path                       |
      | module ( github.com/KogenAI/kogen-doctor )                  | github.com/KogenAI/kogen-doctor |
      | module (github.com/KogenAI/kogen-canon) // note             | github.com/KogenAI/kogen-canon  |
      | module ( "github.com/KogenAI/kogen-canon" )                 | github.com/KogenAI/kogen-canon  |
      | module("github.com/KogenAI/kogen-canon")//note              | github.com/KogenAI/kogen-canon  |

  Scenario Outline: Report old modules in multiline blocks with quotes or comments
    Given doctor-go-mod-factored-module: checkout "checkout" has this go.mod:
      """
      module (<opening suffix>
        <entry>
      )<closing suffix>
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 1 and the module paths section reads:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      """

    Examples:
      | opening suffix | entry                                  | closing suffix |
      |                | "github.com/KogenAI/kogen-canon"        |                |
      | // open        | github.com/KogenAI/kogen-canon//note     | // close       |
      | // open        | "github.com/KogenAI/kogen-canon"//note   | // close       |
      |                | `github.com/KogenAI/kogen-canon`         |                |

  Scenario: Ignore old paths mentioned only in comments
    Given doctor-go-mod-factored-module: checkout "kogen-canon" has this go.mod:
      """
      module ( // github.com/KogenAI/kogen-canon
        // github.com/KogenAI/kogen-doctor
        "github.com/KogenWorks/kogen-canon" // github.com/KogenAI/kogen-canon
      ) // github.com/KogenAI/kogen-canon
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 0 and the module paths section reads:
      """
      Clean: no old component paths.
      """

  Scenario: Preserve the finding for a plain module directive
    Given doctor-go-mod-factored-module: checkout "kogen-canon" has this go.mod:
      """
      module "github.com/KogenAI/kogen-canon"//note
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 1 and the module paths section reads:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      """

  Scenario: Preserve the clean result for a plain module directive
    Given doctor-go-mod-factored-module: checkout "kogen-canon" has this go.mod:
      """
      module github.com/KogenWorks/kogen-canon
      """
    When doctor-go-mod-factored-module: I run standalone doctor on the checkout
    Then doctor-go-mod-factored-module: the exit status is 0 and the module paths section reads:
      """
      Clean: no old component paths.
      """
