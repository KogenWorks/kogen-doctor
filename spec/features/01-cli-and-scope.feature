Feature: CLI arguments, exit codes, scoping, exclusions, and part packing

  @CLI-1
  Scenario: Invalid arguments exit 2 with usage on stderr
    Given a valid repository with one Go file
    When I run kogen-doctor with invalid argument combinations
    Then every invalid invocation exits 2 with usage on stderr and empty stdout

  @CLI-1
  Scenario: Output flag works in separated and equals forms in any position
    Given a valid repository with two scoped Go files
    When I run kogen-doctor with --out in separated and equals forms in every position
    Then every invocation exits 0 with empty stdout and writes a complete report file

  @CLI-2
  Scenario: Missing path and escaping path exit 2 without writing output
    Given a valid repository with an outside sibling file
    When I run kogen-doctor with a missing path and with an escaping path and --out
    Then both invocations exit 2 with empty stdout and do not create the output file

  @CLI-2
  Scenario: Exit codes reflect clean review, findings, unwritable output, and invalid args
    Given a valid repository configured for antigravity review
    When I run kogen-doctor for clean, findings, unwritable output, and missing repo dir cases
    Then exit codes are 0 for clean, 0 for findings, 1 for unwritable output, and 2 for missing repo

  @CLI-3
  Scenario: Recursive folder and file scoping avoids sibling prefix bleed and matches through symlinked root
    Given a repository with pkg, pkg/sub, pkg2, and a symlinked repo root
    When I run kogen-doctor scoped to pkg via real path, via symlinked path, and to file pkg/a.go
    Then folder runs send exact pkg and pkg/sub files and file run sends only pkg/a.go without pkg2

  @CLI-4
  Scenario: Git repository excludes markdown, feature, binary, local, and ignored files
    Given a Git repository containing source, markdown, feature, binary, local, and ignored files
    When I run kogen-doctor on the Git repository
    Then it exits 0 and sends only the expected Git source files

  @CLI-4
  Scenario: Non-Git checkout excludes markdown, feature, binary, and local files
    Given a non-Git repository containing source, markdown, feature, binary, and local files
    When I run kogen-doctor on the non-Git repository
    Then it exits 0 and sends only the expected non-Git source files

  @CLI-5
  Scenario: Files pack up to 300000 bytes per part and oversized files appear in Not reviewed
    Given a repository with two 180000-byte files and one 300001-byte file
    When I run kogen-doctor on the packing repository
    Then it exits 0 with two parts, lists the oversized file under Not reviewed, and sends only the two fitting files

  @CLI-5
  Scenario: Empty selection makes zero requests and exits 0
    Given a repository containing only excluded files
    When I run kogen-doctor on the empty-selection repository
    Then it exits 0 with zero model calls and reports reviewed 0 of 0 parts
