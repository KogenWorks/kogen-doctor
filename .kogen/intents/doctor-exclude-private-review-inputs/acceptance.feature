Feature: Model reviews never receive ignored local files or private settings
  This feature covers kogen-doctor's two model reviews, the Room principles review of feature files and the canon code review of source files.
  Ignored local files and the private settings under .kogen/local stay out of every request, however the review is scoped, while legitimate sources and feature text still reach it.

  Background:
    Given doctor-exclude-private-review-inputs: the doctor is built
    And doctor-exclude-private-review-inputs: a recording Claude Code and a Canon double that need no network and no credentials

  Scenario: A whole-repository review leaves out ignored local files and private settings
    Given doctor-exclude-private-review-inputs: a Git checkout with legitimate sources and features, ignored local files at the top and nested, and private settings, each carrying a synthetic marker
    When doctor-exclude-private-review-inputs: I run doctor with the paths ""
    Then doctor-exclude-private-review-inputs: "run 1" exited with code 0
    And doctor-exclude-private-review-inputs: "run 1" reviewed exactly these feature files once each: "x.feature, pkg/y.feature"
    And doctor-exclude-private-review-inputs: "run 1" reviewed exactly these source files once each: ".gitignore, .kogen/models.yaml, .kogen/project.yaml, a.go, pkg/b.go, pkg/inner/.gitignore, pkg/inner/legit.go"
    And doctor-exclude-private-review-inputs: "run 1" sent a request containing each of "LEGIT-SOURCE-MARKER, LEGIT-FEATURE-MARKER, INNER-LEGIT-MARKER, B-MARKER, Y-MARKER"
    And doctor-exclude-private-review-inputs: "run 1" sent no request containing any of "ENV-SECRET-MARKER, IGNORED-DIR-MARKER, IGNORED-FEATURE-MARKER, NESTED-IGNORED-MARKER, NESTED-IGNORED-FEATURE-MARKER, LOCAL-MODELS-MARKER, LOCAL-NESTED-MARKER"

  Scenario: Explicit paths never expose ignored local files or private settings
    Given doctor-exclude-private-review-inputs: a Git checkout with legitimate sources and features, ignored local files at the top and nested, and private settings, each carrying a synthetic marker
    When doctor-exclude-private-review-inputs: I run doctor with the paths ".env secrets pkg/inner/token.go pkg/inner/token.feature .kogen/local .kogen/local/models.yaml"
    And doctor-exclude-private-review-inputs: I run doctor with the absolute paths ".env secrets/key.go .kogen/local/deep/settings.yaml"
    And doctor-exclude-private-review-inputs: I run doctor with the paths "pkg secrets .env .kogen"
    And doctor-exclude-private-review-inputs: I run doctor with the absolute paths "pkg .env"
    Then doctor-exclude-private-review-inputs: "every run" exited with code 0
    And doctor-exclude-private-review-inputs: "run 1" reviewed exactly these source files once each: ""
    And doctor-exclude-private-review-inputs: "run 1" reviewed exactly these feature files once each: ""
    And doctor-exclude-private-review-inputs: "run 2" reviewed exactly these source files once each: ""
    And doctor-exclude-private-review-inputs: "run 3" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml, pkg/b.go, pkg/inner/.gitignore, pkg/inner/legit.go"
    And doctor-exclude-private-review-inputs: "run 3" reviewed exactly these feature files once each: "pkg/y.feature"
    And doctor-exclude-private-review-inputs: "run 4" reviewed exactly these source files once each: "pkg/b.go, pkg/inner/.gitignore, pkg/inner/legit.go"
    And doctor-exclude-private-review-inputs: "every run" sent no request containing any of "ENV-SECRET-MARKER, IGNORED-DIR-MARKER, IGNORED-FEATURE-MARKER, NESTED-IGNORED-MARKER, NESTED-IGNORED-FEATURE-MARKER, LOCAL-MODELS-MARKER, LOCAL-NESTED-MARKER"

  Scenario: A checkout without Git metadata keeps its sources and features and still leaves out private settings
    Given doctor-exclude-private-review-inputs: a checkout without Git metadata with legitimate sources and features and private settings carrying synthetic markers
    When doctor-exclude-private-review-inputs: I run doctor with the paths ""
    And doctor-exclude-private-review-inputs: I run doctor with the paths ".kogen"
    Then doctor-exclude-private-review-inputs: "every run" exited with code 0
    And doctor-exclude-private-review-inputs: "run 1" reviewed exactly these feature files once each: "x.feature, pkg/y.feature"
    And doctor-exclude-private-review-inputs: "run 1" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml, a.go, pkg/b.go"
    And doctor-exclude-private-review-inputs: "run 2" reviewed exactly these source files once each: ".kogen/models.yaml, .kogen/project.yaml"
    And doctor-exclude-private-review-inputs: "run 1" sent a request containing each of "LEGIT-SOURCE-MARKER, LEGIT-FEATURE-MARKER, B-MARKER, Y-MARKER"
    And doctor-exclude-private-review-inputs: "every run" sent no request containing any of "LOCAL-MODELS-MARKER, LOCAL-NESTED-MARKER"
