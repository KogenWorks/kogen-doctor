Feature: Flag old component paths in go.mod exclude directives

  This feature runs kogen-doctor on fixture repositories whose go.mod files name Kogen component modules in exclude directives.

  Scenario: A single-line exclude of an old component path is flagged
    Given doctor-paths-flag-old-gomod-exclude: the doctor binary is built
    And doctor-paths-flag-old-gomod-exclude: a repository named "app"
    And doctor-paths-flag-old-gomod-exclude: the repository file "go.mod" contains:
      """
      module example.com/app

      exclude github.com/KogenAI/kogen-canon v0.0.1
      """
    When doctor-paths-flag-old-gomod-exclude: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-exclude: the Go module paths report for "app" lists exactly "go.mod: github.com/KogenAI/kogen-canon"
    And doctor-paths-flag-old-gomod-exclude: the run for "app" exits nonzero

  Scenario: An exclude block flags only old component paths
    Given doctor-paths-flag-old-gomod-exclude: the doctor binary is built
    And doctor-paths-flag-old-gomod-exclude: a repository named "blockexc"
    And doctor-paths-flag-old-gomod-exclude: the repository file "go.mod" contains:
      """
      module example.com/app

      exclude github.com/old/kogen-build v1.0.0
      exclude "github.com/old/kogen-loop" v1.0.0 // github.com/KogenWorks/kogen-canon

      exclude (
          github.com/KogenAI/kogen-doctor v0.2.0 // indirect
          // github.com/old/kogen-review v1.0.0
          github.com/KogenWorks/kogen-canon v0.0.1
          "github.com/old/kogen-shaping/v2" v2.0.0
          github.com/KogenAI/kogen-executor v1.0.0
      )
      """
    When doctor-paths-flag-old-gomod-exclude: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-exclude: the Go module paths report for "blockexc" lists exactly "go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-loop | go.mod: github.com/KogenAI/kogen-doctor | go.mod: github.com/old/kogen-shaping/v2"
    And doctor-paths-flag-old-gomod-exclude: the run for "blockexc" exits nonzero

  Scenario: Current component paths and comments in exclude directives are clean
    Given doctor-paths-flag-old-gomod-exclude: the doctor binary is built
    And doctor-paths-flag-old-gomod-exclude: a repository named "clean"
    And doctor-paths-flag-old-gomod-exclude: the repository file "go.mod" contains:
      """
      module example.com/app

      // exclude github.com/old/kogen-canon v0.0.1
      exclude github.com/KogenWorks/kogen-canon v0.0.1 // github.com/old/kogen-build

      exclude (
          github.com/KogenAI/kogen-loop v1.0.0
          github.com/KogenWorks/kogen-doctor v0.2.0
          // github.com/old/kogen-review v1.0.0
      )
      """
    When doctor-paths-flag-old-gomod-exclude: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-exclude: the Go module paths report for "clean" lists exactly "none"
    And doctor-paths-flag-old-gomod-exclude: the run for "clean" exits zero
