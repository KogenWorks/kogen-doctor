Feature: Go module path report ignores private and Git-ignored files
  This feature covers the Go module paths section of kogen-doctor's report.
  Private Kogen state and untracked files that Git ignores never create a module section or a stale-path finding.
  Tracked files and ordinary untracked project source are still checked, through the physical root and through a symlink to it, whatever file is selected for review.

  Background:
    Given doctor-ignore-private-and-ignored-go-copies: the doctor is built

  Scenario: Ignored copies in a project with a current module are not reported
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository is a Git repository
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".gitignore" contains:
      """
      scratch/
      *.generated.go
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/KogenWorks/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "scratch/archive/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "scratch/archive/old.go" contains:
      """
      package old

      import _ "github.com/old/kogen-build/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/old.generated.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: Git reports "scratch/archive/go.mod" as ignored
    And doctor-ignore-private-and-ignored-go-copies: Git reports "cli/old.generated.go" as ignored
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: every module section is clean
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 0
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check

  Scenario: Ignored and private copies alone create no module section
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository is a Git repository
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".gitignore" contains:
      """
      scratch/
      *.generated.go
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "scratch/archive/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "old.generated.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/go.mod" contains:
      """
      module github.com/old/kogen-build
      """
    And doctor-ignore-private-and-ignored-go-copies: Git reports "scratch/archive/go.mod" as ignored
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: no run has a module section
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 0
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check

  Scenario: A private run copy is not reported in a Git repository without an ignore rule
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository is a Git repository
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/KogenWorks/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/main.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: every module section is clean
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 0
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check

  Scenario: A private run copy is not reported without Git metadata
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/KogenWorks/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/main.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: every module section is clean
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 0
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check

  Scenario: A private run copy alone creates no module section without Git metadata
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".kogen/local/run/main.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: no run has a module section
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 0
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check

  Scenario: Tracked files, force-added ignored files and untracked project source are still checked
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository is a Git repository
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".gitignore" contains:
      """
      scratch/
      *.generated.go
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/main.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/main.go" is added to Git
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/extra.go" contains:
      """
      package old

      import _ "github.com/old/kogen-build/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "scratch/kept/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "scratch/kept/go.mod" is added to Git
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/kept.generated.go" contains:
      """
      package old

      import _ "github.com/old/kogen-loop/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/kept.generated.go" is added to Git
    And doctor-ignore-private-and-ignored-go-copies: the repository file "scratch/archive/go.mod" contains:
      """
      module github.com/old/kogen-doctor
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/old.generated.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: Git reports "scratch/archive/go.mod" as ignored
    And doctor-ignore-private-and-ignored-go-copies: Git reports "cli/old.generated.go" as ignored
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: every module section lists exactly "scratch/kept/go.mod: github.com/old/kogen-loop | cli/extra.go: github.com/old/kogen-build/pkg | cli/kept.generated.go: github.com/old/kogen-loop/pkg | cli/main.go: github.com/old/kogen-canon/pkg"
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 1
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check

  Scenario: Symlinks inside the repository and the Git folder are not inspected
    Given doctor-ignore-private-and-ignored-go-copies: a repository folder named "mixed" with a symlink to it
    And doctor-ignore-private-and-ignored-go-copies: the repository is a Git repository
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/go.mod" contains:
      """
      module example.com/cli
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file "cli/main.go" contains:
      """
      package main

      import _ "github.com/KogenWorks/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the outside file "stale.go" contains:
      """
      package outside

      import _ "github.com/old/kogen-canon/pkg"
      """
    And doctor-ignore-private-and-ignored-go-copies: the outside file "go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository path "cli/linked.go" is a symlink to the outside path "stale.go"
    And doctor-ignore-private-and-ignored-go-copies: the repository path "linked/go.mod" is a symlink to the outside path "go.mod"
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".git/stale/go.mod" contains:
      """
      module github.com/old/kogen-loop
      """
    And doctor-ignore-private-and-ignored-go-copies: the repository file ".git/stale/main.go" contains:
      """
      package old

      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink
    And doctor-ignore-private-and-ignored-go-copies: I run doctor on the physical root and on the symlink selecting "README.md"
    Then doctor-ignore-private-and-ignored-go-copies: every module section is clean
    And doctor-ignore-private-and-ignored-go-copies: every run exited with code 0
    And doctor-ignore-private-and-ignored-go-copies: every run ran the declared check
