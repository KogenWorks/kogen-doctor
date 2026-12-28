# Doctor runs without lineup

Slug: doctor-runs-without-lineup
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### doctor-runs-without-lineup

### Problem

Without a Kogen lineup with a review role, `kogen-doctor` exits `1` with `missing review role`, even with Claude Code or Antigravity signed in. Its Claude route also uses the runtime and login that Kogen keeps.

### Need

Doctor picks its model itself, the same way in every repository. It reads no Kogen file, in the repository or the home folder: no lineup, login or runtime. No setting or switch changes the choice. Add no comment lines.

Choice, once per run, with no model call:

1. `claude` on `PATH`, when `claude auth status --json` exits `0` and answers `loggedIn` true, `apiProvider` `firstParty` and `authMethod` `claude.ai` or `oauth_token`.
2. Else `agy` on `PATH`, when `agy login --status` exits `0`.
3. Else report `Review failed; no judgment was made: no signed-in model found: sign in to Claude Code (claude) or Antigravity (agy)`, nothing is sent and the exit status is `1`.

A failed review is not retried on the other program. Doctor starts both itself, once per part, in a new empty temporary folder. An interrupt ends the started process group and otherwise behaves as today.

Claude Code: for both calls, remove only these from the environment, so that no API key, cloud account or parent session is used: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_BASE_URL`, `ANTHROPIC_PROFILE`, `ANTHROPIC_MODEL`, `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_EFFORT_LEVEL`, `CLAUDECODE`, `CLAUDE_CODE_SESSION_ID`, `CLAUDE_CODE_CHILD_SESSION`, `CLAUDE_CODE_ENTRYPOINT`. The review call is `claude -p` with the rules and files on standard input and these arguments: `--model` `sonnet`, `--effort` `high`, `--output-format` `json`, `--json-schema` with the violations schema, `--tools` with an empty value, `--strict-mcp-config`, `--mcp-config` with no server, `--setting-sources` with an empty value, `--no-session-persistence`, `--disable-slash-commands`, `--system-prompt` with the review instructions. Read `structured_output` of the result; `is_error` true fails the part.

Antigravity: the environment is unchanged. The arguments are `--model` `gemini-4-neon`, `--effort` `high`, `--mode` `plan`, `--input-format` `stream-json`, `--output-format` `stream-json`, `-p=` and `--json-schema` with the same schema. Standard input is one line, a JSON object with `event` `user` and a `message` holding `role` `user` and `content`. The content is the sentence below, then instructions, rules and files. Read `structured_output` of the `result` event with `status` `SUCCESS`. Never pass `--dangerously-skip-permissions`.

-----BEGIN ANTIGRAVITY SENTENCE-----
Do not use tools and do not wait for plan approval. Answer with the structured output.
-----END ANTIGRAVITY SENTENCE-----

One call per part. An answer that is not the violations object, checked as strictly as today, fails that part; Doctor no longer sends it back for correction.

The report header has `Model:`, an empty line, then `Harness:` with `claude-code` or `antigravity`. For Claude Code the model is every key of `modelUsage` over all parts, sorted and joined with a comma and a space; otherwise, and for Antigravity, the `--model` name. With no harness both are empty.

Leave the whole `.kogen` folder out of the review.

`go.mod` and `go.sum` drop kogen-executor, kogen-coordinator and the YAML library. Remove the hook subcommand in `main.go` and the code, tests and stubs for lineups, adapters, ChatGPT, SuperGrok and the correction round. Update the unit tests, the living spec under `spec/`, its check script (it reads the Claude Code version from kogen-executor) and `README.md`. It shows the install `go install github.com/KogenWorks/kogen-doctor@latest`, the run `kogen-doctor .`, the sign-in needed and that the source goes to that provider.

Unchanged: command line, rules F1 to F4, part size, other exclusions, failure isolation, exit statuses. Earlier Intents are history; unit tests and living spec stay green.

### Acceptance

Both run from the repository root, fail on main and pass after.

- Kogen's libraries are gone:

```sh
test -z "$(go list -deps . | grep -E 'kogen-executor|kogen-coordinator|yaml')"
```

- With fake programs, Claude Code is chosen, then Antigravity, then nothing; a lineup in the repository changes nothing:

```sh
d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && go build -o "$d/doc" . && mkdir -p "$d/b" "$d/h" "$d/r" && echo 'package a' >"$d/r/a.go" && k=.kogen && mkdir "$d/r/$k" && echo 'models: {review: {executor: lineup-marker}}' >"$d/r/$k/models.yaml" && cat <<'EOF' >"$d/b/claude" &&
#!/bin/sh
[ -z "${ANTHROPIC_API_KEY:-}" ] || exit 9
[ "$1" = auth ] && { [ "${C:-1}" = 1 ] && echo '{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty"}' && exit 0; echo '{"loggedIn":false}'; exit 1; }
[ ! -e a.go ] || exit 8
touch "$F"; case "$(cat)" in *lineup-marker*) exit 7;; esac
echo '{"type":"result","is_error":false,"modelUsage":{"fake-sonnet":{}},"structured_output":{"violations":["F1: a.go:1 wrong"]}}'
EOF
cat <<'EOF' >"$d/b/agy" &&
#!/bin/sh
[ "$1" = login ] && { [ "${A:-1}" = 1 ]; exit; }
case "$*" in *dangerously*) exit 6;; *'--mode plan'*) ;; *) exit 5;; esac
[ ! -e a.go ] || exit 8
touch "$F"; cat >/dev/null
echo '{"event":"result","result":{"status":"SUCCESS","structured_output":{"violations":[]}}}'
EOF
chmod +x "$d/b/claude" "$d/b/agy" && r() { env -i HOME="$d/h" TMPDIR="$d" F="$d/f" PATH="$d/b:/usr/bin:/bin" "$@"; } && r ANTHROPIC_API_KEY=k "$d/doc" "$d/r" >"$d/1" && grep -qx 'Model: fake-sonnet' "$d/1" && grep -qx 'Harness: claude-code' "$d/1" && grep -q 'F1: a.go:1 wrong' "$d/1" && r C=0 "$d/doc" "$d/r" >"$d/2" && grep -qx 'Model: gemini-4-neon' "$d/2" && grep -qx 'Harness: antigravity' "$d/2" && rm -f "$d/f" && { r C=0 A=0 "$d/doc" "$d/r" >"$d/3"; [ $? -eq 1 ]; } && [ ! -e "$d/f" ] && grep -qF 'no signed-in model found' "$d/3"
```
