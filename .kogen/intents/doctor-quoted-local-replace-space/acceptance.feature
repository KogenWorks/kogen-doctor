Feature: Recognize quoted local replacement paths with spaces

  Scenario: Exempt a double-quoted relative target on one line
    Given doctor-quoted-local-replace-space: the repository go.mod contains:
      """
      module example.com/app
      replace github.com/KogenWorks/kogen-canon => "../kogen-canon copy"
      """
    When doctor-quoted-local-replace-space: I run standalone doctor on the repository
    Then doctor-quoted-local-replace-space: doctor exits 0 and the module paths section is exactly:
      """
      Clean: no old component paths.
      """

  Scenario: Exempt a double-quoted relative target in a block
    Given doctor-quoted-local-replace-space: the repository go.mod contains:
      """
      module example.com/app
      replace (
          github.com/KogenWorks/kogen-canon => "../kogen-canon copy"
      )
      """
    When doctor-quoted-local-replace-space: I run standalone doctor on the repository
    Then doctor-quoted-local-replace-space: doctor exits 0 and the module paths section is exactly:
      """
      Clean: no old component paths.
      """

  Scenario: Exempt double-quoted absolute targets with spaces
    Given doctor-quoted-local-replace-space: the repository go.mod contains:
      """
      module example.com/app
      replace github.com/KogenWorks/kogen-canon => "/work/kogen-canon copy"
      replace (
          github.com/KogenAI/kogen-build => "\x2fwork/kogen-canon copy"
      )
      """
    When doctor-quoted-local-replace-space: I run standalone doctor on the repository
    Then doctor-quoted-local-replace-space: doctor exits 0 and the module paths section is exactly:
      """
      Clean: no old component paths.
      """

  Scenario: Exempt backtick-quoted local targets with spaces
    Given doctor-quoted-local-replace-space: the repository go.mod contains:
      """
      module example.com/app
      replace github.com/KogenWorks/kogen-canon => `../kogen-canon copy`
      replace github.com/KogenAI/kogen-build => `/work/kogen-canon copy`
      replace (
          github.com/KogenAI/kogen-loop => `../kogen-canon copy`
          github.com/KogenAI/kogen-review => `/work/kogen-canon copy`
      )
      """
    When doctor-quoted-local-replace-space: I run standalone doctor on the repository
    Then doctor-quoted-local-replace-space: doctor exits 0 and the module paths section is exactly:
      """
      Clean: no old component paths.
      """

  Scenario: Report quoted obsolete module targets
    Given doctor-quoted-local-replace-space: the repository go.mod contains:
      """
      module example.com/app
      replace github.com/KogenWorks/kogen-canon => "github.com/KogenAI/kogen-canon" v0.1.0
      replace (
          github.com/KogenAI/kogen-build => `github.com/old/kogen-build` v0.1.0
      )
      """
    When doctor-quoted-local-replace-space: I run standalone doctor on the repository
    Then doctor-quoted-local-replace-space: doctor exits 1 and the module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-build
      """
