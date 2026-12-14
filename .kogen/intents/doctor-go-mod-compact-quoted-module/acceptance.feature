Feature: Parse compact quoted Go module declarations

  Scenario: Read a compact double-quoted module path
    Given doctor-go-mod-compact-quoted-module: go.mod contains:
      """
      module"example.com/app"
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is "example.com/app"

  Scenario: Read a compact backtick-quoted module path
    Given doctor-go-mod-compact-quoted-module: go.mod contains:
      """
      module`example.com/app`
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is "example.com/app"

  Scenario: Ignore a longer identifier starting with module
    Given doctor-go-mod-compact-quoted-module: go.mod contains:
      """
      modulex example.com/app
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is ""

  Scenario: Keep reading a spaced module declaration
    Given doctor-go-mod-compact-quoted-module: go.mod contains:
      """
      module example.com/app
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is "example.com/app"

  Scenario: Keep reading a factored module declaration
    Given doctor-go-mod-compact-quoted-module: go.mod contains:
      """
      module (
          example.com/app
      )
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is "example.com/app"

  Scenario: Keep reading a BOM-prefixed module declaration
    Given doctor-go-mod-compact-quoted-module: go.mod begins with a UTF-8 BOM followed by:
      """
      module example.com/app
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is "example.com/app"

  Scenario: Keep ignoring comments around a module declaration
    Given doctor-go-mod-compact-quoted-module: go.mod contains:
      """
      // module example.com/ignored
      module example.com/app// note
      """
    When doctor-go-mod-compact-quoted-module: I parse the module path
    Then doctor-go-mod-compact-quoted-module: the module path is "example.com/app"
