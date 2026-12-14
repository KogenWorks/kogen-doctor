Feature: Recognize only line-leading Elixir heredoc closers
  Doctor does not treat heredoc content in mix.exs as an active Credo dependency.

  Scenario: Ignore a mid-line triple double quote
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        def description do
          """
          example: """ :kogen_credo
          """
        end
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore a mid-line triple single quote
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        def description do
          '''
          example: ''' :kogen_credo
          '''
        end
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: A nonbreaking space is not heredoc indentation
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        def description do
          """
           """ :kogen_credo
          """
        end
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Detect a dependency after a space-indented triple double quote
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        defp deps do
          """
          example text
          """; [{:kogen_credo, "~> 0.1"}]
        end
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect a dependency after a tab-indented triple single quote
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        defp deps do
          '''
      	example text
      	'''; [{:kogen_credo, "~> 0.1"}]
        end
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |

  Scenario: Keep ignoring mentions in ordinary strings, sigils and comments
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        def double, do: ":kogen_credo"
        def single, do: ':kogen_credo'
        def sigil, do: ~s(:kogen_credo)
        def heredoc_sigil do
          ~s"""
          :kogen_credo
          """
        end
        defp deps, do: [] # {:kogen_credo, "~> 0.1"}
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Keep detecting a real dependency after ordinary literals
    Given doctor-mix-heredoc-midline-close: the project declares a test check and its mix.exs contains:
      ```
      defmodule Fixture.MixProject do
        def double, do: ":kogen_credo"
        def single, do: ':kogen_credo'
        def sigil, do: ~s(:kogen_credo)
        defp deps, do: [{:kogen_credo, "~> 0.1"}] # active
      end
      ```
    When doctor-mix-heredoc-midline-close: I run kogen-doctor on the project
    Then doctor-mix-heredoc-midline-close: the successful checks in order are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |
