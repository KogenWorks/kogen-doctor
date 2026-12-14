Feature: Ignore Credo mentions inside uppercase Elixir sigils with digits

  Scenario: Parenthesized reproduction leaves Credo out
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~V1(:kogen_credo)
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Double-quoted example leaves Credo out
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~HTTP2":kogen_credo"
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Digits can be interleaved with letters
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~A0B9(:kogen_credo)
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario Outline: Other standard delimiters hide an internal Credo mention
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~V1<open>:kogen_credo<close>
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name | command  |
      | test | mix test |

    Examples:
      | open | close |
      | [    | ]     |
      | {    | }     |
      | <    | >     |
      | /    | /     |
      | \|   | \|    |
      | '    | '     |

  Scenario: A real dependency after the parenthesized sigil adds Credo
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~V1(literal); defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: A real dependency after the quoted sigil adds Credo
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~HTTP2"literal"; defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Doctor applies its raw closer rule to quoted sigils with digits
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      def x, do: ~HTTP2"literal\"; defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Double-quoted heredoc content leaves Credo out
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      @doc ~HTTP2"""
        example """ :kogen_credo
        """
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Single-quoted heredoc content leaves Credo out
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      @doc ~V1'''
        example ''' :kogen_credo
        '''
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario Outline: A real dependency after a heredoc closer adds Credo
    Given doctor-credo-digit-sigils: mix.exs contains:
      ```
      @doc ~DOC2<quotes>
        literal
        <quotes>
      defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-credo-digit-sigils: I run Doctor on the project
    Then doctor-credo-digit-sigils: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

    Examples:
      | quotes |
      | """    |
      | '''    |
