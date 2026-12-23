Feature: Report stale Canon module and import paths

  This feature covers kogen-canon module declarations and sibling imports in the repository given to doctor.

  Scenario: Stale Canon module declaration
    Given doctor-recognize-stale-canon-imports: the doctor binary is built
    And doctor-recognize-stale-canon-imports: a repository named "kogen-canon"
    And doctor-recognize-stale-canon-imports: the repository file "go.mod" contains:
      """
      module github.com/old/kogen-canon

      go 1.22
      """
    When doctor-recognize-stale-canon-imports: I run doctor on each repository
    Then doctor-recognize-stale-canon-imports: each run exits nonzero
    And doctor-recognize-stale-canon-imports: the report for "kogen-canon" identifies "go.mod" and "github.com/old/kogen-canon"

  Scenario: Stale Canon sibling import
    Given doctor-recognize-stale-canon-imports: the doctor binary is built
    And doctor-recognize-stale-canon-imports: a repository named "kogen-doctor"
    And doctor-recognize-stale-canon-imports: the repository file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-doctor

      go 1.22
      """
    And doctor-recognize-stale-canon-imports: the repository file "internal/client.go" contains:
      """
      package internal
      import _ "github.com/old/kogen-canon/pkg"
      """
    When doctor-recognize-stale-canon-imports: I run doctor on each repository
    Then doctor-recognize-stale-canon-imports: each run exits nonzero
    And doctor-recognize-stale-canon-imports: the report for "kogen-doctor" identifies "internal/client.go" and "github.com/old/kogen-canon/pkg"

  Scenario: Current and unrelated Canon-like paths stay clean
    Given doctor-recognize-stale-canon-imports: the doctor binary is built
    And doctor-recognize-stale-canon-imports: a repository named "kogen-canon"
    And doctor-recognize-stale-canon-imports: the repository file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-canon

      go 1.22
      """
    And doctor-recognize-stale-canon-imports: the repository file "internal/use.go" contains:
      """
      package internal
      import _ "github.com/KogenWorks/kogen-canon/pkg/rules"
      """
    And doctor-recognize-stale-canon-imports: a repository named "kogen-doctor"
    And doctor-recognize-stale-canon-imports: the repository file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-doctor

      go 1.22
      """
    And doctor-recognize-stale-canon-imports: the repository file "internal/client.go" contains:
      """
      package internal
      import (
        _ "github.com/KogenWorks/kogen-canon"
        _ "github.com/KogenWorks/kogen-canon/pkg"
        _ "github.com/example/kogen-canon-tools/pkg"
        _ "github.com/example/canon/pkg"
      )
      """
    And doctor-recognize-stale-canon-imports: a repository named "canon-tools"
    And doctor-recognize-stale-canon-imports: the repository file "go.mod" contains:
      """
      module github.com/example/kogen-canon-tools

      go 1.22
      """
    And doctor-recognize-stale-canon-imports: the repository file "main.go" contains:
      """
      package main
      import _ "github.com/example/kogen-canon-tools/pkg"
      """
    When doctor-recognize-stale-canon-imports: I run doctor on each repository
    Then doctor-recognize-stale-canon-imports: each run exits zero
    And doctor-recognize-stale-canon-imports: the report for "kogen-canon" names its repository and says clean
    And doctor-recognize-stale-canon-imports: the report for "kogen-doctor" names its repository and says clean
    And doctor-recognize-stale-canon-imports: the report for "canon-tools" has no Go module paths section
