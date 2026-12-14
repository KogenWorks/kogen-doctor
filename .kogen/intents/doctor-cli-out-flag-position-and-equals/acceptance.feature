Feature: Write the doctor report with --out anywhere after the repository

  This feature covers kogen-doctor <repo-dir> --out <file> <path>... and
  kogen-doctor <repo-dir> --out=<file> with or without selected paths.
  The reported terminal-only parser in checks.go:97-110 rejects both
  run([]string{dir, "--out", outFile, "a.go"}) and
  run([]string{dir, "--out=" + outFile}) with the historical result
  rc=2 stderr="usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]\n"

  Background:
    Given doctor-cli-out-flag-position-and-equals: a built doctor and a repository with a passing check, a.go and an outside feature

  Scenario: Put the separated output option before the selected file
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "--out outFile a.go"
    Then doctor-cli-out-flag-position-and-equals: the report is written only to outFile and its Room principles review contains "Not run: no Gherkin feature files."

  Scenario: Use equals without selected files
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "--out=outFile"
    Then doctor-cli-out-flag-position-and-equals: the report is written only to outFile and its Room principles review contains "Review failed; no judgment was made:"

  Scenario: Use equals with a selected file
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "--out=outFile a.go"
    Then doctor-cli-out-flag-position-and-equals: the report is written only to outFile and its Room principles review contains "Not run: no Gherkin feature files."

  Scenario: Reject a missing separated value
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "--out"
    Then doctor-cli-out-flag-position-and-equals: doctor exits with code 2 and prints only this usage line to stderr:
      """
      usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]
      """

  Scenario: Reject an empty equals value
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "--out="
    Then doctor-cli-out-flag-position-and-equals: doctor exits with code 2 and prints only this usage line to stderr:
      """
      usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]
      """

  Scenario: Reject duplicate output options
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "--out=outFile a.go --out outFile"
    Then doctor-cli-out-flag-position-and-equals: doctor exits with code 2 and prints only this usage line to stderr:
      """
      usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]
      """

  Scenario Outline: Reject duplicate options in <form>
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "<arguments>"
    Then doctor-cli-out-flag-position-and-equals: doctor exits with code 2 and prints only this usage line to stderr:
      """
      usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]
      """
    Examples:
      | form                             | arguments                   |
      | separated form                   | --out outFile --out outFile |
      | equals form                      | --out=outFile --out=outFile |
      | the place of a separated value   | --out --out=outFile         |

  Scenario: Reject an unknown flag
    When doctor-cli-out-flag-position-and-equals: I run doctor on that repository with arguments "a.go --unknown --out outFile"
    Then doctor-cli-out-flag-position-and-equals: doctor exits with code 2 and prints only this usage line to stderr:
      """
      usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]
      """
