Feature: Doctor reports per-check CPU utilisation and flags low utilisation
  This feature covers CPU utilisation reporting for declared repository checks in
  kogen-doctor: each check with measurable CPU time prints a Utilisation line right
  after its Duration line, and checks that run at least 10 seconds under 25%
  utilisation also print the Waiting line without failing the run.

  Scenario: Short sleeping check shows utilisation without a waiting flag
    Given doctor-flags-low-cpu-utilisation: the kogen-doctor binary is built
    And doctor-flags-low-cpu-utilisation: a scratch repository whose project.yaml declares these checks:
      | name | run     |
      | nap  | sleep 1 |
    When doctor-flags-low-cpu-utilisation: I run kogen-doctor on the scratch repository
    Then doctor-flags-low-cpu-utilisation: the exit code is 0
    And doctor-flags-low-cpu-utilisation: the section for "nap" has a utilisation line right after the Duration line matching the host core count
    And doctor-flags-low-cpu-utilisation: the section for "nap" has no "Waiting:" line
    And doctor-flags-low-cpu-utilisation: the last line of the report is "passed 1 of 1"

  Scenario: Failing check with measurable CPU time also shows utilisation
    Given doctor-flags-low-cpu-utilisation: the kogen-doctor binary is built
    And doctor-flags-low-cpu-utilisation: a scratch repository whose project.yaml declares these checks:
      | name | run                      |
      | bad  | sleep 1; echo boom; exit 3 |
    When doctor-flags-low-cpu-utilisation: I run kogen-doctor on the scratch repository
    Then doctor-flags-low-cpu-utilisation: the exit code is 0
    And doctor-flags-low-cpu-utilisation: the section for "bad" shows exit code 3
    And doctor-flags-low-cpu-utilisation: the section for "bad" has a utilisation line right after the Duration line matching the host core count
    And doctor-flags-low-cpu-utilisation: the section for "bad" has the line "boom"
    And doctor-flags-low-cpu-utilisation: the section for "bad" has no "Waiting:" line
    And doctor-flags-low-cpu-utilisation: the last line of the report is "passed 0 of 1"

  Scenario: Long low-utilisation check prints the waiting line without failing the run
    Given doctor-flags-low-cpu-utilisation: the kogen-doctor binary is built
    And doctor-flags-low-cpu-utilisation: a scratch repository whose project.yaml declares these checks:
      | name | run      |
      | wait | sleep 10 |
    When doctor-flags-low-cpu-utilisation: I run kogen-doctor on the scratch repository
    Then doctor-flags-low-cpu-utilisation: the exit code is 0
    And doctor-flags-low-cpu-utilisation: the section for "wait" has a utilisation line right after the Duration line matching the host core count
    And doctor-flags-low-cpu-utilisation: the section for "wait" has the waiting line right after the utilisation line:
      """
      Waiting: low utilisation, so the command mostly waited instead of computing. Look for: a process-global resource that forces a serial chain; a small fixed pool of helpers or connections in front of many concurrent cases; a pool smaller than the concurrency limit; fixed sleeps or polled locks (measure wait against hold before replacing them).
      """
    And doctor-flags-low-cpu-utilisation: the last line of the report is "passed 1 of 1"

  Scenario: CPU-bound shell loop reports measurable utilisation
    Given doctor-flags-low-cpu-utilisation: the kogen-doctor binary is built
    And doctor-flags-low-cpu-utilisation: a scratch repository whose project.yaml declares these checks:
      | name | run                                              |
      | spin | i=0; while [ $i -lt 200000 ]; do i=$((i+1)); done |
    When doctor-flags-low-cpu-utilisation: I run kogen-doctor on the scratch repository
    Then doctor-flags-low-cpu-utilisation: the exit code is 0
    And doctor-flags-low-cpu-utilisation: the section for "spin" has a utilisation line right after the Duration line with positive reported CPU seconds matching the host core count
    And doctor-flags-low-cpu-utilisation: the section for "spin" has no "Waiting:" line
    And doctor-flags-low-cpu-utilisation: the last line of the report is "passed 1 of 1"
