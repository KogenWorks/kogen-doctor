Feature: Review only the folders or files named after the repository
  This feature checks which files doctor's model review receives when paths follow the repository path.

  Background:
    Given doctor-review-takes-folders-or-files: the doctor is built

  Scenario: A folder limits the review to the files under it
    Given doctor-review-takes-folders-or-files: a repository with these files:
      | path             | text                                  |
      | main.go          | package main // root token            |
      | pkg/a.go         | package pkg // folder token a         |
      | pkg/deep/b.go    | package deep // folder token b        |
      | pkg-extra/d.go   | package extra // sibling token d      |
      | other/c.go       | package other // outside token c      |
    When doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths "pkg"
    Then doctor-review-takes-folders-or-files: the model received the contents of "pkg/a.go, pkg/deep/b.go" and of no other file

  Scenario: Named files limit the review to exactly those files
    Given doctor-review-takes-folders-or-files: a repository with these files:
      | path     | text                              |
      | a.go     | package a // named token a        |
      | sub/b.go | package b // unnamed token b      |
      | sub/c.go | package c // named token c        |
      | d.go     | package d // unnamed token d      |
    When doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths "a.go sub/c.go"
    Then doctor-review-takes-folders-or-files: the model received the contents of "a.go, sub/c.go" and of no other file

  Scenario: A folder limits the review of Gherkin features too
    Given doctor-review-takes-folders-or-files: a repository with these files:
      | path               | text                         |
      | docs/one.feature   | Feature: Token docs one      |
      | specs/two.feature  | Feature: Token specs two     |
      | src/code.go        | package src // code token    |
    When doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths "docs"
    Then doctor-review-takes-folders-or-files: the model received the contents of "docs/one.feature" and of no other file

  Scenario: Without paths every file is reviewed
    Given doctor-review-takes-folders-or-files: a repository with these files:
      | path             | text                          |
      | a.go             | package a // whole token a    |
      | pkg/b.go         | package b // whole token b    |
      | docs/x.feature   | Feature: Token whole x        |
    When doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths ""
    Then doctor-review-takes-folders-or-files: the model received the contents of "a.go, pkg/b.go, docs/x.feature" and of no other file

  Scenario: A path that does not exist stops doctor before any model call
    Given doctor-review-takes-folders-or-files: a repository with these files:
      | path     | text                      |
      | pkg/a.go | package pkg // token a    |
    When doctor-review-takes-folders-or-files: I run the doctor on the repository with the paths "pkg missing/nothing.go"
    Then doctor-review-takes-folders-or-files: doctor exited non-zero naming "missing/nothing.go"
    And doctor-review-takes-folders-or-files: no model request was made

  Scenario: A folder of many files is still reviewed with a bounded number of model requests
    Given doctor-review-takes-folders-or-files: repositories with 10 and 100 source files under "pkg"
    When doctor-review-takes-folders-or-files: I run the doctor on both repositories with the paths "pkg"
    Then doctor-review-takes-folders-or-files: each run sent every file under "pkg" using at most 2 model requests
