const { Given, When, Then } = require('@cucumber/cucumber');
const { parseModulePath, assertModulePath } = require('./doctor-go-mod-compact-quoted-module__driver/observe.cjs');

Given('doctor-go-mod-compact-quoted-module: go.mod contains:', function (text) {
  this.mod = text + '\n';
});

Given('doctor-go-mod-compact-quoted-module: go.mod begins with a UTF-8 BOM followed by:', function (text) {
  this.mod = '\uFEFF' + text + '\n';
});

When('doctor-go-mod-compact-quoted-module: I parse the module path', function () {
  this.parsed = parseModulePath(this.mod);
});

Then('doctor-go-mod-compact-quoted-module: the module path is {string}', function (want) {
  assertModulePath(this.parsed, want);
});
