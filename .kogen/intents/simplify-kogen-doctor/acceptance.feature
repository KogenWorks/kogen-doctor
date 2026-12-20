Feature: Simplify kogen_credo detection in checksForRepo
  This feature verifies that Doctor appends the credo check using a single regular expression for :kogen_credo not followed by a letter, digit or underscore.

  Scenario: Plain dependency adds Credo
    Given simplify-kogen-doctor: a repository with declared checks:
      | name | run      |
      | test | mix test |
    And simplify-kogen-doctor: mix.exs contains:
      """
      defp deps, do: [{:kogen_credo, "~> 0.1"}]
      """
    When simplify-kogen-doctor: I run Doctor on the repository
    Then simplify-kogen-doctor: the successful checks in order are:
      | name  | command                             |
      | test  | mix test                            |
      | credo | mix credo --strict --format oneline |

  Scenario: No atom leaves checks unchanged
    Given simplify-kogen-doctor: a repository with declared checks:
      | name | run      |
      | test | mix test |
    And simplify-kogen-doctor: mix.exs contains:
      """
      defp deps, do: [{:credo, "~> 1.7"}]
      """
    When simplify-kogen-doctor: I run Doctor on the repository
    Then simplify-kogen-doctor: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Longer name starting with the atom gets no Credo
    Given simplify-kogen-doctor: a repository with declared checks:
      | name | run      |
      | test | mix test |
    And simplify-kogen-doctor: mix.exs contains:
      """
      defp deps, do: [{:kogen_credo_helper, "~> 0.1"}, {:kogen_credo2, "~> 0.1"}]
      """
    When simplify-kogen-doctor: I run Doctor on the repository
    Then simplify-kogen-doctor: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Declared credo check is not duplicated
    Given simplify-kogen-doctor: a repository with declared checks:
      | name  | run           |
      | test  | mix test      |
      | credo | echo declared |
    And simplify-kogen-doctor: mix.exs contains:
      """
      defp deps, do: [{:kogen_credo, "~> 0.1"}]
      """
    When simplify-kogen-doctor: I run Doctor on the repository
    Then simplify-kogen-doctor: the successful checks in order are:
      | name  | command       |
      | test  | mix test      |
      | credo | echo declared |

  Scenario: Commented-out dependency adds Credo
    Given simplify-kogen-doctor: a repository with declared checks:
      | name | run      |
      | test | mix test |
    And simplify-kogen-doctor: mix.exs contains:
      """
      # {:kogen_credo, "~> 0.1"}
      """
    When simplify-kogen-doctor: I run Doctor on the repository
    Then simplify-kogen-doctor: the successful checks in order are:
      | name  | command                             |
      | test  | mix test                            |
      | credo | mix credo --strict --format oneline |

  Scenario: Quoted atom does not add Credo
    Given simplify-kogen-doctor: a repository with declared checks:
      | name | run      |
      | test | mix test |
    And simplify-kogen-doctor: mix.exs contains:
      """
      defp deps, do: [{:"kogen_credo", "~> 0.1"}, {:'kogen_credo', "~> 0.1"}]
      """
    When simplify-kogen-doctor: I run Doctor on the repository
    Then simplify-kogen-doctor: the successful checks in order are:
      | name  | command  |
      | test  | mix test |
