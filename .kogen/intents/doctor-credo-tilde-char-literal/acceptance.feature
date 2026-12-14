Feature: Keep Credo dependencies visible after tilde characters
  This feature exercises Doctor's text scan of mix.exs, not Elixir compilation.

  Scenario: Plain tilde character before an unquoted dependency
    Given doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:
      """
      {?~s(x, {:kogen_credo, "~> 0.1"})
      """
    When doctor-credo-tilde-char-literal: I run kogen-doctor on the repository
    Then doctor-credo-tilde-char-literal: the successful checks run in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Escaped tilde character before an unquoted dependency
    Given doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:
      """
      {?\~s(x, {:kogen_credo, "~> 0.1"})
      """
    When doctor-credo-tilde-char-literal: I run kogen-doctor on the repository
    Then doctor-credo-tilde-char-literal: the successful checks run in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Tilde character before a quoted dependency atom
    Given doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:
      """
      {?~S(x, {:"kogen_credo", "~> 0.1"})
      """
    When doctor-credo-tilde-char-literal: I run kogen-doctor on the repository
    Then doctor-credo-tilde-char-literal: the successful checks run in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Identifier runes prevent tilde character recognition
    Given doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:
      """
      é?~s({:kogen_credo, "~> 0.1"})
      é?\~S({:kogen_credo, "~> 0.1"})
      """
    When doctor-credo-tilde-char-literal: I run kogen-doctor on the repository
    Then doctor-credo-tilde-char-literal: the successful checks run in this order:
      | name | command  |
      | test | mix test |

  Scenario: Real sigils still hide dependency mentions
    Given doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:
      """
      ~s(:kogen_credo)
      ~S(:kogen_credo)
      """
    When doctor-credo-tilde-char-literal: I run kogen-doctor on the repository
    Then doctor-credo-tilde-char-literal: the successful checks run in this order:
      | name | command  |
      | test | mix test |

  Scenario: Quote and hash characters still leave the dependency visible
    Given doctor-credo-tilde-char-literal: a repository declaring only mix test with this mix.exs:
      """
      ?"
      ?'
      ?#; {:kogen_credo, "~> 0.1"}
      """
    When doctor-credo-tilde-char-literal: I run kogen-doctor on the repository
    Then doctor-credo-tilde-char-literal: the successful checks run in this order:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |
