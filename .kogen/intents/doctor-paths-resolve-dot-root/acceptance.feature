Feature: Resolve a dot root before naming the repository

  This feature checks that doctor reports the same Go module path findings whether the repository is given as dot or as an absolute path.

  Scenario: Dot root in a component directory reports the same finding as the absolute path
    Given doctor-paths-resolve-dot-root: the doctor binary is built
    And doctor-paths-resolve-dot-root: a repository directory named "kogen-doctor" whose go.mod declares "example.com/thing"
    When doctor-paths-resolve-dot-root: I run doctor on "." inside the directory and on its absolute path
    Then doctor-paths-resolve-dot-root: both module sections list exactly "go.mod: example.com/thing"

  Scenario: Dot root in a component directory with its module path is clean
    Given doctor-paths-resolve-dot-root: the doctor binary is built
    And doctor-paths-resolve-dot-root: a repository directory named "kogen-doctor" whose go.mod declares "github.com/KogenWorks/kogen-doctor"
    When doctor-paths-resolve-dot-root: I run doctor on "." inside the directory and on its absolute path
    Then doctor-paths-resolve-dot-root: both module sections list exactly "none"

  Scenario: Dot root in a non-component directory is clean
    Given doctor-paths-resolve-dot-root: the doctor binary is built
    And doctor-paths-resolve-dot-root: a repository directory named "my-app" whose go.mod declares "example.com/my-app"
    When doctor-paths-resolve-dot-root: I run doctor on "." inside the directory and on its absolute path
    Then doctor-paths-resolve-dot-root: neither report has a Go module paths section

  Scenario: Configured checks pass
    When doctor-paths-resolve-dot-root: I run the configured checks
    Then doctor-paths-resolve-dot-root: all configured checks pass
