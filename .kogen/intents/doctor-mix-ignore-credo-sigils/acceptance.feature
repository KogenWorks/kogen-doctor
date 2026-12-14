Feature: Ignore Credo mentions inside Mix sigils
  Doctor keeps the declared Mix check and adds Credo only for an active atom outside a sigil.

  Scenario: Ignore a parenthesized string sigil
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def project, do: [description: ~s(:kogen_credo)]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore a bracketed raw sigil
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def project, do: [description: ~S[:kogen_credo]]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore a word list sigil
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def words, do: ~w(:kogen_credo)
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore a slash-delimited string sigil
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def project, do: [description: ~s/:kogen_credo/]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore a double-quoted raw sigil
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def project, do: [description: ~S":kogen_credo"]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore an atom after an escaped lowercase closer
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def project, do: [description: ~s(a\) :kogen_credo)]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name | command  |
      | test | mix test |

  Scenario: Detect the active dependency after a raw closer
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def description, do: ~S(a\); defp deps, do: [{:kogen_credo, "~> 0.1"}]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |

  Scenario: Detect the active dependency after an ordinary sigil
    Given doctor-mix-ignore-credo-sigils: the Mix project with a declared test check contains:
      """
      defmodule Demo.MixProject do
        use Mix.Project
        def description, do: ~s(# "literal"); defp deps, do: [{:kogen_credo, "~> 0.1"}]
      end
      """
    When doctor-mix-ignore-credo-sigils: I run kogen-doctor on the project
    Then doctor-mix-ignore-credo-sigils: the ordered successful checks and Mix calls are:
      | name  | command                           |
      | test  | mix test                          |
      | credo | mix credo --strict --format oneline |
