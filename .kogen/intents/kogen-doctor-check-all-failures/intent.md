# Report every failing check in one run

Slug: kogen-doctor-check-all-failures
Model: not applicable — the runner is a one-shot batch of commands with no state that persists or interacts between runs
Acceptance:
- .kogen/intents/kogen-doctor-check-all-failures/acceptance.feature
- features/steps/kogen-doctor-check-all-failures__runner.js

`make check` runs its commands in one recipe, so it stops at the first failing command and hides later failures. After this change `make check` runs every command it runs today, in the same order, and keeps going after a command fails. The runner is a script in this repository under `scripts/` that the Makefile calls; no new dependency is added. The Makefile's inline recipe lines are replaced by that one call, and the four commands move into a command list file read by the script.

Runner interface: `sh scripts/check.sh <commands-file>`. The commands file holds one shell command per line; each line is run with `sh -c` in the current working directory. Standard output and standard error of the runner are both terminal output; the output of a failed command is printed in full above the summary, under a line `== FAIL <command>`. After the last command the runner prints a summary block: the line `check summary:` followed by one line per command in list order, `PASS <command>` or `FAIL <command>`. The runner exits non-zero when any command failed and zero when all passed. `make check` runs `sh scripts/check.sh scripts/check-commands.txt`, where the list file holds, in this order: `test -z "$(gofmt -l .)"`, `go build ./...`, `go vet ./...`, `GOFLAGS=-trimpath go test ./...`.

## Decisions
- The command list lives in `scripts/check-commands.txt`, one command per line, and the runner takes the list file path as its only argument, so acceptance can run the same runner on a temporary list. (evidence: Makefile; .kogen/project.yaml) (assumption: The request does not name the list format or the runner's arguments; a file path argument is chosen so a temporary copy of the list can be used.) (source: request)
- The runner is a POSIX `sh` script, `scripts/check.sh`, using only standard tools. (decision: D2, round 1) (evidence: Makefile) (source: request)
- The output of a passing command is not shown; only failed commands have their full output printed above the summary. (decision: D3, round 1) (assumption: The request only specifies output for failed commands.) (source: request)
- Every command keeps running after a failure: no command is skipped because an earlier one failed, and the exit status is non-zero when any command failed and zero when all passed. (decision: D4, round 1) (source: request)
- The command list lives in scripts/check-commands.txt (one command per line); scripts/check.sh takes the list file as its only argument so acceptance can run it on a temporary list. (decision: D1, round 1) (constraint: No new dependency; POSIX sh only) (constraint: Commands run via sh -c in the current directory) (evidence: Makefile; .kogen/project.yaml; features/steps/doctor-checks-report__cli.js) (assumption: List format and runner arguments are not named by the request; scratch run of a script prototype in /tmp worked and make check took about 2s on the unchanged tree, but acceptance on the final bytes is not yet observed.) (source: request)

## Source comparison
- Run every command in the same order and keep going after a failure: addressed by scenarios "Later commands still run" and "All pass" (order of the real list); source: request.
- Summary block `check summary:` with `PASS <command>`/`FAIL <command>` lines and `== FAIL <command>` output sections above it: addressed by scenarios "Two failures shown together" and "All pass"; source: request.
- Exit non-zero when any command failed, zero when all passed: addressed by scenarios "All pass" and "Two failures shown together"; source: request.
- Runner under `scripts/` called from the Makefile, no new dependency: addressed by the scenarios, which run `scripts/check.sh` and `make check`; source: request.
- Checks in `.kogen/project.yaml` stay unchanged: not modified by this Intent; they continue to apply.

## Tests
- make check passes all commands, lists each as PASS in order, exits zero: scenario "All pass" (scenario)
- Two failing commands are both shown with their output above one summary and the exit is non-zero: scenario "Two failures shown together" (scenario)
- Commands after a failed first command still run and are listed in the summary: scenario "Later commands still run" (scenario)

## Feasibility
- none
