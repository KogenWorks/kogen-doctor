Feature: Report old Go module paths when a block closes on an entry

  Scenario: Reproduce the missed replacement target after a require block
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      require (
      	example.com/a v1.0.0)

      replace example.com/b => github.com/KogenAI/kogen-canon v0.1.0
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon
      """

  Scenario: A require entry closes its block without losing any findings
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      module example.com/app
      require (
          github.com/old/kogen-build v1.0.0)
      replace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0
      require github.com/old/kogen-loop v1.0.0
      exclude github.com/old/kogen-executor v1.0.0
      tool github.com/old/kogen-setup/cmd/setup
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/old/kogen-review
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-executor
      - go.mod: github.com/old/kogen-setup/cmd/setup
      """

  Scenario: A replace entry closes its block without losing either side
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      module example.com/app
      replace (
          github.com/old/kogen-build => github.com/old/kogen-shaping v1.0.0)
      require github.com/old/kogen-loop v1.0.0
      replace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0
      exclude github.com/old/kogen-executor v1.0.0
      tool github.com/old/kogen-setup/cmd/setup
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/old/kogen-shaping
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-review
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-executor
      - go.mod: github.com/old/kogen-setup/cmd/setup
      """

  Scenario: An exclude entry closes its block without losing any findings
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      module example.com/app
      exclude (
          github.com/old/kogen-build v1.0.0 )
      tool github.com/old/kogen-setup/cmd/setup
      require github.com/old/kogen-loop v1.0.0
      replace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0
      exclude github.com/old/kogen-executor v1.0.0
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/old/kogen-setup/cmd/setup
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-review
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-executor
      """

  Scenario: A tool entry closes its block without losing any findings
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      module example.com/app
      tool (
          github.com/old/kogen-build/cmd/build)
      exclude github.com/old/kogen-executor v1.0.0
      require github.com/old/kogen-loop v1.0.0
      replace github.com/old/kogen-review => github.com/KogenAI/kogen-canon v0.1.0
      tool github.com/old/kogen-setup/cmd/setup
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-build/cmd/build
      - go.mod: github.com/old/kogen-executor
      - go.mod: github.com/old/kogen-loop
      - go.mod: github.com/old/kogen-review
      - go.mod: github.com/KogenAI/kogen-canon
      - go.mod: github.com/old/kogen-setup/cmd/setup
      """

  Scenario: A closing parenthesis on its own line still ends the block
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      module example.com/app
      require (
          github.com/old/kogen-build v1.0.0
      )
      replace example.com/b => github.com/KogenAI/kogen-canon v0.1.0
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/KogenAI/kogen-canon
      """

  Scenario: Relative replacement targets still do not count as old module paths
    Given doctor-paths-closing-paren-entry-line: the repository go.mod is:
      """
      module example.com/app
      replace example.com/a => ../kogen-canon
      replace (
          example.com/b => ./kogen-canon)
      replace example.com/c => ../kogen-doctor
      """
    When doctor-paths-closing-paren-entry-line: I run standalone doctor on the repository
    Then doctor-paths-closing-paren-entry-line: the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
