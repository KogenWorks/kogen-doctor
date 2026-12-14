Feature: Recognize quoted kogen_credo atoms in mix.exs
  Doctor adds the same Credo check for an exact quoted atom as for the unquoted atom.

  Scenario: Double-quoted dependency adds Credo
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def deps, do: [{:"kogen_credo", "~> 0.1"}]
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name  | command                                |
      | test  | mix test                               |
      | credo | mix credo --strict --format oneline    |

  Scenario: Single-quoted dependency adds Credo
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def deps, do: [{:'kogen_credo', "~> 0.1"}]
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name  | command                                |
      | test  | mix test                               |
      | credo | mix credo --strict --format oneline    |

  Scenario: Unquoted dependency still adds Credo
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def deps, do: [{:kogen_credo, "~> 0.1"}]
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name  | command                                |
      | test  | mix test                               |
      | credo | mix credo --strict --format oneline    |

  Scenario Outline: A longer quoted atom leaves Credo out
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def deps, do: [{<atom>, "~> 0.1"}]
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name | command  |
      | test | mix test |

    Examples:
      | atom                 |
      | :"kogen_credo_extra" |
      | :'kogen_credo_extra' |

  Scenario Outline: An ordinary quoted string leaves Credo out
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def description, do: <string>
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name | command  |
      | test | mix test |

    Examples:
      | string         |
      | "kogen_credo"  |
      | ":kogen_credo" |

  Scenario Outline: A quoted spelling immediately after another colon leaves Credo out
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      @type sample :<atom>
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name | command  |
      | test | mix test |

    Examples:
      | atom           |
      | :"kogen_credo" |
      | :'kogen_credo' |

  Scenario: Quoted atoms in a comment leave Credo out
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def deps, do: [] # {:"kogen_credo", "~> 0.1"}, {:'kogen_credo', "~> 0.1"}
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Quoted atom text inside a string leaves Credo out
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def description, do: ':"kogen_credo"'
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Quoted atoms inside a sigil leave Credo out
    Given doctor-credo-quoted-atom: mix.exs contains:
      """
      def description, do: ~S/:"kogen_credo" and :'kogen_credo'/
      """
    When doctor-credo-quoted-atom: I run Doctor on the project
    Then doctor-credo-quoted-atom: the successful checks in order are:
      | name | command  |
      | test | mix test |
