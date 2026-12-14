Feature: Flag old component paths in compact and single-line go.mod directives

  This feature runs kogen-doctor on fixture repositories whose go.mod files write require, replace and exclude directives with parentheses but without a space before the opening parenthesis, or on a single line.

  Scenario: Blocks opened without a space before the parenthesis flag old component paths
    Given doctor-paths-gomod-compact-parens: the doctor binary is built
    And doctor-paths-gomod-compact-parens: a repository named "compact"
    And doctor-paths-gomod-compact-parens: the repository file "go.mod" contains:
      """
      module example.com/app

      require(
      	github.com/old/kogen-build v0.1.0
      	github.com/KogenWorks/kogen-canon v1.0.0 // github.com/old/kogen-loop
      )

      replace(
      	github.com/old/kogen-loop => ../kogen-loop
      	github.com/KogenAI/kogen-review => github.com/old/kogen-canon v1.0.0
      	github.com/KogenWorks/kogen-doctor => /tmp/kogen-doctor
      )

      exclude(
      	"github.com/old/kogen-shaping/v2" v2.0.0
      	github.com/KogenAI/kogen-executor v1.0.0
      )
      """
    When doctor-paths-gomod-compact-parens: I run doctor on each repository
    Then doctor-paths-gomod-compact-parens: the Go module paths report for "compact" lists exactly "go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-loop | go.mod: github.com/old/kogen-canon | go.mod: github.com/old/kogen-shaping/v2"

  Scenario: Single-line parenthesized directives flag old paths and leave later lines judged normally
    Given doctor-paths-gomod-compact-parens: the doctor binary is built
    And doctor-paths-gomod-compact-parens: a repository named "oneline"
    And doctor-paths-gomod-compact-parens: the repository file "go.mod" contains:
      """
      module example.com/app

      require ( github.com/old/kogen-build v0.1.0 )
      replace ( github.com/old/kogen-loop v1.0.0 => ../kogen-loop )
      exclude ( github.com/KogenAI/kogen-canon v0.0.1 )
      replace github.com/old/kogen-doctor v1.0.0 => github.com/KogenWorks/kogen-canon v1.0.0
      require github.com/old/kogen-executor v1.0.0
      exclude github.com/KogenWorks/kogen-canon v1.0.0
      """
    When doctor-paths-gomod-compact-parens: I run doctor on each repository
    Then doctor-paths-gomod-compact-parens: the Go module paths report for "oneline" lists exactly "go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-loop | go.mod: github.com/KogenAI/kogen-canon | go.mod: github.com/old/kogen-doctor | go.mod: github.com/old/kogen-executor"

  Scenario: Current component paths and local replace targets in such directives are clean
    Given doctor-paths-gomod-compact-parens: the doctor binary is built
    And doctor-paths-gomod-compact-parens: a repository named "clean"
    And doctor-paths-gomod-compact-parens: the repository file "go.mod" contains:
      """
      module example.com/app

      require(
      	github.com/KogenWorks/kogen-canon v1.0.0
      	github.com/KogenAI/kogen-loop v1.0.0 // github.com/old/kogen-build
      )

      replace(
      	github.com/KogenWorks/kogen-canon => ../kogen-canon
      	github.com/KogenAI/kogen-loop => /work/kogen-loop
      )

      exclude(
      	github.com/KogenWorks/kogen-doctor v0.2.0
      )

      require ( github.com/KogenAI/kogen-review v1.0.0 )
      replace ( github.com/KogenAI/kogen-setup => ./kogen-setup )
      exclude ( github.com/KogenAI/kogen-shaping v0.1.0 )
      """
    When doctor-paths-gomod-compact-parens: I run doctor on each repository
    Then doctor-paths-gomod-compact-parens: the Go module paths report for "clean" lists exactly "none"
