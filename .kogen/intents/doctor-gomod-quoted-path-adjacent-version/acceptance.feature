Feature: Report old Go paths before adjacent tokens

  Scenario: Double-quoted paths in single-line directives
    Given doctor-gomod-quoted-path-adjacent-version: the repository go.mod contains:
      """
      module example.com/app
      require "github.com/old/kogen-canon"v0.1.0
      replace "github.com/old/kogen-setup"v0.1.0 => "github.com/old/kogen-doctor"v0.2.0
      exclude "github.com/old/kogen-loop"v0.1.0
      tool "github.com/old/kogen-loop/cmd/loop"extra
      """
    When doctor-gomod-quoted-path-adjacent-version: I run standalone doctor on the repository
    Then doctor-gomod-quoted-path-adjacent-version: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-canon
      - go.mod: github.com/old/kogen-setup
      - go.mod: github.com/old/kogen-doctor
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-loop/cmd/loop
      """

  Scenario: Backtick-quoted paths in single-line directives
    Given doctor-gomod-quoted-path-adjacent-version: the repository go.mod contains:
      """
      module example.com/app
      require `github.com/old/kogen-canon`v0.1.0
      replace `github.com/old/kogen-setup`v0.1.0 => `github.com/old/kogen-doctor`v0.2.0
      exclude `github.com/old/kogen-loop`v0.1.0
      tool `github.com/old/kogen-loop/cmd/loop`extra
      """
    When doctor-gomod-quoted-path-adjacent-version: I run standalone doctor on the repository
    Then doctor-gomod-quoted-path-adjacent-version: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-canon
      - go.mod: github.com/old/kogen-setup
      - go.mod: github.com/old/kogen-doctor
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-loop/cmd/loop
      """

  Scenario: Double-quoted paths in parenthesized blocks
    Given doctor-gomod-quoted-path-adjacent-version: the repository go.mod contains:
      """
      module example.com/app
      require (
        "github.com/old/kogen-canon"v0.1.0
      )
      replace (
        "github.com/old/kogen-setup"v0.1.0 => "github.com/old/kogen-doctor"v0.2.0
      )
      exclude (
        "github.com/old/kogen-loop"v0.1.0
      )
      tool (
        "github.com/old/kogen-loop/cmd/loop"extra
      )
      """
    When doctor-gomod-quoted-path-adjacent-version: I run standalone doctor on the repository
    Then doctor-gomod-quoted-path-adjacent-version: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-canon
      - go.mod: github.com/old/kogen-setup
      - go.mod: github.com/old/kogen-doctor
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-loop/cmd/loop
      """

  Scenario: Backtick-quoted paths in parenthesized blocks
    Given doctor-gomod-quoted-path-adjacent-version: the repository go.mod contains:
      """
      module example.com/app
      require (
        `github.com/old/kogen-canon`v0.1.0
      )
      replace (
        `github.com/old/kogen-setup`v0.1.0 => `github.com/old/kogen-doctor`v0.2.0
      )
      exclude (
        `github.com/old/kogen-loop`v0.1.0
      )
      tool (
        `github.com/old/kogen-loop/cmd/loop`extra
      )
      """
    When doctor-gomod-quoted-path-adjacent-version: I run standalone doctor on the repository
    Then doctor-gomod-quoted-path-adjacent-version: doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-canon
      - go.mod: github.com/old/kogen-setup
      - go.mod: github.com/old/kogen-doctor
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-loop/cmd/loop
      """
