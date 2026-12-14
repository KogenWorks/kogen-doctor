Feature: Read Go module paths after a leading UTF-8 BOM

  Scenario: A leading BOM does not hide a module directive
    Given doctor-go-mod-utf8-bom: a go.mod starting with the UTF-8 BOM followed by "module github.com/KogenWorks/kogen-canon" and a newline
    When doctor-go-mod-utf8-bom: I parse its module path
    Then doctor-go-mod-utf8-bom: the parsed module path is "github.com/KogenWorks/kogen-canon"

  Scenario: An old module path is reported with and without a BOM
    Given doctor-go-mod-utf8-bom: two kogen-doctor checkouts with go.mod text "module github.com/KogenAI/kogen-old", one with a leading UTF-8 BOM and one without
    When doctor-go-mod-utf8-bom: I run standalone doctor on both checkouts
    Then doctor-go-mod-utf8-bom: both Go module paths sections contain exactly "- go.mod: github.com/KogenAI/kogen-old"

  Scenario: An old dependency path is reported with and without a BOM
    Given doctor-go-mod-utf8-bom: two kogen-doctor checkouts with go.mod text "require github.com/KogenAI/kogen-canon v0.1.0", one with a leading UTF-8 BOM and one without
    When doctor-go-mod-utf8-bom: I run standalone doctor on both checkouts
    Then doctor-go-mod-utf8-bom: both Go module paths sections contain exactly "- go.mod: github.com/KogenAI/kogen-canon"
