Feature: Ignore quoted Credo mentions and longer atoms
  Background:
    Given doctor-credo-ignore-strings-and-prefixes: the repository declares these checks:
      | name | command  |
      | test | mix test |

  Scenario: Double-quoted mention does not add Credo
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      def project, do: [description: "Uses :kogen_credo"]
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name | command  |
      | test | mix test |

  Scenario: Single-quoted mention does not add Credo
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      def project, do: [description: 'Uses :kogen_credo']
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name | command  |
      | test | mix test |

  Scenario: Underscore suffix does not add Credo
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      def deps, do: [{:kogen_credo_helper, "~> 0.1"}]
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name | command  |
      | test | mix test |

  Scenario: Digit suffix does not add Credo
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      def deps, do: [{:kogen_credo2, "~> 0.1"}]
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name | command  |
      | test | mix test |

  Scenario: Active dependency still adds Credo
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      def deps, do: [{:other, "#tag"}, {:kogen_credo, "~> 0.1"}] # active
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name  | command                             |
      | test  | mix test                            |
      | credo | mix credo --strict --format oneline |

  Scenario: Commented-out dependency does not add Credo
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      # {:kogen_credo, "~> 0.1"}
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name | command  |
      | test | mix test |

  Scenario: Declared Credo takes precedence
    And doctor-credo-ignore-strings-and-prefixes: the repository also declares these checks:
      | name  | command       |
      | credo | echo declared |
    And doctor-credo-ignore-strings-and-prefixes: mix.exs contains:
      """
      def deps, do: [{:kogen_credo, "~> 0.1"}]
      """
    When doctor-credo-ignore-strings-and-prefixes: I run kogen-doctor on the repository
    Then doctor-credo-ignore-strings-and-prefixes: the ordered completed checks and Mix calls match:
      | name  | command       |
      | test  | mix test      |
      | credo | echo declared |
