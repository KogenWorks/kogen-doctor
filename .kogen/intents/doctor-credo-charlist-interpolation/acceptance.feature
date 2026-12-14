Feature: Discover Credo after interpolated Elixir charlists

  Scenario: Find the dependency after a single-quoted charlist interpolation
    Given doctor-credo-charlist-interpolation: mix.exs contains:
      """
      [note: '#{"'" }', deps: [{:kogen_credo, "~> 0.1"}]]
      """
    When doctor-credo-charlist-interpolation: I run kogen-doctor on the project
    Then doctor-credo-charlist-interpolation: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Find the dependency after a triple-single-quoted charlist interpolation
    Given doctor-credo-charlist-interpolation: mix.exs contains:
      """
      [note: '''
      #{inspect('''
      inner charlist
      ''') <> "'"}
      ''', deps: [{:kogen_credo, "~> 0.1"}]]
      """
    When doctor-credo-charlist-interpolation: I run kogen-doctor on the project
    Then doctor-credo-charlist-interpolation: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: Ignore mentions inside an interpolated single-quoted charlist
    Given doctor-credo-charlist-interpolation: mix.exs contains:
      """
      [note: '#{"' :kogen_credo" <> inspect({:kogen_credo, []})} :kogen_credo', deps: []]
      """
    When doctor-credo-charlist-interpolation: I run kogen-doctor on the project
    Then doctor-credo-charlist-interpolation: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Ignore mentions inside an interpolated triple-single-quoted charlist
    Given doctor-credo-charlist-interpolation: mix.exs contains:
      """
      [note: '''
      #{inspect('''
      inner charlist
      ''') <> inspect({:kogen_credo, []})}
      :kogen_credo
      ''', deps: []]
      """
    When doctor-credo-charlist-interpolation: I run kogen-doctor on the project
    Then doctor-credo-charlist-interpolation: the successful checks in order are:
      | name | command  |
      | test | mix test |
