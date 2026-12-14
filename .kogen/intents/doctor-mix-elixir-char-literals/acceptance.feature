Feature: Detect Credo after Elixir character literals
  This feature keeps the dependency tuple `{:kogen_credo, ...}` visible after a character literal.

  Background:
    Given doctor-mix-elixir-char-literals: the repository declares a test check running mix test

  Scenario: Double quote character before the dependency
    Given doctor-mix-elixir-char-literals: mix.exs contains:
      """
      defp quote_char, do: ?"
      defp deps, do: [{:kogen_credo, "~> 0.1", only: [:dev, :test]}]
      """
    When doctor-mix-elixir-char-literals: I run kogen-doctor on the repository
    Then doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Single quote character before the dependency
    Given doctor-mix-elixir-char-literals: mix.exs contains:
      """
      defp quote_char, do: ?'
      defp deps, do: [{:kogen_credo, "~> 0.1", only: [:dev, :test]}]
      """
    When doctor-mix-elixir-char-literals: I run kogen-doctor on the repository
    Then doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Hash character on an earlier line
    Given doctor-mix-elixir-char-literals: mix.exs contains:
      """
      defp quote_char, do: ?#
      defp deps, do: [{:kogen_credo, "~> 0.1", only: [:dev, :test]}]
      """
    When doctor-mix-elixir-char-literals: I run kogen-doctor on the repository
    Then doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Hash character on the same line as the dependency
    Given doctor-mix-elixir-char-literals: mix.exs contains:
      """
      defp quote_char, do: ?#; defp deps, do: [{:kogen_credo, "~> 0.1", only: [:dev, :test]}]
      """
    When doctor-mix-elixir-char-literals: I run kogen-doctor on the repository
    Then doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Escaped double quote character before the dependency
    Given doctor-mix-elixir-char-literals: mix.exs contains:
      """
      defp quote_char, do: ?\"
      defp deps, do: [{:kogen_credo, "~> 0.1", only: [:dev, :test]}]
      """
    When doctor-mix-elixir-char-literals: I run kogen-doctor on the repository
    Then doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Escaped single quote character before the dependency
    Given doctor-mix-elixir-char-literals: mix.exs contains:
      """
      defp quote_char, do: ?\'
      defp deps, do: [{:kogen_credo, "~> 0.1", only: [:dev, :test]}]
      """
    When doctor-mix-elixir-char-literals: I run kogen-doctor on the repository
    Then doctor-mix-elixir-char-literals: the completed checks and Mix calls are in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |
