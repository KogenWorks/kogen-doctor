Feature: Ignore commented-out kogen_credo dependencies
  Doctor keeps declared checks and auto-adds Credo only when the dependency is not commented out.

  Scenario: Full-line comment does not add Credo
    Given doctor-ignore-commented-kogen-credo-in-mix: the repository declares these checks:
      | name | command  |
      | test | mix test |
    And doctor-ignore-commented-kogen-credo-in-mix: mix.exs contains:
      """
      # {:kogen_credo, "~> 0.1"}
      """
    When doctor-ignore-commented-kogen-credo-in-mix: I run kogen-doctor on the repository
    Then doctor-ignore-commented-kogen-credo-in-mix: the completed checks and Mix calls are exactly:
      | name | command  |
      | test | mix test |

  Scenario: Inline comment does not add Credo
    Given doctor-ignore-commented-kogen-credo-in-mix: the repository declares these checks:
      | name | command  |
      | test | mix test |
    And doctor-ignore-commented-kogen-credo-in-mix: mix.exs contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        defp deps, do: [] # {:kogen_credo, "~> 0.1"}
      end
      """
    When doctor-ignore-commented-kogen-credo-in-mix: I run kogen-doctor on the repository
    Then doctor-ignore-commented-kogen-credo-in-mix: the completed checks and Mix calls are exactly:
      | name | command  |
      | test | mix test |

  Scenario: Active dependency still adds Credo
    Given doctor-ignore-commented-kogen-credo-in-mix: the repository declares these checks:
      | name | command  |
      | test | mix test |
    And doctor-ignore-commented-kogen-credo-in-mix: mix.exs contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        defp deps, do: [{:kogen_credo, "~> 0.1"}] # keep active dependency
      end
      """
    When doctor-ignore-commented-kogen-credo-in-mix: I run kogen-doctor on the repository
    Then doctor-ignore-commented-kogen-credo-in-mix: the completed checks and Mix calls are exactly:
      | name  | command                             |
      | test  | mix test                            |
      | credo | mix credo --strict --format oneline |

  Scenario: Declared Credo takes precedence
    Given doctor-ignore-commented-kogen-credo-in-mix: the repository declares these checks:
      | name  | command       |
      | test  | mix test      |
      | credo | echo declared |
    And doctor-ignore-commented-kogen-credo-in-mix: mix.exs contains:
      """
      [{:kogen_credo, "~> 0.1"}]
      """
    When doctor-ignore-commented-kogen-credo-in-mix: I run kogen-doctor on the repository
    Then doctor-ignore-commented-kogen-credo-in-mix: the completed checks and Mix calls are exactly:
      | name  | command       |
      | test  | mix test      |
      | credo | echo declared |
