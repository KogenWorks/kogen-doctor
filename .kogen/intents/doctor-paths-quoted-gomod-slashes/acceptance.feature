Feature: Scan Go module directives with quoted slashes
  This feature covers a closing parenthesis on the final entry of a `replace (...)` block.
  The first scenario uses the reported reproduction: `replace (\n\tgithub.com/KogenAI/kogen-build v0.1.0 => "./a//b")\nrequire github.com/old/kogen-build v0.1.0\n`.

  Scenario: Reproduce the missed require after a quoted replacement
    Given doctor-paths-quoted-gomod-slashes: the repository go.mod is:
      """
      replace (
      	github.com/KogenAI/kogen-build v0.1.0 => "./a//b")
      require github.com/old/kogen-build v0.1.0
      """
    When doctor-paths-quoted-gomod-slashes: I run standalone doctor on the repository
    Then doctor-paths-quoted-gomod-slashes: the Go module paths section contains exactly:
      """
      - go.mod: github.com/old/kogen-build
      """

  Scenario: Scan all directive kinds after a double-quoted target
    Given doctor-paths-quoted-gomod-slashes: the repository go.mod is:
      """
      module example.com/app
      replace (
        github.com/KogenAI/kogen-build v0.1.0 => "./a\"//b") // github.com/old/kogen-coordinator
      require github.com/old/kogen-build v0.1.0
      replace github.com/old/kogen-review => github.com/old/kogen-canon v0.1.0
      exclude github.com/old/kogen-executor v0.1.0
      tool "github.com/old//kogen-shaping/cmd/shaping" // github.com/old/kogen-setup
      """
    When doctor-paths-quoted-gomod-slashes: I run standalone doctor on the repository
    Then doctor-paths-quoted-gomod-slashes: the Go module paths section contains exactly:
      """
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/old/kogen-review
      - go.mod: github.com/old/kogen-canon
      - go.mod: github.com/old/kogen-executor
      - go.mod: github.com/old//kogen-shaping/cmd/shaping
      """

  Scenario: Scan all directive kinds after a backtick-quoted target
    Given doctor-paths-quoted-gomod-slashes: the repository go.mod is:
      """
      module example.com/app
      replace (
        github.com/KogenAI/kogen-build v0.1.0 => `./a//b`) // github.com/old/kogen-coordinator
      require github.com/old/kogen-build v0.1.0
      replace github.com/old/kogen-review => github.com/old/kogen-canon v0.1.0
      exclude github.com/old/kogen-executor v0.1.0
      tool `github.com/old//kogen-shaping/cmd/shaping` // github.com/old/kogen-setup
      """
    When doctor-paths-quoted-gomod-slashes: I run standalone doctor on the repository
    Then doctor-paths-quoted-gomod-slashes: the Go module paths section contains exactly:
      """
      - go.mod: github.com/old/kogen-build
      - go.mod: github.com/old/kogen-review
      - go.mod: github.com/old/kogen-canon
      - go.mod: github.com/old/kogen-executor
      - go.mod: github.com/old//kogen-shaping/cmd/shaping
      """

  Scenario: Ignore an old component path mentioned only in a comment
    Given doctor-paths-quoted-gomod-slashes: the repository go.mod is:
      """
      module example.com/app
      tool example.com/helper//github.com/old/kogen-build
      """
    When doctor-paths-quoted-gomod-slashes: I run standalone doctor on the repository
    Then doctor-paths-quoted-gomod-slashes: the Go module paths section contains exactly:
      """
      Clean: no old component paths.
      """
