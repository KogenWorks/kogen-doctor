Feature: Flag old component paths in go.mod require and replace directives

  This feature runs kogen-doctor on fixture repositories whose go.mod files name Kogen component modules in require and replace directives.

  Scenario: A single-line require of an old component path is flagged
    Given doctor-paths-flag-old-gomod-require: the doctor binary is built
    And doctor-paths-flag-old-gomod-require: a repository named "app"
    And doctor-paths-flag-old-gomod-require: the repository file "go.mod" contains:
      """
      module example.com/app

      require github.com/KogenAI/kogen-canon v0.1.0
      """
    When doctor-paths-flag-old-gomod-require: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-require: the Go module paths report for "app" lists exactly "go.mod: github.com/KogenAI/kogen-canon"
    And doctor-paths-flag-old-gomod-require: the run for "app" exits nonzero

  Scenario: A require block flags only old component paths
    Given doctor-paths-flag-old-gomod-require: the doctor binary is built
    And doctor-paths-flag-old-gomod-require: a repository named "blockreq"
    And doctor-paths-flag-old-gomod-require: the repository file "go.mod" contains:
      """
      module example.com/app

      require (
          github.com/KogenAI/kogen-doctor v0.2.0 // indirect
          // github.com/KogenAI/kogen-loop v1.0.0
          github.com/KogenWorks/kogen-canon v0.3.0
          github.com/old/kogen-loop/v2 v2.0.0
          github.com/KogenAI/kogen-build v1.0.0
      )
      """
    When doctor-paths-flag-old-gomod-require: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-require: the Go module paths report for "blockreq" lists exactly "go.mod: github.com/KogenAI/kogen-doctor | go.mod: github.com/old/kogen-loop/v2"
    And doctor-paths-flag-old-gomod-require: the run for "blockreq" exits nonzero

  Scenario: Single-line and block replace directives flag old component paths
    Given doctor-paths-flag-old-gomod-require: the doctor binary is built
    And doctor-paths-flag-old-gomod-require: a repository named "replaced"
    And doctor-paths-flag-old-gomod-require: the repository file "go.mod" contains:
      """
      module example.com/app

      require github.com/KogenWorks/kogen-canon v0.3.0

      replace github.com/old/kogen-build v1.0.0 => example.com/fork/build v1.0.0

      replace example.com/fork => github.com/old/kogen-executor v1.0.0

      replace (
          github.com/KogenAI/kogen-setup => ../kogen-setup
          github.com/old/kogen-shaping => github.com/KogenAI/kogen-shaping v1.0.0
          github.com/KogenWorks/kogen-canon => ../kogen-canon
          example.com/other => github.com/KogenAI/kogen-review v1.2.0
      )
      """
    And doctor-paths-flag-old-gomod-require: the repository file "tools/go.mod" contains:
      """
      module example.com/tools

      require github.com/KogenAI/kogen-canon v0.1.0
      """
    When doctor-paths-flag-old-gomod-require: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-require: the Go module paths report for "replaced" lists exactly "go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-executor | go.mod: github.com/old/kogen-shaping | tools/go.mod: github.com/KogenAI/kogen-canon"
    And doctor-paths-flag-old-gomod-require: the run for "replaced" exits nonzero

  Scenario: Current component paths and comments in go.mod are clean
    Given doctor-paths-flag-old-gomod-require: the doctor binary is built
    And doctor-paths-flag-old-gomod-require: a repository named "clean"
    And doctor-paths-flag-old-gomod-require: the repository file "go.mod" contains:
      """
      module example.com/app

      // require github.com/KogenAI/kogen-canon v0.1.0
      require github.com/KogenWorks/kogen-canon v0.3.0 // github.com/KogenAI/kogen-doctor

      require (
          github.com/KogenAI/kogen-loop v1.0.0
          github.com/KogenWorks/kogen-doctor v0.2.0
          // github.com/old/kogen-build v1.0.0
      )

      replace github.com/KogenWorks/kogen-canon v0.3.0 => github.com/KogenWorks/kogen-canon v0.3.1

      replace (
          github.com/KogenAI/kogen-loop => github.com/KogenAI/kogen-loop/v2 v2.0.0
          github.com/KogenWorks/kogen-doctor => ../kogen-doctor
      )
      """
    When doctor-paths-flag-old-gomod-require: I run doctor on each repository
    Then doctor-paths-flag-old-gomod-require: the Go module paths report for "clean" lists exactly "none"
    And doctor-paths-flag-old-gomod-require: the run for "clean" exits zero
