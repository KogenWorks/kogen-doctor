Feature: Doctor reviews source for four faults in parts
  This feature runs the built Doctor with a stand-in for the model program that records every request and answers from a list. No real model is called.
  The repositories have no .kogen/project.yaml, and kogen-canon is not on PATH.
  The scenarios follow the numbered acceptance items of the request. In item 7, the configured checks decide that the project's own checks pass, and the one-time proofs in intent.md show that README.md no longer names what was removed.

  Background:
    Given doctor-reviews-source-for-four-faults-in-parts: Doctor is built
    And doctor-reviews-source-for-four-faults-in-parts: a repository without .kogen/project.yaml and a PATH without kogen-canon

  Scenario: 1. Doctor reviews source with the four rules and needs neither project.yaml nor kogen-canon
    Given doctor-reviews-source-for-four-faults-in-parts: a private review role with model "claude-haiku-5-5"
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path          | bytes |
      | a.go          | 300   |
      | src/b.go      | 200   |
      | src/deep/c.go | 100   |
    And doctor-reviews-source-for-four-faults-in-parts: the model program answers in this order:
      | answer                                                   |
      | F1 a.go:3 wrong total; F3 src/b.go:9 and src/deep/c.go:4 |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on the whole repository
    Then doctor-reviews-source-for-four-faults-in-parts: the exit status is 0
    And doctor-reviews-source-for-four-faults-in-parts: these requests were made, each with these files whole and no other file:
      | files                         |
      | a.go, src/b.go, src/deep/c.go |
    And doctor-reviews-source-for-four-faults-in-parts: every request contains this text word for word:
      """
      F1. No wrong result: the code does something else than its name, its documentation or its callers expect. Name an input or an order of events and the wrong result it gives.
      F2. No hidden failure: a failure must not be answered as success, as an empty result or as a default that the caller cannot tell from a real one. Report it only where somebody would act wrongly on it.
      F3. No copied logic: the same function or block of at least 8 lines is not written in two places. Name both.
      F4. No test that cannot fail: a test must fail when the behaviour it names is broken.
      These four are the only rules. Report a violation only if you would send a repair for it today. Style, naming, missing options and theoretical cases are not violations.
      """
    And doctor-reviews-source-for-four-faults-in-parts: every request asks for the rule ID, file and line of each violation
    And doctor-reviews-source-for-four-faults-in-parts: the report names the model "claude-haiku-5-5"
    And doctor-reviews-source-for-four-faults-in-parts: the report has these sections:
      | heading | folders          | bytes | findings                                                 |
      | Part 1  | ., src, src/deep | 600   | F1 a.go:3 wrong total; F3 src/b.go:9 and src/deep/c.go:4 |
    And doctor-reviews-source-for-four-faults-in-parts: the last line of the report is "reviewed 1 of 1 parts"

  Scenario: 2. A file that would exceed the limit starts the next part
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path  | bytes  |
      | src/a | 200000 |
      | src/b | 150000 |
      | src/c | 100000 |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src"
    Then doctor-reviews-source-for-four-faults-in-parts: these requests were made, each with these files whole and no other file:
      | files        |
      | src/a        |
      | src/b, src/c |
    And doctor-reviews-source-for-four-faults-in-parts: the last line of the report is "reviewed 2 of 2 parts"
    And doctor-reviews-source-for-four-faults-in-parts: the exit status is 0

  Scenario: 3. A file above the limit is named and not sent
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path      | bytes  |
      | src/large | 400000 |
      | src/small | 100    |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src"
    Then doctor-reviews-source-for-four-faults-in-parts: these requests were made, each with these files whole and no other file:
      | files     |
      | src/small |
    And doctor-reviews-source-for-four-faults-in-parts: the report lists these files under "Not reviewed", each with its size and the limit of 300000 bytes:
      | path      | bytes  |
      | src/large | 400000 |
    And doctor-reviews-source-for-four-faults-in-parts: the last line of the report is "reviewed 1 of 1 parts"
    And doctor-reviews-source-for-four-faults-in-parts: the exit status is 0

  Scenario: A part holds exactly the limit and a file above the limit does not end it
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path  | bytes  |
      | src/a | 100000 |
      | src/b | 300001 |
      | src/c | 200000 |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src"
    Then doctor-reviews-source-for-four-faults-in-parts: these requests were made, each with these files whole and no other file:
      | files        |
      | src/a, src/c |
    And doctor-reviews-source-for-four-faults-in-parts: the report lists these files under "Not reviewed", each with its size and the limit of 300000 bytes:
      | path  | bytes  |
      | src/b | 300001 |

  Scenario: 4. A failed part is reported once and the other parts still run
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path      | bytes  |
      | src/a     | 200000 |
      | src/sub/b | 200000 |
      | src/z     | 200000 |
    And doctor-reviews-source-for-four-faults-in-parts: the model program answers in this order:
      | answer                   |
      | F1 src/a:1 first finding |
      | FAIL                     |
      | F2 src/z:7 last finding  |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src"
    Then doctor-reviews-source-for-four-faults-in-parts: the exit status is 1
    And doctor-reviews-source-for-four-faults-in-parts: these requests were made, each with these files whole and no other file:
      | files     |
      | src/a     |
      | src/sub/b |
      | src/z     |
    And doctor-reviews-source-for-four-faults-in-parts: the report has these sections:
      | heading | folders | bytes  | findings                 |
      | Part 1  | src     | 200000 | F1 src/a:1 first finding |
      | Part 2  | src/sub | 200000 | FAIL                     |
      | Part 3  | src     | 200000 | F2 src/z:7 last finding  |
    And doctor-reviews-source-for-four-faults-in-parts: the last line of the report is "reviewed 2 of 3 parts"

  Scenario: 5. A missing review role is reported once and nothing is sent
    Given doctor-reviews-source-for-four-faults-in-parts: a lineup without a review role
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path  | bytes  |
      | src/a | 200000 |
      | src/b | 200000 |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src"
    Then doctor-reviews-source-for-four-faults-in-parts: the exit status is 1
    And doctor-reviews-source-for-four-faults-in-parts: no request was made
    And doctor-reviews-source-for-four-faults-in-parts: the output contains "missing review role" exactly once

  Scenario: 6. Private, ignored, feature and unselected files are in no request
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    And doctor-reviews-source-for-four-faults-in-parts: Git ignores "*.secret"
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path                     | bytes |
      | .kogen/local/private.txt | 100   |
      | other/outside.go         | 100   |
      | src/chosen.go            | 100   |
      | src/key.secret           | 100   |
      | src/notes.md             | 100   |
      | src/work.feature         | 100   |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src .kogen/local"
    Then doctor-reviews-source-for-four-faults-in-parts: these requests were made, each with these files whole and no other file:
      | files         |
      | src/chosen.go |
    And doctor-reviews-source-for-four-faults-in-parts: the exit status is 0

  Scenario: Without selected source there is no request
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    And doctor-reviews-source-for-four-faults-in-parts: these source files:
      | path          | bytes |
      | docs/notes.md | 100   |
      | src/a.go      | 100   |
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "docs"
    Then doctor-reviews-source-for-four-faults-in-parts: no request was made
    And doctor-reviews-source-for-four-faults-in-parts: the last line of the report is "reviewed 0 of 0 parts"
    And doctor-reviews-source-for-four-faults-in-parts: the exit status is 0

  Scenario: The number of requests does not grow with the number of small files
    Given doctor-reviews-source-for-four-faults-in-parts: a review role
    When doctor-reviews-source-for-four-faults-in-parts: I run Doctor on "src" with 10 and then with 100 source files of 100 bytes
    Then doctor-reviews-source-for-four-faults-in-parts: each of the two runs made 1 request with every file whole

  Scenario: 7. README.md gives the meaning of the three statuses
    When doctor-reviews-source-for-four-faults-in-parts: I read README.md of this repository
    Then doctor-reviews-source-for-four-faults-in-parts: README.md has a line for each status with its meaning:
      | status | words                             |
      | 0      | every part, reviewed              |
      | 1      | part, role, listed, read, written |
      | 2      | wrong arguments                   |
