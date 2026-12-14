Feature: Flag old component paths on go.mod module lines with attached comments

  This feature runs kogen-doctor on fixture repositories whose go.mod module line has a // comment attached directly to the module path.

  Scenario: A quoted old module path with an attached comment is flagged
    Given doctor-paths-gomod-module-inline-comment: the doctor binary is built
    And doctor-paths-gomod-module-inline-comment: a repository named "quotedold"
    And doctor-paths-gomod-module-inline-comment: the repository file "go.mod" contains:
      """
      module "github.com/KogenAI/kogen-canon"//old
      """
    When doctor-paths-gomod-module-inline-comment: I run doctor on each repository
    Then doctor-paths-gomod-module-inline-comment: the Go module paths report for "quotedold" lists exactly "go.mod: github.com/KogenAI/kogen-canon"
    And doctor-paths-gomod-module-inline-comment: the run for "quotedold" exits nonzero

  Scenario: An unquoted old module path with an attached comment is flagged
    Given doctor-paths-gomod-module-inline-comment: the doctor binary is built
    And doctor-paths-gomod-module-inline-comment: a repository named "unquotedold"
    And doctor-paths-gomod-module-inline-comment: the repository file "go.mod" contains:
      """
      module github.com/KogenAI/kogen-canon//old
      """
    When doctor-paths-gomod-module-inline-comment: I run doctor on each repository
    Then doctor-paths-gomod-module-inline-comment: the Go module paths report for "unquotedold" lists exactly "go.mod: github.com/KogenAI/kogen-canon"
    And doctor-paths-gomod-module-inline-comment: the run for "unquotedold" exits nonzero

  Scenario: Current module paths with attached comments are clean
    Given doctor-paths-gomod-module-inline-comment: the doctor binary is built
    And doctor-paths-gomod-module-inline-comment: a repository named "currentunquoted"
    And doctor-paths-gomod-module-inline-comment: the repository file "go.mod" contains:
      """
      module github.com/KogenWorks/kogen-canon//note
      """
    And doctor-paths-gomod-module-inline-comment: a repository named "currentquoted"
    And doctor-paths-gomod-module-inline-comment: the repository file "go.mod" contains:
      """
      module "github.com/KogenWorks/kogen-canon"//note
      """
    And doctor-paths-gomod-module-inline-comment: a repository named "kogen-doctor"
    And doctor-paths-gomod-module-inline-comment: the repository file "go.mod" contains:
      """
      module "github.com/KogenWorks/kogen-doctor"//note
      """
    When doctor-paths-gomod-module-inline-comment: I run doctor on each repository
    Then doctor-paths-gomod-module-inline-comment: the Go module paths report for "currentunquoted" lists exactly "none"
    And doctor-paths-gomod-module-inline-comment: the Go module paths report for "currentquoted" lists exactly "none"
    And doctor-paths-gomod-module-inline-comment: the Go module paths report for "kogen-doctor" lists exactly "none"
    And doctor-paths-gomod-module-inline-comment: the run for "currentunquoted" exits zero
    And doctor-paths-gomod-module-inline-comment: the run for "currentquoted" exits zero
    And doctor-paths-gomod-module-inline-comment: the run for "kogen-doctor" exits zero
