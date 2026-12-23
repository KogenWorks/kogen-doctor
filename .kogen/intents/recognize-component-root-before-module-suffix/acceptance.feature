Feature: Go module declarations are matched by whole component path segments
  This feature covers the Go module paths section of kogen-doctor's report for a go.mod module declaration.
  A declaration under the current component root is clean, a loose prefix or another component root is reported, and a stale root in a renamed checkout is reported once.

  Background:
    Given recognize-component-root-before-module-suffix: the doctor is built

  Scenario: A suffix after the current root is clean in a component checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "kogen-loop" whose go.mod declares module "github.com/KogenAI/kogen-loop/v2"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section is clean

  Scenario: A package path under the current root is clean in a component checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "kogen-loop" whose go.mod declares module "github.com/KogenAI/kogen-loop/pkg"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section is clean

  Scenario: A lookalike sibling of the current root is still reported in a component checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "kogen-loop" whose go.mod declares module "github.com/KogenAI/kogen-loopish/pkg"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section lists exactly "go.mod: github.com/KogenAI/kogen-loopish/pkg"

  Scenario: Another component root is still reported in a component checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "kogen-loop" whose go.mod declares module "github.com/KogenAI/kogen-build/pkg"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section lists exactly "go.mod: github.com/KogenAI/kogen-build/pkg"

  Scenario: A stale root with a version suffix is reported in a renamed checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "checkout" whose go.mod declares module "github.com/old/kogen-loop/v2"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section lists exactly "go.mod: github.com/old/kogen-loop/v2"

  Scenario: A stale suffix path is reported once
    Given recognize-component-root-before-module-suffix: a checkout folder named "checkout" whose go.mod declares module "github.com/old/kogen-loop/subpkg"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section lists exactly "go.mod: github.com/old/kogen-loop/subpkg"

  Scenario: The current root with a suffix is clean in a renamed checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "checkout" whose go.mod declares module "github.com/KogenAI/kogen-loop/v2"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the module section is clean

  Scenario: An unrelated lookalike is clean in a renamed checkout
    Given recognize-component-root-before-module-suffix: a checkout folder named "checkout" whose go.mod declares module "github.com/old/kogen-loopish/pkg"
    When recognize-component-root-before-module-suffix: I run doctor on the checkout
    Then recognize-component-root-before-module-suffix: the report has no module section
