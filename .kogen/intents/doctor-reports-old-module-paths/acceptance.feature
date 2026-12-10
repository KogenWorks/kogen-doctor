Feature: Report old Go module and sibling import paths

  Scenario: Finds old paths
    Given doctor-reports-old-module-paths: the doctor binary is built
    And doctor-reports-old-module-paths: a repository named "kogen-loop"
    And doctor-reports-old-module-paths: the repository file "go.mod" contains:
      """
      module kogen-loop

      go 1.22
      """
    And doctor-reports-old-module-paths: a repository named "kogen-doctor"
    And doctor-reports-old-module-paths: the repository file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-doctor

      go 1.22
      """
    And doctor-reports-old-module-paths: the repository file "internal/client.go" contains:
      """
      package internal
      import (
        _ "kogen-loop"
        _ "github.com/old/kogen-loop/subpkg"
      )
      """
    When doctor-reports-old-module-paths: I run doctor on each repository
    Then doctor-reports-old-module-paths: each run exits nonzero
    And doctor-reports-old-module-paths: the report for "kogen-loop" identifies "go.mod" and "kogen-loop"
    And doctor-reports-old-module-paths: the report for "kogen-doctor" identifies "internal/client.go" and "kogen-loop"
    And doctor-reports-old-module-paths: the report for "kogen-doctor" identifies "internal/client.go" and "github.com/old/kogen-loop/subpkg"

  Scenario: Clean repos pass
    Given doctor-reports-old-module-paths: the doctor binary is built
    And doctor-reports-old-module-paths: a repository named "kogen-loop"
    And doctor-reports-old-module-paths: the repository file "go.mod" contains:
      """
      module github.com/KogenAI/kogen-loop

      go 1.22
      """
    And doctor-reports-old-module-paths: a repository named "kogen-doctor"
    And doctor-reports-old-module-paths: the repository file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-doctor

      go 1.22
      """
    And doctor-reports-old-module-paths: the repository file "internal/client.go" contains:
      """
      package internal
      import _ "github.com/KogenAI/kogen-loop/subpkg"
      // A comment mentioning kogen-loop is not an import.
      """
    When doctor-reports-old-module-paths: I run doctor on each repository
    Then doctor-reports-old-module-paths: each run exits zero
    And doctor-reports-old-module-paths: every report names its repository and says clean

  Scenario: Existing checks
    When doctor-reports-old-module-paths: I run the configured checks
    Then doctor-reports-old-module-paths: all configured checks pass
