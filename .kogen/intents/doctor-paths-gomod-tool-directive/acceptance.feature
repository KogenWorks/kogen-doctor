Feature: Flag old component paths in go.mod tool directives

  This feature runs kogen-doctor on fixture repositories whose go.mod files name Kogen component modules in tool directives.

  Scenario: A parenthesized tool block flags an old component path
    Given doctor-paths-gomod-tool-directive: the doctor binary is built
    And doctor-paths-gomod-tool-directive: a repository named "toolblock"
    And doctor-paths-gomod-tool-directive: the repository file "go.mod" contains:
      """
      module example.com/app

      tool (
          github.com/KogenAI/kogen-canon
      )
      """
    When doctor-paths-gomod-tool-directive: I run doctor on each repository
    Then doctor-paths-gomod-tool-directive: the Go module paths report for "toolblock" lists exactly "go.mod: github.com/KogenAI/kogen-canon"
    And doctor-paths-gomod-tool-directive: the run for "toolblock" exits nonzero

  Scenario: Single-line tool directives flag only old component paths
    Given doctor-paths-gomod-tool-directive: the doctor binary is built
    And doctor-paths-gomod-tool-directive: a repository named "toolline"
    And doctor-paths-gomod-tool-directive: the repository file "go.mod" contains:
      """
      module example.com/app

      tool github.com/KogenAI/kogen-canon
      tool "github.com/old/kogen-loop/cmd/loop" // github.com/KogenWorks/kogen-canon
      tool github.com/KogenWorks/kogen-canon
      """
    When doctor-paths-gomod-tool-directive: I run doctor on each repository
    Then doctor-paths-gomod-tool-directive: the Go module paths report for "toolline" lists exactly "go.mod: github.com/KogenAI/kogen-canon | go.mod: github.com/old/kogen-loop/cmd/loop"
    And doctor-paths-gomod-tool-directive: the run for "toolline" exits nonzero

  Scenario: Compact tool directives flag old component paths
    Given doctor-paths-gomod-tool-directive: the doctor binary is built
    And doctor-paths-gomod-tool-directive: a repository named "toolcompact"
    And doctor-paths-gomod-tool-directive: the repository file "go.mod" contains:
      """
      module example.com/app

      tool(
          github.com/old/kogen-build
          github.com/KogenWorks/kogen-canon
      )
      tool(github.com/old/kogen-loop)
      tool ( github.com/KogenAI/kogen-doctor )
      tool(github.com/KogenAI/kogen-loop)
      """
    When doctor-paths-gomod-tool-directive: I run doctor on each repository
    Then doctor-paths-gomod-tool-directive: the Go module paths report for "toolcompact" lists exactly "go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-loop | go.mod: github.com/KogenAI/kogen-doctor"
    And doctor-paths-gomod-tool-directive: the run for "toolcompact" exits nonzero

  Scenario: Current component paths and comments in tool directives are clean
    Given doctor-paths-gomod-tool-directive: the doctor binary is built
    And doctor-paths-gomod-tool-directive: a repository named "clean"
    And doctor-paths-gomod-tool-directive: the repository file "go.mod" contains:
      """
      module example.com/app

      // tool github.com/old/kogen-canon
      tool github.com/KogenWorks/kogen-canon // github.com/old/kogen-build

      tool (
          github.com/KogenAI/kogen-loop/cmd/loop
          github.com/KogenWorks/kogen-doctor
          // github.com/old/kogen-review
      )
      tool(github.com/KogenWorks/kogen-canon)
      tool ( github.com/KogenWorks/kogen-doctor )
      """
    When doctor-paths-gomod-tool-directive: I run doctor on each repository
    Then doctor-paths-gomod-tool-directive: the Go module paths report for "clean" lists exactly "none"
    And doctor-paths-gomod-tool-directive: the run for "clean" exits zero
