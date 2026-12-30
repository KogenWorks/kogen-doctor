"use strict";

const assert = require("assert");
const { execFileSync, spawnSync } = require("child_process");
const fs = require("fs");
const os = require("os");
const path = require("path");
const { Given, When, Then, After, AfterAll } = require("@cucumber/cucumber");

let builtDir = null;
let builtBin = null;

function gitDir() {
  return path.dirname(execFileSync("which", ["git"], { encoding: "utf8" }).trim());
}

function writeFile(base, rel, content) {
  const full = path.join(base, rel);
  fs.mkdirSync(path.dirname(full), { recursive: true });
  fs.writeFileSync(full, content, "utf8");
  return full;
}

function runGit(dir, home, args) {
  return execFileSync("git", args, {
    cwd: dir,
    encoding: "utf8",
    env: {
      HOME: home,
      PATH: `${gitDir()}:/usr/bin:/bin`,
      GIT_CONFIG_NOSYSTEM: "1",
      GIT_AUTHOR_NAME: "Spec",
      GIT_AUTHOR_EMAIL: "spec@example.com",
      GIT_COMMITTER_NAME: "Spec",
      GIT_COMMITTER_EMAIL: "spec@example.com",
    },
  });
}

function ensureBuiltBinary() {
  if (builtBin && fs.existsSync(builtBin)) {
    return builtBin;
  }
  builtDir = fs.mkdtempSync(path.join(os.tmpdir(), "doctor-runs-intents-bin-"));
  builtBin = path.join(builtDir, "kogen-doctor");
  execFileSync("go", ["build", "-trimpath", "-buildvcs=false", "-o", builtBin, "."], {
    cwd: process.cwd(),
    stdio: "pipe",
  });
  return builtBin;
}

function setupRepo(world, gitignoreContent, trackedRel) {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "doctor-runs-intents-"));
  const repo = path.join(tmpDir, "repo");
  const home = path.join(tmpDir, "home");
  const binDir = path.join(tmpDir, "bin");
  fs.mkdirSync(repo, { recursive: true });
  fs.mkdirSync(home, { recursive: true });
  fs.mkdirSync(binDir, { recursive: true });

  const stubClaude = path.join(binDir, "claude");
  fs.writeFileSync(stubClaude, "#!/bin/sh\nexit 1\n", { mode: 0o755 });
  const stubAgy = path.join(binDir, "agy");
  fs.writeFileSync(
    stubAgy,
    [
      "#!/bin/sh",
      'if [ "${1:-}" = "login" ]; then',
      "  exit 0",
      "fi",
      "cat >/dev/null",
      "printf '%s\\n' '{\"event\":\"result\",\"result\":{\"status\":\"SUCCESS\",\"structured_output\":{\"violations\":[]}}}'",
      "",
    ].join("\n"),
    { mode: 0o755 }
  );

  writeFile(repo, "a.go", "package a\n");
  writeFile(repo, ".gitignore", gitignoreContent);
  runGit(repo, home, ["init", "-q", "--template="]);
  runGit(repo, home, ["add", "a.go", ".gitignore"]);
  if (trackedRel) {
    writeFile(repo, trackedRel, "# sample intent\n");
    runGit(repo, home, ["add", "-f", trackedRel]);
  }
  runGit(repo, home, ["commit", "-q", "-m", "fixture"]);

  world.doctorRunsTmpDir = tmpDir;
  world.doctorRunsRepo = repo;
  world.doctorRunsHome = home;
  world.doctorRunsBinDir = binDir;
}

After(function () {
  if (this.doctorRunsTmpDir) {
    fs.rmSync(this.doctorRunsTmpDir, { recursive: true, force: true });
    this.doctorRunsTmpDir = null;
  }
});

AfterAll(function () {
  if (builtDir) {
    fs.rmSync(builtDir, { recursive: true, force: true });
    builtDir = null;
    builtBin = null;
  }
});

Given(
  "doctor-check-runs-and-intents: a Git repository with a Go file and no ignore rule for {string}",
  function (_ignoredPattern) {
    setupRepo(this, "*.log\n", null);
  }
);

Given(
  "doctor-check-runs-and-intents: a Git repository ignoring {string} with tracked file {string}",
  function (ignorePattern, trackedRel) {
    setupRepo(this, `${ignorePattern}\n`, trackedRel);
  }
);

Given(
  "doctor-check-runs-and-intents: a Git repository without ignoring {string} and with tracked file {string}",
  function (_ignoredPattern, trackedRel) {
    setupRepo(this, "*.log\n", trackedRel);
  }
);

Given(
  "doctor-check-runs-and-intents: a Git repository ignoring {string} with no tracked {string} files",
  function (ignorePattern, _intentsPrefix) {
    setupRepo(this, `${ignorePattern}\n`, null);
  }
);

When(
  "doctor-check-runs-and-intents: I run kogen-doctor on the repository",
  function () {
    const bin = ensureBuiltBinary();
    const res = spawnSync(bin, [this.doctorRunsRepo], {
      encoding: "utf8",
      env: {
        HOME: this.doctorRunsHome,
        TMPDIR: this.doctorRunsTmpDir,
        PATH: `${this.doctorRunsBinDir}:${gitDir()}:/usr/bin:/bin`,
      },
    });
    assert.ifError(res.error);
    this.doctorRunsResult = res;
  }
);

Then(
  "doctor-check-runs-and-intents: it exits {int} and reports {string} without mentioning {string}",
  function (expectedExit, expected, forbidden) {
    const res = this.doctorRunsResult;
    assert.strictEqual(
      res.status,
      expectedExit,
      `got exit ${res.status}, want ${expectedExit} (stdout=${JSON.stringify(res.stdout)}, stderr=${JSON.stringify(res.stderr)})`
    );
    assert.strictEqual(
      res.stdout.includes(expected),
      true,
      `expected report to contain ${JSON.stringify(expected)}, got:\n${res.stdout}`
    );
    assert.strictEqual(
      res.stdout.includes(forbidden),
      false,
      `expected report not to contain ${JSON.stringify(forbidden)}, got:\n${res.stdout}`
    );
  }
);

Then(
  "doctor-check-runs-and-intents: it exits {int} and reports both {string} and {string}",
  function (expectedExit, first, second) {
    const res = this.doctorRunsResult;
    assert.strictEqual(
      res.status,
      expectedExit,
      `got exit ${res.status}, want ${expectedExit} (stdout=${JSON.stringify(res.stdout)}, stderr=${JSON.stringify(res.stderr)})`
    );
    assert.strictEqual(
      res.stdout.includes(first),
      true,
      `expected report to contain ${JSON.stringify(first)}, got:\n${res.stdout}`
    );
    assert.strictEqual(
      res.stdout.includes(second),
      true,
      `expected report to contain ${JSON.stringify(second)}, got:\n${res.stdout}`
    );
  }
);

Then(
  "doctor-check-runs-and-intents: it exits {int} and reports neither {string} nor {string}",
  function (expectedExit, first, second) {
    const res = this.doctorRunsResult;
    assert.strictEqual(
      res.status,
      expectedExit,
      `got exit ${res.status}, want ${expectedExit} (stdout=${JSON.stringify(res.stdout)}, stderr=${JSON.stringify(res.stderr)})`
    );
    assert.strictEqual(
      res.stdout.includes(first),
      false,
      `expected report not to contain ${JSON.stringify(first)}, got:\n${res.stdout}`
    );
    assert.strictEqual(
      res.stdout.includes(second),
      false,
      `expected report not to contain ${JSON.stringify(second)}, got:\n${res.stdout}`
    );
  }
);

Then(
  "doctor-check-runs-and-intents: the tracked file {string} still exists on disk and in Git",
  function (relPath) {
    const fullPath = path.join(this.doctorRunsRepo, relPath);
    assert.strictEqual(
      fs.existsSync(fullPath),
      true,
      `expected tracked file ${relPath} to still exist on disk`
    );
    const tracked = runGit(this.doctorRunsRepo, this.doctorRunsHome, [
      "ls-files",
      "--",
      relPath,
    ]).trim();
    assert.strictEqual(
      tracked,
      relPath,
      `expected ${relPath} to remain tracked in Git, got ${JSON.stringify(tracked)}`
    );
  }
);
