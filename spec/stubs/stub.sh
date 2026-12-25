#!/bin/sh
name=${0##*/}
if [ "$name" = "agy" ]; then
  if [ "$1" = --version ]; then echo 'agy fixture'; exit 0; fi
  nfile="$SPEC_LOG_DIR/agy-count"
  n=0
  [ -f "$nfile" ] && read -r n < "$nfile"
  n=$((n + 1))
  printf '%s\n' "$n" > "$nfile"
  printf '%s\n' "$PWD" > "$SPEC_LOG_DIR/agy-cwd-$n"
  cat > "$SPEC_LOG_DIR/agy-req-$n"
  ansfile="$SPEC_AGY_ANS_DIR/$n"
  if [ -n "${SPEC_AGY_ANS_DIR:-}" ] && [ -f "$ansfile" ]; then
    IFS= read -r ans < "$ansfile"
  else
    ans='[]'
  fi
  if [ "$ans" = "FAIL" ]; then
    echo "simulated agy failure" >&2
    exit 1
  fi
  printf '{"event":"result","result":{"status":"SUCCESS","conversation_id":"spec-%s","structured_output":{"violations":%s}}}\n' "$n" "$ans"
  exit 0
fi
if [ -n "${SPEC_TRAP_MARKER:-}" ]; then
  : > "$SPEC_TRAP_MARKER"
  exit 1
fi
if [ "$1" = --version ]; then echo "$SPEC_CLAUDE_VERSION (Claude Code)"; exit 0; fi
if [ "$1" = auth ]; then echo '{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"max"}'; exit 0; fi
nfile="$SPEC_LOG_DIR/claude-count"
n=0
[ -f "$nfile" ] && read -r n < "$nfile"
n=$((n + 1))
printf '%s\n' "$n" > "$nfile"
sid=""
while [ "$#" -gt 0 ]; do
  if [ "$1" = --session-id ] || [ "$1" = --resume ]; then sid="$2"; break; fi
  shift
done
cat > "$SPEC_LOG_DIR/claude-req-$n"
ansfile="$SPEC_CLAUDE_ANS_DIR/$n"
if [ -n "${SPEC_CLAUDE_ANS_DIR:-}" ] && [ -f "$ansfile" ]; then
  IFS= read -r ans < "$ansfile"
else
  ans='{"violations":[]}'
fi
if [ "$ans" = "FAIL" ]; then
  exit 3
fi
printf '{"type":"system","subtype":"init","apiKeySource":"none","permissionMode":"acceptEdits","mcp_servers":[],"cwd":"%s","session_id":"%s"}\n' "$PWD" "$sid"
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","result":"done","terminal_reason":"completed","stop_reason":"end_turn","structured_output":%s}\n' "$sid" "$ans"
