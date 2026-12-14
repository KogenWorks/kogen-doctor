Feature: Flag old component paths in go.mod replace directives without spaces around the arrow

  This feature runs kogen-doctor on fixture repositories whose go.mod files write replace directives with the arrow written directly against its neighbours.

  Scenario: Single-line replace directives flag old paths on either side of a compact arrow
    Given doctor-paths-gomod-replace-compact-arrow: the doctor binary is built
    And doctor-paths-gomod-replace-compact-arrow: a repository named "single"
    And doctor-paths-gomod-replace-compact-arrow: the repository file "go.mod" contains:
      """
      module example.com/app

      replace example.com/a v0.1.0=>github.com/KogenAI/kogen-canon v0.1.0
      replace github.com/old/kogen-build=>example.com/b
      replace github.com/old/kogen-loop v1.0.0=>github.com/old/kogen-review v1.0.0
      replace example.com/c=>github.com/KogenWorks/kogen-canon
      """
    When doctor-paths-gomod-replace-compact-arrow: I run doctor on each repository
    Then doctor-paths-gomod-replace-compact-arrow: the Go module paths report for "single" lists exactly "go.mod: github.com/KogenAI/kogen-canon | go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-loop | go.mod: github.com/old/kogen-review"
    And doctor-paths-gomod-replace-compact-arrow: the run for "single" exits nonzero

  Scenario: Replace blocks flag old paths on either side of a compact arrow
    Given doctor-paths-gomod-replace-compact-arrow: the doctor binary is built
    And doctor-paths-gomod-replace-compact-arrow: a repository named "block"
    And doctor-paths-gomod-replace-compact-arrow: the repository file "go.mod" contains:
      """
      module example.com/app

      replace (
          example.com/a=>github.com/KogenAI/kogen-canon v0.1.0
          github.com/old/kogen-build v1.0.0=>github.com/old/kogen-loop v1.0.0
          github.com/old/kogen-review=>example.com/b
          github.com/KogenWorks/kogen-doctor=>github.com/KogenWorks/kogen-doctor v1.0.0
      )
      """
    When doctor-paths-gomod-replace-compact-arrow: I run doctor on each repository
    Then doctor-paths-gomod-replace-compact-arrow: the Go module paths report for "block" lists exactly "go.mod: github.com/KogenAI/kogen-canon | go.mod: github.com/old/kogen-build | go.mod: github.com/old/kogen-loop | go.mod: github.com/old/kogen-review"
    And doctor-paths-gomod-replace-compact-arrow: the run for "block" exits nonzero

  Scenario: Local replacement targets after a compact arrow stay clean
    Given doctor-paths-gomod-replace-compact-arrow: the doctor binary is built
    And doctor-paths-gomod-replace-compact-arrow: a repository named "local"
    And doctor-paths-gomod-replace-compact-arrow: the repository file "go.mod" contains:
      """
      module example.com/app

      replace github.com/KogenWorks/kogen-canon=>./kogen-canon
      replace github.com/KogenAI/kogen-loop v1.0.0=>../kogen-loop
      replace github.com/KogenAI/kogen-build=>/abs/kogen-build
      replace (
          github.com/KogenAI/kogen-review=>./kogen-review
          github.com/KogenAI/kogen-setup v1.0.0=>/work/kogen-setup
      )
      """
    When doctor-paths-gomod-replace-compact-arrow: I run doctor on each repository
    Then doctor-paths-gomod-replace-compact-arrow: the Go module paths report for "local" lists exactly "none"
    And doctor-paths-gomod-replace-compact-arrow: the run for "local" exits zero
