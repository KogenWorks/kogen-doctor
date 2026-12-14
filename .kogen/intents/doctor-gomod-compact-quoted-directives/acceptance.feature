Feature: Report old paths in compact quoted Go module directives
  This feature exercises Doctor's Go module paths report without running Go commands on the inspected go.mod.

  Scenario: Double-quoted paths immediately follow directive keywords
    Given doctor-gomod-compact-quoted-directives: the repository go.mod contains:
      """
      module example.com/app
      require"github.com/KogenAI/kogen-canon" v1.0.0
      replace"example.com/old"=>"github.com/KogenAI/kogen-canon" v1.0.0
      exclude"github.com/KogenAI/kogen-canon" v1.0.0
      tool"github.com/KogenAI/kogen-canon/cmd"
      """
    When doctor-gomod-compact-quoted-directives: I run standalone doctor on the repository
    Then doctor-gomod-compact-quoted-directives: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/KogenAI/kogen-canon/cmd
      """

  Scenario: Backtick-quoted paths immediately follow directive keywords
    Given doctor-gomod-compact-quoted-directives: the repository go.mod contains:
      """
      module example.com/app
      require`github.com/KogenAI/kogen-canon` v1.0.0
      replace`example.com/old`=>`github.com/KogenAI/kogen-canon` v1.0.0
      exclude`github.com/KogenAI/kogen-canon` v1.0.0
      tool`github.com/KogenAI/kogen-canon/cmd`
      """
    When doctor-gomod-compact-quoted-directives: I run standalone doctor on the repository
    Then doctor-gomod-compact-quoted-directives: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/KogenAI/kogen-canon/cmd
      """

  Scenario: Double-quoted paths in compact blocks
    Given doctor-gomod-compact-quoted-directives: the repository go.mod contains:
      """
      module example.com/app
      require("github.com/KogenAI/kogen-canon" v1.0.0)
      replace(
        "github.com/old/kogen-build"=>"github.com/KogenAI/kogen-canon" v1.0.0
      )
      exclude(
        "github.com/old/kogen-loop" v1.0.0
      )
      tool("github.com/KogenAI/kogen-canon/cmd")
      """
    When doctor-gomod-compact-quoted-directives: I run standalone doctor on the repository
    Then doctor-gomod-compact-quoted-directives: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/KogenAI/kogen-canon/cmd
      """

  Scenario: Backtick-quoted paths in compact blocks
    Given doctor-gomod-compact-quoted-directives: the repository go.mod contains:
      """
      module example.com/app
      require(
        `github.com/KogenAI/kogen-canon` v1.0.0
      )
      replace(`github.com/old/kogen-build`=>`github.com/KogenAI/kogen-canon` v1.0.0)
      exclude(`github.com/old/kogen-loop` v1.0.0)
      tool(
        `github.com/KogenAI/kogen-canon/cmd`
      )
      """
    When doctor-gomod-compact-quoted-directives: I run standalone doctor on the repository
    Then doctor-gomod-compact-quoted-directives: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/KogenAI/kogen-canon/cmd
      """

  Scenario: Compact quoted local replacement targets stay clean
    Given doctor-gomod-compact-quoted-directives: the repository go.mod contains:
      """
      module example.com/app
      replace"example.com/old"=>"./kogen-canon"
      replace `example.com/old`=>`../kogen-canon`
      replace"example.com/old"=>"/work/kogen-canon"
      replace(
        `example.com/old`=>`./kogen-canon`
        "example.com/old"=>"../kogen-canon"
        `example.com/old`=>`/work/kogen-canon`
      )
      """
    When doctor-gomod-compact-quoted-directives: I run standalone doctor on the repository
    Then doctor-gomod-compact-quoted-directives: doctor exits 0 and the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
