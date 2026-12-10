Feature: make check reports every failing check in one run
  This feature makes the repository's check runner report every failing command in one run.

  Scenario: All pass
    When kogen-doctor-check-all-failures: I run make check in the repository
    Then kogen-doctor-check-all-failures: the exit code is zero
    And kogen-doctor-check-all-failures: the summary lists these commands in order:
      | result | command                         |
      | PASS   | test -z "$(gofmt -l .)"         |
      | PASS   | go build ./...                  |
      | PASS   | go vet ./...                    |
      | PASS   | GOFLAGS=-trimpath go test ./... |

  Scenario: Two failures shown together
    Given kogen-doctor-check-all-failures: a scratch directory with a command list:
      | command                                |
      | echo out-one; echo err-one >&2; exit 3 |
      | echo fine-two                          |
      | echo out-three; exit 5                 |
      | echo fine-four                         |
    When kogen-doctor-check-all-failures: I run the check runner script on the command list in the scratch directory
    Then kogen-doctor-check-all-failures: the exit code is not zero
    And kogen-doctor-check-all-failures: the summary lists these commands in order:
      | result | command                                |
      | FAIL   | echo out-one; echo err-one >&2; exit 3 |
      | PASS   | echo fine-two                          |
      | FAIL   | echo out-three; exit 5                 |
      | PASS   | echo fine-four                         |
    And kogen-doctor-check-all-failures: the output of each failed command appears under its FAIL line above the summary:
      | command                                | text      |
      | echo out-one; echo err-one >&2; exit 3 | out-one   |
      | echo out-one; echo err-one >&2; exit 3 | err-one   |
      | echo out-three; exit 5                 | out-three |

  Scenario: Later commands still run
    Given kogen-doctor-check-all-failures: a scratch directory with a command list:
      | command                  |
      | echo first-broke; exit 1 |
      | touch ran-2              |
      | touch ran-3; exit 2      |
      | touch ran-4              |
    When kogen-doctor-check-all-failures: I run the check runner script on the command list in the scratch directory
    Then kogen-doctor-check-all-failures: the summary lists these commands in order:
      | result | command                  |
      | FAIL   | echo first-broke; exit 1 |
      | PASS   | touch ran-2              |
      | FAIL   | touch ran-3; exit 2      |
      | PASS   | touch ran-4              |
    And kogen-doctor-check-all-failures: the scratch directory contains these files:
      | file  |
      | ran-2 |
      | ran-3 |
      | ran-4 |
