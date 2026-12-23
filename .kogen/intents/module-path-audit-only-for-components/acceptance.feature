Feature: Module path audit only where Kogen's components are involved
  This feature runs standalone Doctor on fixture repositories and reads the README of this repository.

  Scenario: An ordinary Go project gets no module path section
    Given module-path-audit-only-for-components: a repository folder named "shop"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module example.com/shop

      go 1.22

      require example.com/money v1.2.0
      replace example.com/money => ../money
      """
    And module-path-audit-only-for-components: the file "main.go" contains:
      """
      package main

      import (
        _ "example.com/money/currency"
        _ "example.com/shop/internal/cart"
      )
      """
    When module-path-audit-only-for-components: I run doctor on the repository and again without its go.mod
    Then module-path-audit-only-for-components: the report contains neither "Go module paths" nor "component paths"
    And module-path-audit-only-for-components: both runs exit with status 0

  Scenario: A dependency whose name only begins with a component name gets no section
    Given module-path-audit-only-for-components: a repository folder named "shop"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module example.com/shop
      require example.com/kogen-loop-tools v1.0.0
      """
    And module-path-audit-only-for-components: the file "main.go" contains:
      """
      package main

      import _ "example.com/kogen-loop-tools/pkg"
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the report contains neither "Go module paths" nor "component paths"
    And module-path-audit-only-for-components: the exit status is 0

  Scenario: A local folder target of a replace is not a module
    Given module-path-audit-only-for-components: a repository folder named "app"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module example.com/app
      replace example.com/runner => ../kogen-loop
      replace example.com/setup => /work/kogen-setup
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the report contains neither "Go module paths" nor "component paths"
    And module-path-audit-only-for-components: the exit status is 0

  Scenario: A repository without go.mod gets no section
    Given module-path-audit-only-for-components: a repository folder named "app"
    And module-path-audit-only-for-components: the file "main.go" contains:
      """
      package main

      import _ "github.com/old/kogen-loop"
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the report contains neither "Go module paths" nor "component paths"
    And module-path-audit-only-for-components: the exit status is 0

  Scenario: A component that declares its old module path is reported
    Given module-path-audit-only-for-components: a repository folder named "checkout"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module kogen-loop
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the Go module paths section is exactly:
      """
      - go.mod: kogen-loop
      """
    And module-path-audit-only-for-components: the exit status is 1

  Scenario: A component without old paths is clean
    Given module-path-audit-only-for-components: a repository folder named "checkout"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-doctor
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
    And module-path-audit-only-for-components: the exit status is 0

  Scenario: An app that requires an old component path is reported
    Given module-path-audit-only-for-components: a repository folder named "app"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module example.com/app
      require github.com/old/kogen-loop v1.0.0
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the Go module paths section is exactly:
      """
      - go.mod: github.com/old/kogen-loop
      """
    And module-path-audit-only-for-components: the exit status is 1

  Scenario Outline: An app whose go.mod names a current component path is clean
    Given module-path-audit-only-for-components: a repository folder named "app"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module example.com/app
      <directive>
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
    And module-path-audit-only-for-components: the exit status is 0

    Examples:
      | directive                                                          |
      | require github.com/KogenAI/kogen-loop v1.0.0                       |
      | replace github.com/KogenAI/kogen-loop => ../loop                   |
      | replace example.com/runner => github.com/KogenAI/kogen-loop v1.0.0 |
      | exclude github.com/KogenAI/kogen-loop v1.0.0                       |
      | tool github.com/KogenAI/kogen-loop/cmd/loop                        |

  Scenario: An app whose Go file imports a current component path is clean
    Given module-path-audit-only-for-components: a repository folder named "app"
    And module-path-audit-only-for-components: the file "go.mod" contains:
      """
      module example.com/app
      """
    And module-path-audit-only-for-components: the file "main.go" contains:
      """
      package main

      import _ "github.com/KogenAI/kogen-loop/sys"
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
    And module-path-audit-only-for-components: the exit status is 0

  Scenario: A go.mod in a folder named like a component keeps the section
    Given module-path-audit-only-for-components: a repository folder named "app"
    And module-path-audit-only-for-components: the file "tools/kogen-setup/go.mod" contains:
      """
      go 1.22
      """
    When module-path-audit-only-for-components: I run doctor on the repository
    Then module-path-audit-only-for-components: the Go module paths section is exactly:
      """
      Clean: no old component paths.
      """
    And module-path-audit-only-for-components: the exit status is 0

  Scenario: The README describes the audit and lists no revision numbers
    When module-path-audit-only-for-components: I read README.md of this repository
    Then module-path-audit-only-for-components: README.md contains no 40-character revision number
    And module-path-audit-only-for-components: README.md does not contain "6258bd797320"
    And module-path-audit-only-for-components: README.md contains "Kogen's own components"
