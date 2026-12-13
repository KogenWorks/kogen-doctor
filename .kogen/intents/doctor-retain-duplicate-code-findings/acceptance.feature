Feature: Doctor keeps every genuine Canon check finding

  This feature covers the deterministic Canon check findings in the doctor report, replayed offline from the real kogen-canon output format.

  Background:
    Given doctor-retain-duplicate-code-findings: the doctor binary is built
    And doctor-retain-duplicate-code-findings: a repository with no review role

  Scenario: A duplicate finding ending in a line number is the only finding
    Given doctor-retain-duplicate-code-findings: kogen-canon check exits 1 and prints:
      """
      duplicate-code-block a.go:3 same block as b.go:3
      go-test-fixed-sleep: 0
      go-unconditional-skip: 0
      go-getenv: 0
      go-init: 0
      go-direct-provider-api: 0
      duplicate-code-block: 1
      """
    When doctor-retain-duplicate-code-findings: I run doctor on the repository
    Then doctor-retain-duplicate-code-findings: the Canon review lists exactly these findings:
      """
      duplicate-code-block a.go:3 same block as b.go:3
      """
    And doctor-retain-duplicate-code-findings: the report has no count summary lines
    And doctor-retain-duplicate-code-findings: the Canon review says no model judgment was made

  Scenario: A duplicate finding follows an ordinary finding in Canon's order
    Given doctor-retain-duplicate-code-findings: kogen-canon check exits 1 and prints:
      """
      go-test-fixed-sleep c_test.go:4 fixed sleep outside a condition-checking loop
      duplicate-code-block a.go:3 same block as b.go:3
      go-test-fixed-sleep: 1
      go-unconditional-skip: 0
      go-getenv: 0
      go-init: 0
      go-direct-provider-api: 0
      duplicate-code-block: 1
      """
    When doctor-retain-duplicate-code-findings: I run doctor on the repository
    Then doctor-retain-duplicate-code-findings: the Canon review lists exactly these findings:
      """
      go-test-fixed-sleep c_test.go:4 fixed sleep outside a condition-checking loop
      duplicate-code-block a.go:3 same block as b.go:3
      """
    And doctor-retain-duplicate-code-findings: the report has no count summary lines
    And doctor-retain-duplicate-code-findings: the Canon review says no model judgment was made

  Scenario: A duplicate finding precedes an ordinary finding in Canon's order
    Given doctor-retain-duplicate-code-findings: kogen-canon check exits 1 and prints:
      """
      duplicate-code-block a.go:3 same block as b.go:3
      go-test-fixed-sleep c_test.go:4 fixed sleep outside a condition-checking loop
      go-test-fixed-sleep: 1
      duplicate-code-block: 1
      """
    When doctor-retain-duplicate-code-findings: I run doctor on the repository
    Then doctor-retain-duplicate-code-findings: the Canon review lists exactly these findings:
      """
      duplicate-code-block a.go:3 same block as b.go:3
      go-test-fixed-sleep c_test.go:4 fixed sleep outside a condition-checking loop
      """
    And doctor-retain-duplicate-code-findings: the report has no count summary lines

  Scenario: Clean Canon output has no invented findings
    Given doctor-retain-duplicate-code-findings: kogen-canon check exits 0 and prints:
      """
      go-test-fixed-sleep: 0
      go-unconditional-skip: 0
      go-getenv: 0
      go-init: 0
      go-direct-provider-api: 0
      duplicate-code-block: 0
      """
    When doctor-retain-duplicate-code-findings: I run doctor on the repository
    Then doctor-retain-duplicate-code-findings: the Canon review lists no findings
    And doctor-retain-duplicate-code-findings: the report has no count summary lines
