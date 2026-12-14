Feature: Detect Credo dependencies after uppercase sigils ending in backslash
  Doctor distinguishes an active dependency after an uppercase sigil from text inside a lowercase sigil.

  Background:
    Given doctor-credo-raw-sigil-backslash: a project declaring only the check "test" with command "mix test"

  Scenario: Detect the dependency after quoted uppercase S
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      [desc: ~S"trailing\", deps: [{:kogen_credo, "~> 0.1"}]]
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect the dependency after a parenthesized sigil
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      [desc: ~S(path\), deps: [{:kogen_credo, "~> 0.1"}]]
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect the dependency after a bracketed word list
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      [desc: ~W[path\], deps: [{:kogen_credo, "~> 0.1"}]]
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect the dependency after a slash regex
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      [desc: ~R/path\/, deps: [{:kogen_credo, "~> 0.1"}]]
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect the dependency after an uppercase charlist
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      [desc: ~C'path\', deps: [{:kogen_credo, "~> 0.1"}]]
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect the dependency after a multi-letter sigil
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      [desc: ~FOO"path\", deps: [{:kogen_credo, "~> 0.1"}]]
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Ignore the atom inside a quoted lowercase sigil
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      ~s"\" :kogen_credo"
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore the atom inside a paired lowercase sigil
    Given doctor-credo-raw-sigil-backslash: mix.exs contains:
      ```
      ~s(a\) :kogen_credo)
      ```
    When doctor-credo-raw-sigil-backslash: I run Doctor on the project
    Then doctor-credo-raw-sigil-backslash: the successful checks in order are:
      | name | command  |
      | test | mix test |
