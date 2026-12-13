Feature: Go module path report through a symlinked repository root
  This feature covers the Go module paths section of kogen-doctor's report when the repository argument is a symlink to the repository.
  The section must be the one the physical root gets, including stale imports, stale module declarations and nested modules.

  Background:
    Given doctor-scan-module-paths-through-root-link: the doctor is built

  Scenario: A stale import in a nested module is reported through the symlink
    Given doctor-scan-module-paths-through-root-link: a repository folder named "mixed" with a symlink to it
    And doctor-scan-module-paths-through-root-link: the repository file "mix.exs" contains:
      """
      defmodule Mixed.MixProject do
      end
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink
    Then doctor-scan-module-paths-through-root-link: every module section lists exactly "cli/main.go: github.com/old/kogen-canon/pkg"
    And doctor-scan-module-paths-through-root-link: every run ran the declared check
    And doctor-scan-module-paths-through-root-link: every run exited nonzero
    And doctor-scan-module-paths-through-root-link: every run exited with the same code
    And doctor-scan-module-paths-through-root-link: every module section matches the first run

  Scenario: Stale module declarations are reported through the symlink
    Given doctor-scan-module-paths-through-root-link: a repository folder named "kogen-doctor" with a symlink to it
    And doctor-scan-module-paths-through-root-link: the repository file "go.mod" contains:
      """
      module example.com/thing
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    When doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink
    Then doctor-scan-module-paths-through-root-link: every module section lists exactly "cli/go.mod: github.com/old/kogen-loop | go.mod: example.com/thing"
    And doctor-scan-module-paths-through-root-link: every run ran the declared check
    And doctor-scan-module-paths-through-root-link: every run exited nonzero
    And doctor-scan-module-paths-through-root-link: every run exited with the same code
    And doctor-scan-module-paths-through-root-link: every module section matches the first run

  Scenario: Selecting one file for model review does not narrow the module report
    Given doctor-scan-module-paths-through-root-link: a repository folder named "mixed" with a symlink to it
    And doctor-scan-module-paths-through-root-link: the repository file "mix.exs" contains:
      """
      defmodule Mixed.MixProject do
      end
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-scan-module-paths-through-root-link: every module section lists exactly "cli/main.go: github.com/old/kogen-canon/pkg"
    And doctor-scan-module-paths-through-root-link: every run ran the declared check
    And doctor-scan-module-paths-through-root-link: every run exited nonzero
    And doctor-scan-module-paths-through-root-link: every run exited with the same code
    And doctor-scan-module-paths-through-root-link: every module section matches the first run

  Scenario: A module using only current paths gets the same clean section
    Given doctor-scan-module-paths-through-root-link: a repository folder named "mixed" with a symlink to it
    And doctor-scan-module-paths-through-root-link: the repository file "mix.exs" contains:
      """
      defmodule Mixed.MixProject do
      end
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/KogenWorks/kogen-canon/pkg"
      """
    When doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink
    And doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-scan-module-paths-through-root-link: every module section is clean
    And doctor-scan-module-paths-through-root-link: every run ran the declared check
    And doctor-scan-module-paths-through-root-link: every run exited with the same code
    And doctor-scan-module-paths-through-root-link: every module section matches the first run

  Scenario: A repository without a Go module has no module section through either root
    Given doctor-scan-module-paths-through-root-link: a repository folder named "mixed" with a symlink to it
    And doctor-scan-module-paths-through-root-link: the repository file "mix.exs" contains:
      """
      defmodule Mixed.MixProject do
      end
      """
    And doctor-scan-module-paths-through-root-link: the repository file "main.go" contains:
      """
      package main

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink
    And doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-scan-module-paths-through-root-link: no run has a module section
    And doctor-scan-module-paths-through-root-link: every run ran the declared check
    And doctor-scan-module-paths-through-root-link: every run exited with the same code

  Scenario: Symlinks inside the repository and the Git folder are not inspected
    Given doctor-scan-module-paths-through-root-link: a repository folder named "mixed" with a symlink to it
    And doctor-scan-module-paths-through-root-link: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-scan-module-paths-through-root-link: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/KogenWorks/kogen-canon/pkg"
      """
    And doctor-scan-module-paths-through-root-link: the outside file "stale.go" contains:
      """
      package outside

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-scan-module-paths-through-root-link: the outside file "go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-scan-module-paths-through-root-link: the outside file "folder/go.mod" contains:
      """
      module github.com/old/kogen-build
      """
    And doctor-scan-module-paths-through-root-link: the outside file "folder/stale.go" contains:
      """
      package folder

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-scan-module-paths-through-root-link: the repository path "cli/linked.go" is a symlink to the outside path "stale.go"
    And doctor-scan-module-paths-through-root-link: the repository path "linked/go.mod" is a symlink to the outside path "go.mod"
    And doctor-scan-module-paths-through-root-link: the repository path "linked-folder" is a symlink to the outside path "folder"
    And doctor-scan-module-paths-through-root-link: the repository file ".git/stale/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-scan-module-paths-through-root-link: the repository file ".git/stale/main.go" contains:
      """
      package stale

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-scan-module-paths-through-root-link: I run doctor on the physical root and on the symlink
    Then doctor-scan-module-paths-through-root-link: every module section is clean
    And doctor-scan-module-paths-through-root-link: every run ran the declared check
    And doctor-scan-module-paths-through-root-link: every run exited with the same code
    And doctor-scan-module-paths-through-root-link: every module section matches the first run
