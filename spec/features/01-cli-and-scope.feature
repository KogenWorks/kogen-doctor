Feature: CLI arguments, scoping, exclusions, and partitioning
  kogen-doctor validates CLI arguments, selects scoped text source files, excludes private and ignored files, and packs parts up to 300,000 bytes.

  @CLI-1
  Scenario Outline: Invalid CLI arguments exit 2 with usage and write nothing
    When I run doctor with raw args "<args>"
    Then exit code is 2
    And stdout is empty
    And stderr equals "usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]"

    Examples:
      | args                                |
      |                                     |
      | --unknown                           |
      | REPO --out                          |
      | REPO --out=                         |
      | REPO --out OUT --out OUT            |
      | REPO --out=OUT --out=OUT            |
      | REPO a.go --unknown --out OUT       |

  @CLI-1
  Scenario: Missing path or path outside repo exits 2 and creates no output file
    Given a fixture repo with antigravity review role "gemini-3.1-pro" effort "low"
    And repo file "src/a.go" with text "package src"
    And an existing outside file "outside.go" next to the repo
    When I run doctor on the repo with args "--out OUT src/missing.go"
    Then exit code is 2
    And stdout is empty
    And stderr has 1 line containing "src/missing.go"
    And the output file does not exist
    And 0 model requests were made
    When I run doctor on the repo with args "--out OUT ../outside.go"
    Then exit code is 2
    And stdout is empty
    And stderr has 1 line containing "../outside.go"
    And the output file does not exist
    And 0 model requests were made

  @CLI-1 @CLI-2
  Scenario Outline: The --out option works in separated or equals form in any position
    Given a fixture repo with antigravity review role "gemini-3.1-pro" effort "low"
    And repo file "a.go" with text "package a"
    And repo file "b.go" with text "package b"
    And antigravity answers in order:
      | violations |
      | []         |
    When I run doctor on the repo with args "<args>"
    Then exit code is 0
    And stdout is empty
    And the output file ends with "reviewed 1 of 1 parts"
    And 1 model request was made
    And request 1 contains files "a.go" and no other files

    Examples:
      | args             |
      | --out OUT a.go   |
      | --out=OUT a.go   |
      | a.go --out OUT   |
      | a.go --out=OUT   |

  @CLI-2
  Scenario: Unwritable --out path exits 1 without empty success
    Given a fixture repo with antigravity review role "gemini-3.1-pro" effort "low"
    When I run doctor on the repo with unwritable output path
    Then exit code is 1
    And stderr has 1 line containing "report.md"

  @CLI-3
  Scenario: Folder and file paths scope review recursively without sibling bleed and match symlinked root
    Given a fixture repo with antigravity review role "gemini-3.1-pro" effort "low"
    And repo file "main.go" with text "package main // root"
    And repo file "pkg/a.go" with text "package pkg // a"
    And repo file "pkg/deep/b.go" with text "package deep // b"
    And repo file "pkg-extra/d.go" with text "package extra // d"
    And antigravity answers in order:
      | violations |
      | []         |
    When I run doctor through a symlink to the repo with args "pkg"
    Then exit code is 0
    And request 1 contains files "pkg/a.go, pkg/deep/b.go" and no other files

  @CLI-4
  Scenario: Markdown, feature, binary, .kogen/local, and gitignored files stay out of requests
    Given a git fixture repo with antigravity review role "gemini-3.1-pro" effort "low"
    And repo file ".gitignore" with text "*.secret"
    And repo file "nested/.gitignore" with text "hidden.go"
    And repo file "src/ok.go" with text "package src // OK-MARKER"
    And repo file "src/readme.md" with text "MD-MARKER"
    And repo file "src/spec.feature" with text "FEATURE-MARKER"
    And repo file "src/key.secret" with text "SECRET-MARKER"
    And repo file "nested/hidden.go" with text "HIDDEN-MARKER"
    And repo file ".kogen/local/private.txt" with text "LOCAL-MARKER"
    And binary repo file "src/blob.bin"
    And antigravity answers in order:
      | violations |
      | []         |
    When I run doctor on the repo with args "src nested .kogen/local"
    Then exit code is 0
    And request 1 contains files "nested/.gitignore, src/ok.go" and no other files
    And no request contains any of "MD-MARKER, FEATURE-MARKER, SECRET-MARKER, HIDDEN-MARKER, LOCAL-MARKER"

  @CLI-4
  Scenario: Non-git checkout still excludes .kogen/local, Markdown, and feature files
    Given a fixture repo with local-only antigravity review role "gemini-3.1-pro" effort "low"
    And repo file "src/ok.go" with text "package src // OK-MARKER"
    And repo file "src/readme.md" with text "MD-MARKER"
    And repo file "src/spec.feature" with text "FEATURE-MARKER"
    And repo file ".kogen/local/private.txt" with text "LOCAL-MARKER"
    And antigravity answers in order:
      | violations |
      | []         |
    When I run doctor on the repo with args "src .kogen/local"
    Then exit code is 0
    And request 1 contains files "src/ok.go" and no other files
    And no request contains any of "MD-MARKER, FEATURE-MARKER, LOCAL-MARKER"

  @CLI-5
  Scenario: Files pack up to 300000 bytes per part and oversized files go to Not reviewed without ending a part
    Given a fixture repo with claude-code review role "claude-haiku-5-5" effort "low"
    And repo file "src/a.go" with 100000 bytes
    And repo file "src/big.go" with 300001 bytes
    And repo file "src/b.go" with 200000 bytes
    And repo file "src/c.go" with 150000 bytes
    And claude-code answers in order:
      | structured_output |
      | {"violations":[]} |
      | {"violations":[]} |
    When I run doctor on the repo with args "src"
    Then exit code is 0
    And 2 model requests were made
    And request 1 contains files "src/a.go, src/b.go" and no other files
    And request 2 contains files "src/c.go" and no other files
    And report contains "## Not reviewed"
    And report contains "- src/big.go: 300001 bytes, above the limit of 300000 bytes"
    And report ends with "reviewed 2 of 2 parts"

  @CLI-5
  Scenario: Empty source selection makes zero requests and exits 0
    Given a fixture repo with antigravity review role "gemini-3.1-pro" effort "low"
    And repo file "docs/notes.md" with text "just docs"
    When I run doctor on the repo with args "docs"
    Then exit code is 0
    And 0 model requests were made
    And report ends with "reviewed 0 of 0 parts"
