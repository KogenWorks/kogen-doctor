Feature: Reviews through a symlinked repository root match the physical root
  This feature covers kogen-doctor's two model reviews when the repository argument is a symlink to the repository.
  The reviews must send the same feature files and source files, with the same relative paths, as the physical root does.

  Background:
    Given doctor-symlinked-root-review-parity: the doctor is built

  Scenario: Whole-repository review through the symlink matches the physical root
    Given doctor-symlinked-root-review-parity: a repository whose root is reached through a symlink and also through its physical path
    And doctor-symlinked-root-review-parity: a fake Claude Code that reports no violations
    When doctor-symlinked-root-review-parity: I run doctor on the physical root with the paths ""
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths ""
    Then doctor-symlinked-root-review-parity: "every run" exited with code 0
    And doctor-symlinked-root-review-parity: "every run" reviewed exactly these feature files once each: "x.feature, pkg/y.feature, other/z.feature"
    And doctor-symlinked-root-review-parity: "every run" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml, a.go, pkg/b.go, other/c.go"

  Scenario: Scoped review through the symlink matches the physical root however the paths are written
    Given doctor-symlinked-root-review-parity: a repository whose root is reached through a symlink and also through its physical path
    And doctor-symlinked-root-review-parity: a fake Claude Code that reports no violations
    When doctor-symlinked-root-review-parity: I run doctor on the physical root with the paths "pkg a.go"
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths "pkg a.go"
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths "pkg a.go" written under the symlink
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths "pkg a.go" written under the physical root
    Then doctor-symlinked-root-review-parity: "every run" exited with code 0
    And doctor-symlinked-root-review-parity: "every run" reviewed exactly these feature files once each: "pkg/y.feature"
    And doctor-symlinked-root-review-parity: "every run" reviewed exactly these source files once each: "a.go, pkg/b.go"

  Scenario: Private settings are ignored by the whole and the scoped review
    Given doctor-symlinked-root-review-parity: a repository whose root is reached through a symlink and also through its physical path
    And doctor-symlinked-root-review-parity: a fake Claude Code that reports no violations
    When doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths ""
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths ".kogen"
    And doctor-symlinked-root-review-parity: I run doctor on the physical root with the paths ".kogen"
    Then doctor-symlinked-root-review-parity: "every run" sent nothing containing "PRIVATE-SETTINGS-TOKEN"
    And doctor-symlinked-root-review-parity: "run 2" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml"
    And doctor-symlinked-root-review-parity: "run 3" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml"

  Scenario: The physical boundary holds and a path escaping through a symlink is rejected
    Given doctor-symlinked-root-review-parity: a repository whose root is reached through a symlink and also through its physical path
    And doctor-symlinked-root-review-parity: a fake Claude Code that reports no violations
    When doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths "pkg escape/x.go"
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths "pkg"
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths ""
    Then doctor-symlinked-root-review-parity: "run 1" exited with code 2
    And doctor-symlinked-root-review-parity: "run 1" named "escape/x.go" on standard error
    And doctor-symlinked-root-review-parity: "run 1" made no Claude Code request
    And doctor-symlinked-root-review-parity: "run 2" reviewed exactly these source files once each: "pkg/b.go"
    And doctor-symlinked-root-review-parity: "run 3" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml, a.go, pkg/b.go, other/c.go"
    And doctor-symlinked-root-review-parity: "run 2" sent nothing containing "OUTSIDE-TOKEN"
    And doctor-symlinked-root-review-parity: "run 3" sent nothing containing "OUTSIDE-TOKEN"

  Scenario: The checks and review reports behave normally through the symlink
    Given doctor-symlinked-root-review-parity: a repository whose root is reached through a symlink and also through its physical path
    And doctor-symlinked-root-review-parity: a fake Claude Code that answers the principles review with "x.feature: X-MARKER — breaks a principle" and the canon review with "CANON-RULE-ONE: a.go:1 breaks the rule"
    When doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths ""
    And doctor-symlinked-root-review-parity: I run doctor on the symlink with the paths "pkg"
    Then doctor-symlinked-root-review-parity: "every run" exited with code 0
    And doctor-symlinked-root-review-parity: the report of "every run" shows the check "ok" with exit code 0 and lists "x.feature: X-MARKER — breaks a principle" and "CANON-RULE-ONE: a.go:1 breaks the rule"

  Scenario: The number of Claude Code requests does not grow with the number of files
    Given doctor-symlinked-root-review-parity: repositories with 10 and 100 feature files and source files under "bulk", each reached through a symlink at its root
    And doctor-symlinked-root-review-parity: a fake Claude Code that reports no violations
    When doctor-symlinked-root-review-parity: I run doctor on the symlink of each repository with no paths
    Then doctor-symlinked-root-review-parity: each run used at most 2 Claude Code requests and reviewed every file under "bulk"
