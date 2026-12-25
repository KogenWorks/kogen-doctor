Feature: Living specification checked by every build
  This feature verifies that kogen-doctor ships a living specification under spec/
  runnable offline via spec/check.sh and registered as the spec check in .kogen/project.yaml.

  Scenario: Living specification prose, features, and README exist and explain why no Quint model is used
    Given living-spec-checked-by-every-build: the repository checkout is ready
    When living-spec-checked-by-every-build: I inspect the living specification documentation and feature files
    Then living-spec-checked-by-every-build: the living specification README explains why no Quint model is used and how to run the check
    And living-spec-checked-by-every-build: the prose chapters and feature files cover requirements "CLI-1" through "CLI-5" and "REV-1" through "REV-5"

  Scenario: Living specification runner passes vet and all scenarios cleanly offline and leaves spec clean
    Given living-spec-checked-by-every-build: the repository checkout is ready
    When living-spec-checked-by-every-build: I run the living specification check script offline
    Then living-spec-checked-by-every-build: the living specification scripts are executable and Go spec files use the spec build tag
    And living-spec-checked-by-every-build: the living specification check script exits 0 with passing tests and leaves spec unchanged

  Scenario: Project configuration registers the spec check after go-test
    Given living-spec-checked-by-every-build: the repository checkout is ready
    When living-spec-checked-by-every-build: I inspect the project configuration file
    Then living-spec-checked-by-every-build: the project configuration registers the spec check directly after go-test without altering existing lines
