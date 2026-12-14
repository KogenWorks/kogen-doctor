Feature: Escaped closing delimiters in uppercase Elixir sigils
  Doctor detects active :kogen_credo atoms in mix.exs, not atoms inside uppercase sigil content.

  Scenario: One backslash escapes a parenthesis closer
    Given doctor-raw-sigil-escaped-delim: mix.exs contains:
      ```
      ~S(foo\) :kogen_credo)
      ```
    When doctor-raw-sigil-escaped-delim: I run Doctor on the project
    Then doctor-raw-sigil-escaped-delim: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: One backslash escapes a double quote closer
    Given doctor-raw-sigil-escaped-delim: mix.exs contains:
      ```
      ~S"foo\" :kogen_credo"
      ```
    When doctor-raw-sigil-escaped-delim: I run Doctor on the project
    Then doctor-raw-sigil-escaped-delim: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Two backslashes leave the closer active
    Given doctor-raw-sigil-escaped-delim: mix.exs contains:
      ```
      ~S(foo\\) <> :kogen_credo
      ```
    When doctor-raw-sigil-escaped-delim: I run Doctor on the project
    Then doctor-raw-sigil-escaped-delim: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Three backslashes escape the closer
    Given doctor-raw-sigil-escaped-delim: mix.exs contains:
      ```
      ~S(foo\\\) :kogen_credo)
      ```
    When doctor-raw-sigil-escaped-delim: I run Doctor on the project
    Then doctor-raw-sigil-escaped-delim: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: A backslash before a non-delimiter leaves the closer active
    Given doctor-raw-sigil-escaped-delim: mix.exs contains:
      ```
      ~S(foo\bar); :kogen_credo
      ```
    When doctor-raw-sigil-escaped-delim: I run Doctor on the project
    Then doctor-raw-sigil-escaped-delim: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |
