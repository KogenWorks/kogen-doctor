Feature: Repository checks for runs ignore rule and tracked intents

  This feature checks that kogen-doctor reports when .kogen/runs/ is not gitignored and when any .kogen/intents/ paths are tracked in Git, without deleting tracked files or changing prompts or model-calling logic.

  Scenario: Missing runs ignore rule is reported
    Given doctor-check-runs-and-intents: a Git repository with a Go file and no ignore rule for ".kogen/runs/"
    When doctor-check-runs-and-intents: I run kogen-doctor on the repository
    Then doctor-check-runs-and-intents: it exits 0 and reports ".kogen/runs/" without mentioning ".kogen/intents/"

  Scenario: Tracked intents file is reported without deletion
    Given doctor-check-runs-and-intents: a Git repository ignoring ".kogen/runs/" with tracked file ".kogen/intents/sample/intent.md"
    When doctor-check-runs-and-intents: I run kogen-doctor on the repository
    Then doctor-check-runs-and-intents: it exits 0 and reports ".kogen/intents/sample/intent.md" without mentioning ".kogen/runs/"
    And doctor-check-runs-and-intents: the tracked file ".kogen/intents/sample/intent.md" still exists on disk and in Git

  Scenario: Both missing runs ignore rule and tracked intents are reported
    Given doctor-check-runs-and-intents: a Git repository without ignoring ".kogen/runs/" and with tracked file ".kogen/intents/sample/intent.md"
    When doctor-check-runs-and-intents: I run kogen-doctor on the repository
    Then doctor-check-runs-and-intents: it exits 0 and reports both ".kogen/runs/" and ".kogen/intents/sample/intent.md"

  Scenario: Clean repository reports neither finding
    Given doctor-check-runs-and-intents: a Git repository ignoring ".kogen/runs/" with no tracked ".kogen/intents/" files
    When doctor-check-runs-and-intents: I run kogen-doctor on the repository
    Then doctor-check-runs-and-intents: it exits 0 and reports neither ".kogen/runs/" nor ".kogen/intents/"
