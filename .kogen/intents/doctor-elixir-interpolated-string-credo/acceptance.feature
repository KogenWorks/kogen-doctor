Feature: Discover Credo dependencies outside Elixir interpolated literals

  The request writes the example as `"prefix #{\":kogen_credo\"}"` with escaped inner quotes.
  The first scenario writes the inner quote characters directly into mix.exs.

  Background:
    Given doctor-elixir-interpolated-string-credo: the project declares a test check

  Scenario: Ignore the reported inner string mention
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: "prefix #{":kogen_credo"}"
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore mentions across nested interpolation boundaries
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: "prefix #{inspect({:tag, "}"}) <> ":kogen_credo"} #{"inner #{":kogen_credo"}"}"
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore a mention after an inner heredoc closes
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: """
      prefix #{"""
      :kogen_credo
      """}
      still heredoc text :kogen_credo
      """
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore an inner string containing the sigil delimiter
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: ~s(prefix #{") :kogen_credo"})
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Find an unquoted dependency after an interpolated string
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: "prefix #{"# inner"}"; defp deps, do: [{:kogen_credo, []}]
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |

  Scenario: Find a double quoted dependency after an interpolated heredoc
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: """
      prefix #{"""
      inner
      """}
      suffix
      """; defp deps, do: [{:"kogen_credo", []}]
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |

  Scenario: Find a single quoted dependency after an interpolated sigil
    Given doctor-elixir-interpolated-string-credo: mix.exs contains:
      ```
      def note, do: ~s(prefix #{")"}); defp deps, do: [{:'kogen_credo', []}]
      ```
    When doctor-elixir-interpolated-string-credo: I run kogen-doctor on the project
    Then doctor-elixir-interpolated-string-credo: the successful checks in order are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |
