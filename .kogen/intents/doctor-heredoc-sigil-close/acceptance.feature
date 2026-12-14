Feature: Close Elixir heredoc sigils only after spaces or tabs

  Background:
    Given doctor-heredoc-sigil-close: the project declares the test check

  Scenario: Interpolated double quotes mid-line remain content
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~s"""
        example """ :kogen_credo
        """
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Raw double quotes mid-line remain content
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~S"""
        example """ :kogen_credo
        """
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Interpolated single quotes mid-line remain content
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~s'''
        example ''' :kogen_credo
        '''
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Raw single quotes mid-line remain content
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~S'''
        example ''' :kogen_credo
        '''
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Multi-letter raw double quotes mid-line remain content
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~DOC"""
        example """ :kogen_credo
        """
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: Multi-letter raw single quotes mid-line remain content
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~DOC'''
        example ''' :kogen_credo
        '''
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario: A nonbreaking space does not permit closure
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~S"""
       """ :kogen_credo
      """
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name | command  |
      | test | mix test |

  Scenario Outline: A real dependency follows the closer for <sigil><quotes>
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc <sigil><quotes>
        example <quotes> text
        <quotes>
      defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

    Examples:
      | sigil | quotes |
      | ~s    | """    |
      | ~S    | """    |
      | ~s    | '''    |
      | ~S    | '''    |
      | ~DOC  | """    |
      | ~DOC  | '''    |

  Scenario: A column-zero closer exposes a real dependency
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~s"""
      example
      """; defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: A tab-indented closer exposes a real dependency
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~S'''
      	example
      	'''; defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |

  Scenario: A closer indented with both spaces and tabs exposes a real dependency
    Given doctor-heredoc-sigil-close: mix.exs contains:
      ```
      @doc ~DOC"""
       	 example
       	 """; defp deps, do: [{:kogen_credo, "~> 0.1"}]
      ```
    When doctor-heredoc-sigil-close: I run kogen-doctor on the project
    Then doctor-heredoc-sigil-close: the successful checks in order are:
      | name  | command                            |
      | test  | mix test                           |
      | credo | mix credo --strict --format oneline |
