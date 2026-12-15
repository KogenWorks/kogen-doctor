Feature: Distinguish Canon subpackages from stale component roots

  This feature checks the Go module paths section of standalone Doctor.

  Background:
    Given doctor-paths-subpackage-named-kogen-canon: the Doctor binary is built

  Scenario: A Canon-named subpackage under a current component is not stale
    Given doctor-paths-subpackage-named-kogen-canon: a checkout named "checkout"
    And doctor-paths-subpackage-named-kogen-canon: the file "go.mod" contains:
      """
      module example.com/app
      """
    And doctor-paths-subpackage-named-kogen-canon: the file "a.go" contains:
      """
      package app
      import (
          _ "github.com/KogenAI/kogen-build/internal/kogen-canon"
          _ "github.com/KogenWorks/kogen-doctor/internal/kogen-canon"
      )
      """
    When doctor-paths-subpackage-named-kogen-canon: I run standalone Doctor on the checkout
    Then doctor-paths-subpackage-named-kogen-canon: Doctor exits 0 and the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """

  Scenario: Old Canon import roots and their subpackages are still reported
    Given doctor-paths-subpackage-named-kogen-canon: a checkout named "checkout"
    And doctor-paths-subpackage-named-kogen-canon: the file "go.mod" contains:
      """
      module example.com/app
      """
    And doctor-paths-subpackage-named-kogen-canon: the file "a.go" contains:
      """
      package app
      import (
          _ "github.com/KogenAI/kogen-canon"
          _ "github.com/KogenAI/kogen-canon/pkg"
          _ "github.com/old/kogen-canon"
      )
      """
    When doctor-paths-subpackage-named-kogen-canon: I run standalone Doctor on the checkout
    Then doctor-paths-subpackage-named-kogen-canon: Doctor exits 1 and the Go module paths section is exactly:
      """
      - a.go: github.com/KogenAI/kogen-canon
      - a.go: github.com/KogenAI/kogen-canon/pkg
      - a.go: github.com/old/kogen-canon
      """

  Scenario: A declaration with an old Canon prefix is still reported
    Given doctor-paths-subpackage-named-kogen-canon: a checkout named "kogen-canon"
    And doctor-paths-subpackage-named-kogen-canon: the file "go.mod" contains:
      """
      module github.com/KogenAI/kogen-canon/pkg
      """
    When doctor-paths-subpackage-named-kogen-canon: I run standalone Doctor on the checkout
    Then doctor-paths-subpackage-named-kogen-canon: Doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-canon/pkg
      """

  Scenario: Import precedence does not relax Canon declaration checks
    Given doctor-paths-subpackage-named-kogen-canon: a checkout named "kogen-build"
    And doctor-paths-subpackage-named-kogen-canon: the file "go.mod" contains:
      """
      module github.com/KogenAI/kogen-build/internal/kogen-canon
      """
    When doctor-paths-subpackage-named-kogen-canon: I run standalone Doctor on the checkout
    Then doctor-paths-subpackage-named-kogen-canon: Doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenAI/kogen-build/internal/kogen-canon
      """

  Scenario: A current Canon root is wrong for a Doctor checkout
    Given doctor-paths-subpackage-named-kogen-canon: a checkout named "kogen-doctor"
    And doctor-paths-subpackage-named-kogen-canon: the file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-canon
      """
    When doctor-paths-subpackage-named-kogen-canon: I run standalone Doctor on the checkout
    Then doctor-paths-subpackage-named-kogen-canon: Doctor exits 1 and the Go module paths section is exactly:
      """
      - go.mod: github.com/KogenWorks/kogen-canon
      """

  Scenario: The current Canon root and subpackages remain clean
    Given doctor-paths-subpackage-named-kogen-canon: a checkout named "kogen-canon"
    And doctor-paths-subpackage-named-kogen-canon: the file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-canon
      """
    And doctor-paths-subpackage-named-kogen-canon: the file "pkg/go.mod" contains:
      """
      module github.com/KogenWorks/kogen-canon/pkg
      """
    And doctor-paths-subpackage-named-kogen-canon: the file "a.go" contains:
      """
      package app
      import (
          _ "github.com/KogenWorks/kogen-canon"
          _ "github.com/KogenWorks/kogen-canon/pkg"
      )
      """
    When doctor-paths-subpackage-named-kogen-canon: I run standalone Doctor on the checkout
    Then doctor-paths-subpackage-named-kogen-canon: Doctor exits 0 and the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
