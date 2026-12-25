#!/bin/sh
set -eu

route=$(basename "$0")

if [ "${1:-}" = "--version" ]; then
  if [ "$route" = "claude" ]; then
    printf '%s (Claude Code)\n' "${SPEC_CLAUDE_VERSION:-2.1.318}"
  else
    printf 'agy stub 1.0\n'
  fi
  exit 0
fi

if [ "$route" = "claude" ] && [ "${1:-}" = "auth" ]; then
  printf '%s\n' '{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"max"}'
  exit 0
fi

log_dir="${SPEC_LOG_DIR:-}"
if [ -n "$log_dir" ]; then
  mkdir -p "$log_dir"
  count_file="$log_dir/count"
  if [ -f "$count_file" ]; then
    n=$(cat "$count_file")
  else
    n=0
  fi
  n=$((n + 1))
  printf '%s' "$n" > "$count_file"
  printf '%s\n' "$route" > "$log_dir/call-${n}.route"
  pwd > "$log_dir/call-${n}.cwd"
  printf '%s\n' "$@" > "$log_dir/call-${n}.argv"
  cat > "$log_dir/call-${n}.stdin"
else
  n=1
  cat > /dev/null
fi

sid="stub-session"
prev=""
for arg in "$@"; do
  if [ "$prev" = "--session-id" ] || [ "$prev" = "--resume" ]; then
    sid="$arg"
  fi
  prev="$arg"
done

mode="${SPEC_MODE:-empty}"

findings_json="${SPEC_FINDINGS:-[\"F1: a.go:1 - fixture finding\"]}"
structured=""
case "$mode" in
  empty)
    structured='{"violations":[]}'
    ;;
  findings)
    structured="{\"violations\":${findings_json}}"
    ;;
  unknown_field)
    structured='{"violations":[],"extra":true}'
    ;;
  missing_violations)
    structured='{"other":[]}'
    ;;
  non_string)
    structured='{"violations":[123]}'
    ;;
  no_submission|refused)
    structured=""
    ;;
  *)
    printf 'unknown SPEC_MODE: %s\n' "$mode" >&2
    exit 2
    ;;
esac

if [ "$route" = "claude" ]; then
  cwd_json=$(pwd | sed 's/\\/\\\\/g; s/"/\\"/g')
  printf '{"type":"system","subtype":"init","cwd":"%s","session_id":"%s","apiKeySource":"none","permissionMode":"acceptEdits","mcp_servers":[]}\n' "$cwd_json" "$sid"
  if [ "$mode" = "refused" ]; then
    printf '{"type":"result","subtype":"error_during_execution","is_error":true,"session_id":"%s","result":"done","terminal_reason":"completed","stop_reason":"end_turn","errors":["stub refused"]}\n' "$sid"
  elif [ -n "$structured" ]; then
    printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","result":"done","terminal_reason":"completed","stop_reason":"end_turn","structured_output":%s}\n' "$sid" "$structured"
  else
    printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","result":"done","terminal_reason":"completed","stop_reason":"end_turn"}\n' "$sid"
  fi
  exit 0
fi

if [ "$mode" = "refused" ]; then
  printf '%s\n' '{"event":"result","result":{"status":"ERROR","conversation_id":"stub-conv"}}'
elif [ -n "$structured" ]; then
  printf '{"event":"result","result":{"status":"SUCCESS","conversation_id":"stub-conv","structured_output":%s}}\n' "$structured"
else
  printf '%s\n' '{"event":"result","result":{"status":"SUCCESS","conversation_id":"stub-conv"}}'
fi
